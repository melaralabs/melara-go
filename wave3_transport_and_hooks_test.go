package melara

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
)

func TestWave3StreamIdleTimeout(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		_, _ = w.Write([]byte("data: {\"type\":\"message_start\"}\n\n"))
		if flusher != nil {
			flusher.Flush()
		}
		select {
		case <-started:
		default:
			close(started)
		}
		select {
		case <-time.After(3 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()

	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	es, err := client.Messages.Stream(
		context.Background(),
		MessagesRequest{Model: "m1", Messages: []any{map[string]any{"role": "user", "content": "hi"}}, MaxTokens: 8},
		operations.WithStreamIdleTimeout(120*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("messages.stream start: %v", err)
	}
	defer func() { _ = es.Close() }()

	if !es.Next() {
		t.Fatalf("expected first event, err=%v", es.Err())
	}
	if es.Next() {
		t.Fatal("expected idle timeout to terminate stream")
	}
	if !errors.Is(es.Err(), context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", es.Err())
	}
}

func TestWave3TruncatedErrorBodyPreservesStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("response writer does not implement Hijacker")
			return
		}
		conn, buf, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = buf.WriteString("HTTP/1.1 502 Bad Gateway\r\nContent-Type: application/json\r\nContent-Length: 200\r\n\r\n{\"error\":{\"code\":\"bad_gateway\"")
		_ = buf.Flush()
	}))
	defer srv.Close()

	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	_, err := client.Videos.Get(context.Background(), "video_123")
	if err == nil {
		t.Fatal("expected 502 error")
	}
	var apiErr *sdkerrors.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 502 {
		t.Fatalf("expected APIError 502, got %T: %v", err, err)
	}
}

func TestWave3RedirectOriginCases(t *testing.T) {
	hopAuth := make(chan string, 1)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/final" {
			hopAuth <- r.Header.Get("Authorization")
			w.WriteHeader(http.StatusOK)
			return
		}
		port := strings.TrimPrefix(srv.URL, "http://127.0.0.1")
		http.Redirect(w, r, "http://LOCALHOST"+port+"/final", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()

	port := strings.TrimPrefix(srv.URL, "http://127.0.0.1")
	req, err := http.NewRequest(http.MethodGet, "http://localhost"+port+"/start", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer keep-me")
	res, err := defaultClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if got := <-hopAuth; got != "Bearer keep-me" {
		t.Fatalf("expected auth preserved across case-only host redirect, got %q", got)
	}
	if !keysEqualCheck(t, "http://example.com/a", "http://example.com:80/b") {
		t.Fatal("expected http default port 80 equivalence")
	}
	if keysEqualCheck(t, "http://[fe80::1%25eth0]/a", "http://[fe80::1%25eth1]/b") {
		t.Fatal("expected IPv6 zone mismatch to strip credentials")
	}
	if keysEqualCheck(t, "https://example.com/a", "http://example.com/b") {
		t.Fatal("expected scheme downgrade to strip credentials")
	}
}

func keysEqualCheck(t *testing.T, fromURL, toURL string) bool {
	t.Helper()
	kept, err := keysAlong(t, fromURL, toURL)
	if err != nil || len(kept) != 1 {
		t.Fatalf("keysAlong(%s -> %s): kept=%v err=%v", fromURL, toURL, kept, err)
	}
	return kept[0]
}

func TestWave3HooksAndDoomLoop(t *testing.T) {
	var turns atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		turns.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "completed",
			"output": []map[string]any{
				{"type": "function_call", "call_id": "c1", "name": "ping", "arguments": `{"v":1}`},
			},
		})
	}))
	defer srv.Close()

	blockHooks := NewHooksManager()
	if err := blockHooks.Register(HookEventUserPromptSubmit, "*", func(ctx context.Context, data HookContextData) (HookDecision, error) {
		return HookDecision{}, errors.New("hook failure")
	}); err != nil {
		t.Fatal(err)
	}

	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	blocked, err := client.CallModel(context.Background(), CallModelRequest{
		Model:  "m1",
		Prompt: "hi",
		Hooks:  blockHooks,
	})
	if err != nil || blocked.Status != ConversationStatusStopped || turns.Load() != 0 {
		t.Fatalf("expected fail-closed prompt block, status=%v turns=%d err=%v", blocked, turns.Load(), err)
	}

	var seenArg int
	var postCount atomic.Int32
	toolHooks := NewHooksManager()
	_ = toolHooks.Register(HookEventPreToolUse, "ping", func(ctx context.Context, data HookContextData) (HookDecision, error) {
		return HookDecision{Allow: true, UpdatedArgs: json.RawMessage(`{"v":9}`)}, nil
	})
	_ = toolHooks.Register(HookEventPostToolUse, "ping", func(ctx context.Context, data HookContextData) (HookDecision, error) {
		postCount.Add(1)
		return HookDecision{Allow: true}, nil
	})
	dd, err := NewDoomLoopDetector(3, 6)
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.CallModel(context.Background(), CallModelRequest{
		Model:    "m1",
		Prompt:   "loop",
		MaxTurns: 10,
		Hooks:    toolHooks,
		DoomLoop: dd,
		Tools: []AgentTool{{
			Name: "ping",
			Execute: func(ctx context.Context, input ToolCallInput, emit func(any)) (any, error) {
				var parsed struct {
					V int `json:"v"`
				}
				_ = json.Unmarshal(input.Arguments, &parsed)
				seenArg = parsed.V
				return map[string]any{"ok": true}, nil
			},
		}},
	})
	if err != nil {
		t.Fatalf("call_model doom loop: %v", err)
	}
	if res.Status != ConversationStatusStopped || res.Turns != 3 || seenArg != 9 || postCount.Load() != 3 {
		t.Fatalf("unexpected doom loop result: status=%s turns=%d seenArg=%d posts=%d", res.Status, res.Turns, seenArg, postCount.Load())
	}
}

func assertAllFunctionCallsMatched(t *testing.T, items []map[string]any) {
	t.Helper()
	calls := make(map[string]bool)
	outs := make(map[string]bool)
	for _, item := range items {
		id, _ := item["call_id"].(string)
		if id == "" {
			continue
		}
		switch item["type"] {
		case "function_call":
			calls[id] = true
		case "function_call_output":
			outs[id] = true
		}
	}
	for id := range calls {
		if !outs[id] {
			t.Fatalf("unmatched function_call %q in state.Input", id)
		}
	}
}

func TestWave3ApprovalResumeHooksAndDoomLoop(t *testing.T) {
	var idx atomic.Int32
	responses := []map[string]any{
		{"status": "completed", "output": []map[string]any{{"type": "function_call", "call_id": "a1", "name": "calc", "arguments": `{"x":2}`}}},
		{"status": "completed", "output": []map[string]any{{"type": "message", "role": "assistant", "content": []map[string]any{{"type": "output_text", "text": "done"}}}}},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(idx.Add(1) - 1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(responses[n%len(responses)])
	}))
	defer srv.Close()

	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	var seen []int
	var seenRaw []string
	tools := []AgentTool{{
		Name:            "calc",
		RequireApproval: true,
		ValidateInput: func(raw json.RawMessage) error {
			var v struct {
				X int `json:"x"`
			}
			if err := json.Unmarshal(raw, &v); err != nil {
				return err
			}
			if v.X <= 0 {
				return errors.New("x must be positive")
			}
			return nil
		},
		Execute: func(ctx context.Context, input ToolCallInput, emit func(any)) (any, error) {
			var v struct {
				X int `json:"x"`
			}
			_ = json.Unmarshal(input.Arguments, &v)
			seen = append(seen, v.X)
			seenRaw = append(seenRaw, input.RawArguments)
			return map[string]any{"val": v.X}, nil
		},
	}}

	denyHooks := NewHooksManager()
	_ = denyHooks.Register(HookEventPreToolUse, "calc", func(ctx context.Context, data HookContextData) (HookDecision, error) {
		return HookDecision{Allow: false, Reason: "blocked"}, nil
	})
	p1, err := client.CallModel(context.Background(), CallModelRequest{Model: "m1", Prompt: "go", Tools: tools, Hooks: denyHooks})
	if err != nil || p1.Status != ConversationStatusAwaitingApproval {
		t.Fatalf("expected awaiting_approval, got %v err=%v", p1, err)
	}
	r1, err := p1.Resume(context.Background(), ResumeDecision{Approve: []string{"a1"}})
	if err != nil || !r1.ToolResults[0].Rejected || len(seen) != 0 {
		t.Fatalf("expected resume deny, results=%v seen=%v err=%v", r1.ToolResults, seen, err)
	}

	var posts atomic.Int32
	rewriteHooks := NewHooksManager()
	_ = rewriteHooks.Register(HookEventPreToolUse, "calc", func(ctx context.Context, data HookContextData) (HookDecision, error) {
		return HookDecision{Allow: true, UpdatedArgs: json.RawMessage(`{"x":15}`)}, nil
	})
	_ = rewriteHooks.Register(HookEventPostToolUse, "calc", func(ctx context.Context, data HookContextData) (HookDecision, error) {
		posts.Add(1)
		return HookDecision{Allow: true}, nil
	})
	p2, _ := client.CallModel(context.Background(), CallModelRequest{Model: "m1", Prompt: "go", Tools: tools, Hooks: rewriteHooks})
	r2, err := p2.Resume(context.Background(), ResumeDecision{Approve: []string{"a1"}})
	if err != nil || r2.Status != ConversationStatusCompleted || len(seen) != 1 || seen[0] != 15 || seenRaw[0] != `{"x":15}` || posts.Load() != 1 {
		t.Fatalf("expected rewritten resume arg 15 and post hook, status=%s seen=%v raw=%v posts=%d err=%v", r2.Status, seen, seenRaw, posts.Load(), err)
	}

	badRewrite := NewHooksManager()
	_ = badRewrite.Register(HookEventPreToolUse, "calc", func(ctx context.Context, data HookContextData) (HookDecision, error) {
		return HookDecision{Allow: true, UpdatedArgs: json.RawMessage(`{"x":-5}`)}, nil
	})
	p3, _ := client.CallModel(context.Background(), CallModelRequest{Model: "m1", Prompt: "go", Tools: tools, Hooks: badRewrite})
	r3, err := p3.Resume(context.Background(), ResumeDecision{Approve: []string{"a1"}})
	if err != nil || r3.ToolResults[0].Error == "" || len(seen) != 1 {
		t.Fatalf("expected invalid rewritten arg rejected, results=%v seen=%v err=%v", r3.ToolResults, seen, err)
	}

	dd, _ := NewDoomLoopDetector(2, 4)
	_ = dd.Record("calc", json.RawMessage(`{"x":2}`), "")
	p4, _ := client.CallModel(context.Background(), CallModelRequest{Model: "m1", Prompt: "go", Tools: tools, DoomLoop: dd})
	r4, err := p4.Resume(context.Background(), ResumeDecision{Approve: []string{"a1"}})
	if err != nil || r4.Status != ConversationStatusStopped || len(r4.PendingApprovals) != 0 {
		t.Fatalf("expected doom-loop stop on resume, status=%s pending=%v err=%v", r4.Status, r4.PendingApprovals, err)
	}
	assertAllFunctionCallsMatched(t, r4.State.Input)
}

func TestWave3PromptHookBothInputsAndDeniedAbsentFromState(t *testing.T) {
	var seenBodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		seenBodies = append(seenBodies, body)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "completed", "output": []any{}})
	}))
	defer srv.Close()

	var captured any
	hooks := NewHooksManager()
	_ = hooks.Register(HookEventUserPromptSubmit, "*", func(ctx context.Context, data HookContextData) (HookDecision, error) {
		captured = data.Prompt
		if _, combined := data.Prompt.(map[string]any); combined {
			return HookDecision{Allow: false, Reason: "blocked"}, nil
		}
		return HookDecision{Allow: true}, nil
	})
	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	denied, err := client.CallModel(context.Background(), CallModelRequest{
		Model:  "m1",
		Prompt: "hello",
		Input:  []map[string]any{{"role": "user", "content": "secret-input"}},
		Hooks:  hooks,
	})
	if err != nil || denied.Status != ConversationStatusStopped {
		t.Fatalf("expected stopped, got %v err=%v", denied, err)
	}
	if _, ok := captured.(map[string]any); !ok {
		t.Fatalf("expected combined prompt+input payload, got %#v", captured)
	}
	if len(denied.State.Input) != 0 || len(seenBodies) != 0 {
		t.Fatalf("denied prompt leaked into state or request: state=%v bodies=%v", denied.State.Input, seenBodies)
	}
	allowed, err := client.CallModel(context.Background(), CallModelRequest{Model: "m1", Prompt: "safe", State: denied.State, Hooks: hooks})
	if err != nil || allowed.Status != ConversationStatusCompleted || len(seenBodies) != 1 {
		t.Fatalf("expected allowed continuation, status=%s bodies=%d err=%v", allowed.Status, len(seenBodies), err)
	}
}

func TestWave3PreToolUseDenyAndInvalidUpdatedArgs(t *testing.T) {
	var turns atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if turns.Add(1)%2 == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "completed",
				"output": []map[string]any{{"type": "function_call", "call_id": "c1", "name": "ping", "arguments": `{"v":1}`}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "completed", "output": []any{}})
	}))
	defer srv.Close()

	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	var executed atomic.Int32
	tools := []AgentTool{{
		Name: "ping",
		ValidateInput: func(raw json.RawMessage) error {
			var v struct {
				V int `json:"v"`
			}
			if err := json.Unmarshal(raw, &v); err != nil {
				return err
			}
			if v.V <= 0 {
				return errors.New("must be > 0")
			}
			return nil
		},
		Execute: func(ctx context.Context, input ToolCallInput, emit func(any)) (any, error) {
			executed.Add(1)
			return map[string]any{"ok": true}, nil
		},
	}}

	cases := []struct {
		name string
		fn   HookHandler
	}{
		{"deny", func(ctx context.Context, data HookContextData) (HookDecision, error) {
			return HookDecision{Allow: false, Reason: "no"}, nil
		}},
		{"error", func(ctx context.Context, data HookContextData) (HookDecision, error) {
			return HookDecision{}, errors.New("boom")
		}},
		{"bad_json", func(ctx context.Context, data HookContextData) (HookDecision, error) {
			return HookDecision{Allow: true, UpdatedArgs: json.RawMessage(`{bad`)}, nil
		}},
		{"schema_fail", func(ctx context.Context, data HookContextData) (HookDecision, error) {
			return HookDecision{Allow: true, UpdatedArgs: json.RawMessage(`{"v":-1}`)}, nil
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHooksManager()
			_ = h.Register(HookEventPreToolUse, "ping", tc.fn)
			res, err := client.CallModel(context.Background(), CallModelRequest{Model: "m1", Prompt: "go", Tools: tools, Hooks: h})
			if err != nil || len(res.ToolResults) != 1 || res.ToolResults[0].Error == "" || executed.Load() != 0 {
				t.Fatalf("%s: expected tool blocked with error, executed=%d results=%v err=%v", tc.name, executed.Load(), res.ToolResults, err)
			}
		})
	}
}

func TestWave3DoomLoopFullHashErrorCallsAndPendingConsistency(t *testing.T) {
	dd, _ := NewDoomLoopDetector(2, 4)
	prefix := strings.Repeat("a", 70000)
	if dd.Record("write", json.RawMessage(`{"b":"`+prefix+`1"}`), "") {
		t.Fatal("first large call must not trip")
	}
	if dd.Record("write", json.RawMessage(`{"b":"`+prefix+`2"}`), "") {
		t.Fatal("distinct large payload past 64 KiB must not collide")
	}
	if !dd.Record("write", json.RawMessage(`{"b":"`+prefix+`2"}`), "") {
		t.Fatal("identical large payload should trip on second occurrence")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "completed",
			"output": []map[string]any{
				{"type": "function_call", "call_id": "u1", "name": "unknown_tool", "arguments": `{}`},
				{"type": "function_call", "call_id": "p1", "name": "approve_me", "arguments": `{}`},
			},
		})
	}))
	defer srv.Close()

	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	dd2, _ := NewDoomLoopDetector(2, 4)
	_ = dd2.Record("unknown_tool", json.RawMessage(`{}`), "err")
	res, err := client.CallModel(context.Background(), CallModelRequest{
		Model:    "m1",
		Prompt:   "go",
		MaxTurns: 6,
		DoomLoop: dd2,
		Tools: []AgentTool{{
			Name:            "approve_me",
			RequireApproval: true,
			Execute:         func(ctx context.Context, input ToolCallInput, emit func(any)) (any, error) { return "ok", nil },
		}},
	})
	if err != nil || res.Status != ConversationStatusStopped || len(res.PendingApprovals) != 0 {
		t.Fatalf("expected stopped with finalized pending approval, status=%s pending=%v err=%v", res.Status, res.PendingApprovals, err)
	}
	assertAllFunctionCallsMatched(t, res.State.Input)
	foundStoppedApproval := false
	for _, tr := range res.ToolResults {
		if tr.CallID == "p1" && tr.Rejected {
			foundStoppedApproval = true
		}
	}
	if !foundStoppedApproval {
		t.Fatalf("expected pending approval call p1 finalized in ToolResults, got %v", res.ToolResults)
	}
}

func TestWave3ChatAndResponsesStreamIdleTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		if strings.HasSuffix(r.URL.Path, "/chat/completions") {
			_, _ = w.Write([]byte("data: {\"id\":\"c1\",\"object\":\"chat.completion.chunk\",\"created\":1,\"model\":\"m1\",\"choices\":[]}\n\n"))
		} else {
			_, _ = w.Write([]byte("data: {\"type\":\"response.created\",\"sequence_number\":1,\"response\":{\"id\":\"r1\"}}\n\n"))
		}
		if flusher != nil {
			flusher.Flush()
		}
		select {
		case <-time.After(3 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()

	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	model := "m1"
	streamTrue := true
	chatRes, err := client.Chat.Send(
		context.Background(),
		components.ChatRequest{Model: &model, Messages: []components.ChatMessages{}, Stream: &streamTrue},
		operations.WithStreamIdleTimeout(120*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("chat stream start: %v", err)
	}
	defer func() { _ = chatRes.EventStream.Close() }()
	_ = chatRes.EventStream.Next()
	if chatRes.EventStream.Next() || !errors.Is(chatRes.EventStream.Err(), context.DeadlineExceeded) {
		t.Fatalf("expected chat idle DeadlineExceeded, got %v", chatRes.EventStream.Err())
	}

	respRes, err := client.Responses.Send(
		context.Background(),
		components.ResponsesRequest{Model: &model, Stream: &streamTrue},
		operations.WithStreamIdleTimeout(120*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("responses stream start: %v", err)
	}
	defer func() { _ = respRes.EventStream.Close() }()
	_ = respRes.EventStream.Next()
	if respRes.EventStream.Next() || !errors.Is(respRes.EventStream.Err(), context.DeadlineExceeded) {
		t.Fatalf("expected responses idle DeadlineExceeded, got %v", respRes.EventStream.Err())
	}
}

func TestWave3SlowConsumerDoesNotTripIdleTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		_, _ = w.Write([]byte("data: {\"type\":\"one\"}\n\n"))
		_, _ = w.Write([]byte("data: {\"type\":\"two\"}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
		if flusher != nil {
			flusher.Flush()
		}
	}))
	defer srv.Close()

	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	es, err := client.Messages.Stream(
		context.Background(),
		MessagesRequest{Model: "m1", Messages: []any{map[string]any{"role": "user", "content": "hi"}}, MaxTokens: 8},
		operations.WithStreamIdleTimeout(100*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("messages.stream: %v", err)
	}
	defer func() { _ = es.Close() }()

	if !es.Next() {
		t.Fatalf("expected first event, err=%v", es.Err())
	}
	time.Sleep(240 * time.Millisecond)
	if !es.Next() {
		t.Fatalf("slow consumer must not trigger idle timeout, err=%v", es.Err())
	}
	if es.Next() || es.Err() != nil {
		t.Fatalf("expected clean EOF, err=%v", es.Err())
	}
}

type raceBody struct {
	mu      sync.Mutex
	closed  int
	blockCh chan struct{}
	eof     bool
}

func (b *raceBody) Read(p []byte) (int, error) {
	if b.eof {
		return 0, io.EOF
	}
	<-b.blockCh
	return 0, io.EOF
}

func (b *raceBody) Close() error {
	b.mu.Lock()
	b.closed++
	ch := b.blockCh
	b.mu.Unlock()
	select {
	case <-ch:
	default:
		close(ch)
	}
	return nil
}

func TestWave3IdleTimeoutReaderCloseRace(t *testing.T) {
	client := New(WithSecurity("k"))
	for i := 0; i < 50; i++ {
		body := &raceBody{blockCh: make(chan struct{})}
		reader := client.wrapIdleTimeout(body, 5*time.Millisecond)
		var wg sync.WaitGroup
		var readErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			buf := make([]byte, 16)
			_, readErr = reader.Read(buf)
		}()
		go func() {
			defer wg.Done()
			time.Sleep(4 * time.Millisecond)
			_ = reader.Close()
		}()
		wg.Wait()
		body.mu.Lock()
		closes := body.closed
		body.mu.Unlock()
		if closes != 1 {
			t.Fatalf("expected exactly one Close call, got %d", closes)
		}
		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, context.DeadlineExceeded) {
			t.Fatalf("unexpected readErr: %v", readErr)
		}
	}
}

func TestWave3ChatAndResponsesTruncatedErrorBodyPreservesStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("response writer does not implement Hijacker")
			return
		}
		conn, buf, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = buf.WriteString("HTTP/1.1 502 Bad Gateway\r\nContent-Type: application/json\r\nContent-Length: 200\r\n\r\n{\"error\":{\"code\":\"bad_gateway\"")
		_ = buf.Flush()
	}))
	defer srv.Close()

	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	model := "m1"
	_, chatErr := client.Chat.Send(context.Background(), components.ChatRequest{Model: &model, Messages: []components.ChatMessages{}})
	var valErr *sdkerrors.ResponseValidationError
	var apiErr *sdkerrors.APIError
	if !(errors.As(chatErr, &valErr) && valErr.StatusCode == 502) && !(errors.As(chatErr, &apiErr) && apiErr.StatusCode == 502) {
		t.Fatalf("expected chat 502 error, got %T: %v", chatErr, chatErr)
	}
	_, respErr := client.Responses.Send(context.Background(), components.ResponsesRequest{Model: &model})
	valErr = nil
	apiErr = nil
	if !(errors.As(respErr, &valErr) && valErr.StatusCode == 502) && !(errors.As(respErr, &apiErr) && apiErr.StatusCode == 502) {
		t.Fatalf("expected responses 502 error, got %T: %v", respErr, respErr)
	}
}

func TestWave3PreToolUseRewritesRawArguments(t *testing.T) {
	var turns atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if turns.Add(1) == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "completed",
				"output": []map[string]any{{"type": "function_call", "call_id": "c1", "name": "ping", "arguments": `{"v":1}`}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "completed", "output": []any{}})
	}))
	defer srv.Close()

	hooks := NewHooksManager()
	_ = hooks.Register(HookEventPreToolUse, "ping", func(ctx context.Context, data HookContextData) (HookDecision, error) {
		return HookDecision{Allow: true, UpdatedArgs: json.RawMessage(`{"v":9}`)}, nil
	})
	var gotRaw string
	client := New(WithSecurity("k"), WithServerURL(srv.URL+"/v1"))
	res, err := client.CallModel(context.Background(), CallModelRequest{
		Model:  "m1",
		Prompt: "go",
		Hooks:  hooks,
		Tools: []AgentTool{{
			Name: "ping",
			Execute: func(ctx context.Context, input ToolCallInput, emit func(any)) (any, error) {
				gotRaw = input.RawArguments
				return map[string]any{"ok": true}, nil
			},
		}},
	})
	if err != nil || res.Status != ConversationStatusCompleted || gotRaw != `{"v":9}` {
		t.Fatalf("expected rewritten RawArguments {\"v\":9}, got %q status=%s err=%v", gotRaw, res.Status, err)
	}
}
