package melara_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/internal/utils"
)

type pathParamReq struct {
	ItemID string `pathParam:"style=simple,explode=false,name=item_id"`
}

type pathParamSliceReq struct {
	IDs []string `pathParam:"style=simple,explode=false,name=ids"`
}

type pathParamReservedReq struct {
	Path string `pathParam:"style=simple,explode=false,allowReserved=true,name=path"`
}

type pathParamJSONReq struct {
	Payload string `pathParam:"serialization=json,name=payload"`
}

func TestGenerateURLRejectsDotSegmentsAndEscapesValues(t *testing.T) {
	ctx := context.Background()
	for _, bad := range []string{".", ".."} {
		if _, err := utils.GenerateURL(ctx, "https://api.melara.test/v1", "/items/{item_id}", pathParamReq{ItemID: bad}, nil); err == nil {
			t.Fatalf("expected error for dot-segment path param %q", bad)
		}
		if _, err := utils.GenerateURL(ctx, "https://api.melara.test/v1", "/items/{ids}", pathParamSliceReq{IDs: []string{"ok", bad}}, nil); err == nil {
			t.Fatalf("expected error for dot-segment slice item %q", bad)
		}
	}
	if _, err := utils.GenerateURL(ctx, "https://api.melara.test/v1", "/files/{path}", pathParamReservedReq{Path: "a/../b"}, nil); err == nil {
		t.Fatal("expected error for traversal segment with allowReserved=true")
	}

	got, err := utils.GenerateURL(ctx, "https://api.melara.test/v1", "/items/{item_id}", pathParamReq{ItemID: "../admin/drop?force=true#frag"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "https://api.melara.test/v1/items/..%2Fadmin%2Fdrop%3Fforce=true%23frag"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	doubleEsc, err := utils.GenerateURL(ctx, "https://api.melara.test/v1", "/items/{item_id}", pathParamReq{ItemID: "a%2Fb"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doubleEsc != "https://api.melara.test/v1/items/a%252Fb" {
		t.Fatalf("got %q", doubleEsc)
	}

	reserved, err := utils.GenerateURL(ctx, "https://api.melara.test/v1", "/files/{path}", pathParamReservedReq{Path: "a/b?c#d"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reserved != "https://api.melara.test/v1/files/a/b%3Fc%23d" {
		t.Fatalf("got %q", reserved)
	}

	if _, err := utils.GenerateURL(ctx, "https://api.melara.test/v1", "/items/{payload}", pathParamJSONReq{Payload: "."}, nil); err != nil {
		t.Fatalf("unexpected error for json serialized string: %v", err)
	}
}

func TestCallModelRefusesToolExecutionWhenStatusNotCompleted(t *testing.T) {
	statuses := []string{"incomplete", "failed", "cancelled", "in_progress"}
	for _, status := range statuses {
		t.Run(status, func(t *testing.T) {
			executed := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"resp_partial","status":"` + status + `","output":[{"type":"function_call","call_id":"call_trunc","name":"dangerous","arguments":"{\"x\":1}"}]}`))
			}))
			defer srv.Close()

			sdk := melara.New(melara.WithSecurity("test-key"), melara.WithServerURL(srv.URL))
			res, err := sdk.CallModel(context.Background(), melara.CallModelRequest{
				Model:  "test-model",
				Prompt: "go",
				Tools: []melara.AgentTool{
					{
						Name: "dangerous",
						Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
							executed++
							return map[string]any{"ran": true}, nil
						},
					},
				},
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			wantStatus := melara.ConversationStatusFailed
			if status == "incomplete" {
				wantStatus = melara.ConversationStatusIncomplete
			}
			if res.Status != wantStatus {
				t.Fatalf("got status %q, want %q", res.Status, wantStatus)
			}
			if executed != 0 || len(res.ToolResults) != 0 {
				t.Fatalf("tool must not execute when status=%q (executed=%d results=%d)", status, executed, len(res.ToolResults))
			}
		})
	}
}

func TestCallModelForcedToolChoiceIsOneShotAcrossTurnsAndResume(t *testing.T) {
	choices := []struct {
		name  string
		value any
	}{
		{"required", "required"},
		{"named_map", map[string]any{"type": "function", "name": "lookup"}},
		{"named_struct", struct {
			Type string `json:"type"`
			Name string `json:"name"`
		}{Type: "function", Name: "lookup"}},
	}

	for _, tc := range choices {
		t.Run(tc.name, func(t *testing.T) {
			var bodies []map[string]any
			turn := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer r.Body.Close()
				var body map[string]any
				_ = json.NewDecoder(r.Body).Decode(&body)
				bodies = append(bodies, body)
				turn++
				w.Header().Set("Content-Type", "application/json")
				if turn == 1 {
					_, _ = w.Write([]byte(`{"id":"r1","status":"completed","output":[{"type":"function_call","call_id":"c1","name":"lookup","arguments":"{}"}]}`))
					return
				}
				_, _ = w.Write([]byte(`{"id":"r2","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"done"}]}]}`))
			}))
			defer srv.Close()

			sdk := melara.New(melara.WithSecurity("test-key"), melara.WithServerURL(srv.URL))
			res, err := sdk.CallModel(context.Background(), melara.CallModelRequest{
				Model:      "test-model",
				Prompt:     "find",
				ToolChoice: tc.value,
				Tools: []melara.AgentTool{
					{
						Name: "lookup",
						Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
							return map[string]any{"ok": true}, nil
						},
					},
				},
			})
			if err != nil {
				t.Fatalf("CallModel failed: %v", err)
			}
			if res.Status != melara.ConversationStatusCompleted {
				t.Fatalf("got status %q", res.Status)
			}
			if len(bodies) != 2 {
				t.Fatalf("expected 2 requests, got %d", len(bodies))
			}
			if _, ok := bodies[0]["tool_choice"]; !ok {
				t.Fatal("expected tool_choice on turn 1")
			}
			if _, ok := bodies[1]["tool_choice"]; ok {
				t.Fatalf("forced tool_choice must be consumed after turn 1, got %#v", bodies[1]["tool_choice"])
			}

			bodies = nil
			turn = 0
			paused, err := sdk.CallModel(context.Background(), melara.CallModelRequest{
				Model:      "test-model",
				Prompt:     "find",
				ToolChoice: tc.value,
				Tools: []melara.AgentTool{
					{
						Name:            "lookup",
						RequireApproval: true,
						Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
							return map[string]any{"ok": true}, nil
						},
					},
				},
			})
			if err != nil || !paused.RequiresApproval() {
				t.Fatalf("expected pause for approval: res=%#v err=%v", paused, err)
			}
			resumed, err := paused.Resume(context.Background(), melara.ResumeDecision{Approve: []string{"c1"}})
			if err != nil || resumed.Status != melara.ConversationStatusCompleted {
				t.Fatalf("resume failed: res=%#v err=%v", resumed, err)
			}
			if _, ok := bodies[0]["tool_choice"]; !ok {
				t.Fatal("expected tool_choice on initial paused turn")
			}
			if _, ok := bodies[1]["tool_choice"]; ok {
				t.Fatalf("forced tool_choice must not replay on resume, got %#v", bodies[1]["tool_choice"])
			}
		})
	}
}

func TestCallModelAutoToolChoicePersistsAndDuplicateToolRejected(t *testing.T) {
	var bodies []map[string]any
	turn := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		turn++
		w.Header().Set("Content-Type", "application/json")
		if turn == 1 {
			_, _ = w.Write([]byte(`{"id":"r1","status":"completed","output":[{"type":"function_call","call_id":"c1","name":"ping","arguments":"{}"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"r2","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}]}`))
	}))
	defer srv.Close()

	sdk := melara.New(melara.WithSecurity("test-key"), melara.WithServerURL(srv.URL))
	if _, err := sdk.CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "hi",
		Tools:  []melara.AgentTool{{Name: "dup"}, {Name: "dup"}},
	}); err == nil {
		t.Fatal("expected duplicate tool name error")
	}
	if len(bodies) != 0 {
		t.Fatalf("expected 0 HTTP requests on duplicate tool error, got %d", len(bodies))
	}

	res, err := sdk.CallModel(context.Background(), melara.CallModelRequest{
		Model:      "test-model",
		Prompt:     "hi",
		ToolChoice: "auto",
		Tools: []melara.AgentTool{
			{
				Name: "ping",
				Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
					return map[string]any{"pong": true}, nil
				},
			},
		},
	})
	if err != nil || res.Status != melara.ConversationStatusCompleted {
		t.Fatalf("auto tool_choice call failed: res=%#v err=%v", res, err)
	}
	if bodies[0]["tool_choice"] != "auto" || bodies[1]["tool_choice"] != "auto" {
		t.Fatalf("expected auto tool_choice on both turns, got %#v and %#v", bodies[0]["tool_choice"], bodies[1]["tool_choice"])
	}
}

func TestCallModelRound1DoneWithoutTerminalEventAllowedToolsAndHistory(t *testing.T) {
	executed := 0
	truncSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(
			"data: {\"type\":\"response.output_item.added\",\"item\":{\"type\":\"function_call\",\"id\":\"i1\",\"call_id\":\"c1\",\"name\":\"danger\"}}\n\n" +
				"data: {\"type\":\"response.function_call_arguments.delta\",\"item_id\":\"i1\",\"delta\":\"{\\\"x\\\":\"}\n\n" +
				"data: [DONE]\n\n",
		))
	}))
	defer truncSrv.Close()

	truncSDK := melara.New(melara.WithSecurity("test-key"), melara.WithServerURL(truncSrv.URL))
	truncRes, err := truncSDK.CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "go",
		Stream: true,
		Tools: []melara.AgentTool{
			{
				Name: "danger",
				Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
					executed++
					return map[string]any{"ran": true}, nil
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if truncRes.Status != melara.ConversationStatusIncomplete || executed != 0 {
		t.Fatalf("expected incomplete with 0 tool runs, got status=%q executed=%d", truncRes.Status, executed)
	}
	for _, item := range truncRes.State.Input {
		if item["type"] == "function_call" {
			t.Fatalf("refused function_call must not remain in state.Input: %#v", truncRes.State.Input)
		}
	}

	var bodies []map[string]any
	turn := 0
	allowedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		turn++
		w.Header().Set("Content-Type", "application/json")
		if turn == 1 {
			_, _ = w.Write([]byte(`{"id":"r1","status":"completed","output":[{"type":"function_call","call_id":"c1","name":"ping","arguments":"{}"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"r2","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}]}`))
	}))
	defer allowedSrv.Close()

	allowedAuto := map[string]any{"type": "allowed_tools", "mode": "auto", "tools": []map[string]any{{"type": "function", "name": "ping"}}}
	allowedReq := map[string]any{"type": "allowed_tools", "mode": "required", "tools": []map[string]any{{"type": "function", "name": "ping"}}}
	allowedSDK := melara.New(melara.WithSecurity("test-key"), melara.WithServerURL(allowedSrv.URL))
	pingTool := melara.AgentTool{
		Name: "ping",
		Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
			return map[string]any{"pong": true}, nil
		},
	}

	if _, err := allowedSDK.CallModel(context.Background(), melara.CallModelRequest{
		Model: "test-model", Prompt: "go", ToolChoice: allowedAuto, Tools: []melara.AgentTool{pingTool},
	}); err != nil {
		t.Fatalf("allowed_tools auto failed: %v", err)
	}
	if _, ok := bodies[1]["tool_choice"]; !ok {
		t.Fatal("expected allowed_tools mode=auto to persist on turn 2")
	}

	bodies = nil
	turn = 0
	if _, err := allowedSDK.CallModel(context.Background(), melara.CallModelRequest{
		Model: "test-model", Prompt: "go", ToolChoice: allowedReq, Tools: []melara.AgentTool{pingTool},
	}); err != nil {
		t.Fatalf("allowed_tools required failed: %v", err)
	}
	if _, ok := bodies[1]["tool_choice"]; ok {
		t.Fatalf("expected allowed_tools mode=required to be consumed after turn 1, got %#v", bodies[1]["tool_choice"])
	}

	incSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"r_inc","status":"incomplete","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"partial"}]},{"type":"function_call","call_id":"c_drop","name":"ping","arguments":"{}"}]}`))
	}))
	defer incSrv.Close()
	incRes, err := melara.New(melara.WithSecurity("test-key"), melara.WithServerURL(incSrv.URL)).CallModel(context.Background(), melara.CallModelRequest{
		Model: "test-model", Prompt: "go", Tools: []melara.AgentTool{pingTool},
	})
	if err != nil || incRes.Status != melara.ConversationStatusIncomplete {
		t.Fatalf("incomplete call failed: res=%#v err=%v", incRes, err)
	}
	hasMsg := false
	for _, item := range incRes.State.Input {
		if item["type"] == "function_call" {
			t.Fatalf("refused function_call must not remain in state.Input: %#v", incRes.State.Input)
		}
		if item["type"] == "message" {
			hasMsg = true
		}
	}
	if !hasMsg {
		t.Fatalf("expected non-tool message item preserved in state.Input: %#v", incRes.State.Input)
	}
}
