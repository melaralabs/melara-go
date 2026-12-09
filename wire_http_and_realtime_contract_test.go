package melara_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/retry"
)

func writeOneByteSSE(w http.ResponseWriter, payload []byte) {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	for i := range payload {
		_, _ = w.Write(payload[i : i+1])
		if flusher != nil {
			flusher.Flush()
		}
	}
}

func TestGoWireOneByteCRLFAndInlineStreamErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		model, _ := req["model"].(string)
		switch model {
		case "sse-1byte-crlf-bom":
			c1 := `{"id":"g1","object":"chat.completion.chunk","created":1700000000,"model":"sse-1byte-crlf-bom","choices":[{"index":0,"delta":{"content":"Привет "},"finish_reason":null}]}`
			c2 := `{"id":"g1","object":"chat.completion.chunk","created":1700000000,"model":"sse-1byte-crlf-bom","choices":[{"index":0,"delta":{"content":"мир"},"finish_reason":"stop"}]}`
			raw := append([]byte{0xEF, 0xBB, 0xBF}, []byte("data: "+c1+"\r\n\r\ndata: "+c2+"\r\n\r\ndata: [DONE]\r\n\r\n")...)
			writeOneByteSSE(w, raw)
		case "sse-inline-rate-limit":
			writeOneByteSSE(w, []byte(`data: {"error":{"code":"rate_limit_exceeded","message":"slow down"}}`+"\r\n\r\n"))
		case "sse-inline-detail-403":
			writeOneByteSSE(w, []byte(`data: {"detail":{"error":{"code":"route_not_allowed","message":"denied"}}}`+"\r\n\r\n"))
		case "sse-inline-401":
			writeOneByteSSE(w, []byte(`data: {"error":{"code":"unauthorized","message":"bad key"}}`+"\r\n\r\n"))
		case "sse-inline-400":
			writeOneByteSSE(w, []byte(`data: {"error":{"code":"invalid_request","message":"bad param"}}`+"\r\n\r\n"))
		case "sse-inline-503":
			writeOneByteSSE(w, []byte(`data: {"error":{"code":"service_unavailable","message":"overloaded"}}`+"\r\n\r\n"))
		case "sse-abrupt-eof":
			hj, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "no hijack", 500)
				return
			}
			conn, rw, err := hj.Hijack()
			if err != nil {
				return
			}
			_, _ = rw.WriteString("HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\n\r\ndata: {\"id\":\"g2\",\"object\":\"chat.completion.chunk\",\"created\":1,\"model\":\"sse-abrupt-eof\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"cut\"},\"finish_reason\":null}]}\r\n\r\n")
			_ = rw.Flush()
			_ = conn.Close()
		default:
			http.Error(w, `{"error":{"code":"not_found","message":"unknown"}}`, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := melara.New(
		melara.WithServerURL(srv.URL+"/v1"),
		melara.WithSecurity("melara-go-wire-bearer"),
	)
	streamFlag := true
	userMsg := components.CreateChatMessagesUser(components.ChatUserMessage{
		Role:    components.ChatUserMessageRoleUser,
		Content: components.CreateChatUserMessageContentStr("hi"),
	})

	res, err := client.Chat.Send(context.Background(), components.ChatRequest{
		Model:    melara.Pointer("sse-1byte-crlf-bom"),
		Messages: []components.ChatMessages{userMsg},
		Stream:   &streamFlag,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer res.EventStream.Close()
	var out strings.Builder
	for res.EventStream.Next() {
		ev := res.EventStream.Value()
		if len(ev.Data.Choices) > 0 {
			if s, ok := ev.Data.Choices[0].Delta.Content.Get(); ok && s != nil {
				out.WriteString(*s)
			}
		}
	}
	if err := res.EventStream.Err(); err != nil {
		t.Fatalf("stream error: %v", err)
	}
	if out.String() != "Привет мир" {
		t.Fatalf("got %q, want %q", out.String(), "Привет мир")
	}

	checkStreamErr := func(model string, check func(error) bool, name string) {
		t.Helper()
		r, err := client.Chat.Send(context.Background(), components.ChatRequest{
			Model:    melara.Pointer(model),
			Messages: []components.ChatMessages{userMsg},
			Stream:   &streamFlag,
		})
		if err != nil {
			t.Fatalf("%s send err: %v", name, err)
		}
		defer r.EventStream.Close()
		for r.EventStream.Next() {
		}
		if !check(r.EventStream.Err()) {
			t.Fatalf("%s: unexpected err %T (%v)", name, r.EventStream.Err(), r.EventStream.Err())
		}
	}

	checkStreamErr("sse-inline-rate-limit", func(e error) bool {
		var target *sdkerrors.TooManyRequestsResponseError
		return errors.As(e, &target)
	}, "rate_limit_exceeded")
	checkStreamErr("sse-inline-detail-403", func(e error) bool {
		var target *sdkerrors.ForbiddenResponseError
		return errors.As(e, &target)
	}, "detail_403")
	checkStreamErr("sse-inline-401", func(e error) bool {
		var target *sdkerrors.UnauthorizedResponseError
		return errors.As(e, &target)
	}, "unauthorized_401")
	checkStreamErr("sse-inline-400", func(e error) bool {
		var target *sdkerrors.BadRequestResponseError
		return errors.As(e, &target)
	}, "bad_request_400")
	checkStreamErr("sse-inline-503", func(e error) bool {
		var target *sdkerrors.ServiceUnavailableResponseError
		return errors.As(e, &target)
	}, "service_unavailable_503")
	checkStreamErr("sse-abrupt-eof", func(e error) bool {
		return errors.Is(e, io.ErrUnexpectedEOF)
	}, "abrupt_eof")
}

func TestGoWireErrorMatrixRetriesLargePayloadsAndIDNSearch(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/chat/completions":
			var req map[string]any
			_ = json.Unmarshal(body, &req)
			model, _ := req["model"].(string)
			if model == "retry-http-date" {
				n := attempts.Add(1)
				if n == 1 {
					w.Header().Set("Retry-After", time.Now().UTC().Format(http.TimeFormat))
					w.WriteHeader(http.StatusTooManyRequests)
					_, _ = w.Write([]byte(`{"error":{"code":429,"message":"busy"}}`))
					return
				}
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"id":"ok1","object":"chat.completion","created":1,"model":"retry-http-date","choices":[{"index":0,"message":{"role":"assistant","content":"ok-date"},"finish_reason":"stop"}]}`))
				return
			}
			if model == "large-echo" {
				msgs := req["messages"].([]any)
				first := msgs[0].(map[string]any)
				content := first["content"].(string)
				w.WriteHeader(http.StatusOK)
				_, _ = fmt.Fprintf(w, `{"id":"lg1","object":"chat.completion","created":1,"model":"large-echo","choices":[{"index":0,"message":{"role":"assistant","content":"len=%d"},"finish_reason":"stop"}]}`, len(content))
				return
			}
			if strings.HasPrefix(model, "err-") {
				var code int
				_, _ = fmt.Sscanf(model, "err-%d", &code)
				w.WriteHeader(code)
				_, _ = fmt.Fprintf(w, `{"error":{"code":%d,"message":"status %d"}}`, code, code)
				return
			}
		case "/v1/search":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"srch_go_wire_1","object":"search","results":[{"title":"Поиск","url":"https://пример.рф/doc","snippet":"Кириллица"}],"usage":{"queries":1,"content_pages":0,"cost":0.01}}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"missing"}}`))
	}))
	defer srv.Close()

	fastRetry := retry.Config{
		Strategy: "backoff",
		Backoff: &retry.BackoffStrategy{
			InitialInterval: 10,
			MaxInterval:     50,
			Exponent:        2,
			MaxElapsedTime:  2000,
		},
		RetryConnectionErrors: true,
	}
	client := melara.New(
		melara.WithServerURL(srv.URL+"/v1"),
		melara.WithSecurity("melara-go-matrix-bearer"),
		melara.WithRetryConfig(fastRetry),
	)
	userMsg := components.CreateChatMessagesUser(components.ChatUserMessage{
		Role:    components.ChatUserMessageRoleUser,
		Content: components.CreateChatUserMessageContentStr("hi"),
	})

	res, err := client.Chat.Send(context.Background(), components.ChatRequest{
		Model:    melara.Pointer("retry-http-date"),
		Messages: []components.ChatMessages{userMsg},
	})
	if err != nil {
		t.Fatalf("retry-http-date failed: %v", err)
	}
	if res.ChatResult == nil {
		t.Fatalf("unexpected retry response: %+v", res)
	}
	contentVal, ok := res.ChatResult.Choices[0].Message.Content.Get()
	if !ok || contentVal == nil || contentVal.Str == nil || *contentVal.Str != "ok-date" {
		t.Fatalf("unexpected retry response content: %+v", contentVal)
	}
	if attempts.Load() != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts.Load())
	}

	large := strings.Repeat("Z", 1_500_000)
	largeMsg := components.CreateChatMessagesUser(components.ChatUserMessage{
		Role:    components.ChatUserMessageRoleUser,
		Content: components.CreateChatUserMessageContentStr(large),
	})
	lgRes, err := client.Chat.Send(context.Background(), components.ChatRequest{
		Model:    melara.Pointer("large-echo"),
		Messages: []components.ChatMessages{largeMsg},
	})
	if err != nil {
		t.Fatalf("large-echo failed: %v", err)
	}
	lgVal, ok := lgRes.ChatResult.Choices[0].Message.Content.Get()
	if !ok || lgVal == nil || lgVal.Str == nil || *lgVal.Str != fmt.Sprintf("len=%d", len(large)) {
		t.Fatalf("unexpected large echo: %+v", lgVal)
	}

	noRetry := retry.Config{Strategy: "none"}
	matrix := []struct {
		status int
		check  func(error) bool
	}{
		{400, func(e error) bool { var x *sdkerrors.BadRequestResponseError; return errors.As(e, &x) }},
		{401, func(e error) bool { var x *sdkerrors.UnauthorizedResponseError; return errors.As(e, &x) }},
		{402, func(e error) bool { var x *sdkerrors.PaymentRequiredResponseError; return errors.As(e, &x) }},
		{403, func(e error) bool { var x *sdkerrors.ForbiddenResponseError; return errors.As(e, &x) }},
		{404, func(e error) bool { var x *sdkerrors.NotFoundResponseError; return errors.As(e, &x) }},
		{429, func(e error) bool { var x *sdkerrors.TooManyRequestsResponseError; return errors.As(e, &x) }},
		{503, func(e error) bool { var x *sdkerrors.ServiceUnavailableResponseError; return errors.As(e, &x) }},
	}
	for _, tc := range matrix {
		_, err := client.Chat.Send(
			context.Background(),
			components.ChatRequest{
				Model:    melara.Pointer(fmt.Sprintf("err-%d", tc.status)),
				Messages: []components.ChatMessages{userMsg},
			},
			operations.WithRetries(noRetry),
		)
		if !tc.check(err) {
			t.Fatalf("status %d: unexpected error %T (%v)", tc.status, err, err)
		}
	}

	searchRes, err := client.Search.Create(context.Background(), melara.SearchRequest{
		Query:          "поиск",
		IncludeDomains: []string{"пример.рф"},
	})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(searchRes.Results) != 1 || searchRes.Results[0].URL != "https://пример.рф/doc" {
		t.Fatalf("unexpected search response: %+v", searchRes)
	}
}

func TestGoWireRealtimeUTF8OversizeAndCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/realtime/client_secrets" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"value":"ek_go_rt_1","expires_at":1800000000}`))
			return
		}
		if r.URL.Query().Get("model") == "refuse-401" {
			http.Error(w, `{"error":{"code":"unauthorized"}}`, http.StatusUnauthorized)
			return
		}
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"realtime"}})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		ctx := r.Context()
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var msg map[string]any
		_ = json.Unmarshal(data, &msg)
		switch msg["type"] {
		case "oversize":
			huge, _ := json.Marshal(map[string]any{"type": "huge", "blob": strings.Repeat("X", 2*1024*1024)})
			_ = conn.Write(ctx, websocket.MessageText, huge)
		case "stall":
			_, _, _ = conn.Read(ctx)
		default:
			_ = conn.Write(ctx, websocket.MessageText, data)
		}
	}))
	defer srv.Close()

	client := melara.New(
		melara.WithServerURL(srv.URL+"/v1"),
		melara.WithSecurity("melara-go-rt-bearer"),
	)
	secret, err := client.Realtime.ClientSecrets.Create(context.Background(), "melara/live", 0)
	if err != nil || secret.Value != "ek_go_rt_1" {
		t.Fatalf("client secret failed: %+v, err=%v", secret, err)
	}

	rtClient := melara.New(
		melara.WithServerURL(srv.URL+"/v1"),
		melara.WithSecurity(secret.Value),
	)
	session, err := rtClient.Realtime.Connect(context.Background(), "melara/live")
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	cyrillic := strings.Repeat("Кириллица-", 500)
	if err := session.Send(context.Background(), map[string]any{"type": "echo", "text": cyrillic}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	ev, err := session.Receive(context.Background())
	if err != nil || ev["text"] != cyrillic {
		t.Fatalf("receive failed: ev=%v err=%v", ev, err)
	}
	_ = session.Close()

	if _, err := rtClient.Realtime.Connect(context.Background(), "refuse-401"); err == nil {
		t.Fatalf("expected 401 upgrade refusal")
	}

	overSession, err := rtClient.Realtime.Connect(context.Background(), "melara/live")
	if err != nil {
		t.Fatalf("oversize connect failed: %v", err)
	}
	defer overSession.Close()
	_ = overSession.Send(context.Background(), map[string]any{"type": "oversize"})
	if _, err := overSession.Receive(context.Background()); err == nil {
		t.Fatalf("expected oversize >1 MiB frame read error")
	}

	stallSession, err := rtClient.Realtime.Connect(context.Background(), "melara/live")
	if err != nil {
		t.Fatalf("stall connect failed: %v", err)
	}
	defer stallSession.Close()
	_ = stallSession.Send(context.Background(), map[string]any{"type": "stall"})
	cancelCtx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	if _, err := stallSession.Receive(cancelCtx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}
