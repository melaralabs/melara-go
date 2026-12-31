package melara

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/melaralabs/melara-go/models/components"
)

func TestGoSDKServerToolsAndRequestFields(t *testing.T) {
	if len(MelaraServerToolNames) != 12 {
		t.Fatalf("expected 12 shipped server tools, got %d", len(MelaraServerToolNames))
	}
	if components.ResponsesRequestToolUnionTypeMelaraSearchModels != "melara:search_models" {
		t.Fatalf("expected canonical melara:search_models, got %q", components.ResponsesRequestToolUnionTypeMelaraSearchModels)
	}
	if components.ResponsesRequestToolUnionTypeMelaraDocsSearch != "melara:docs_search" {
		t.Fatalf("expected melara:docs_search, got %q", components.ResponsesRequestToolUnionTypeMelaraDocsSearch)
	}

	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"resp_1","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}]}`))
	}))
	defer srv.Close()

	sdk := New(WithSecurity("test-key"), WithServerURL(srv.URL))
	parallel := false
	res, err := sdk.CallModel(context.Background(), CallModelRequest{
		Model:             "openai/gpt-5",
		Prompt:            "hello",
		ToolChoice:        map[string]any{"type": "function", "name": "get_weather"},
		ParallelToolCalls: &parallel,
		Tools: []AgentTool{
			{
				Name:        "get_weather",
				Description: "Get weather",
				Parameters:  map[string]any{"type": "object"},
				Execute: func(_ context.Context, _ ToolCallInput, _ func(any)) (any, error) {
					return map[string]any{"ok": true}, nil
				},
			},
		},
		ServerTools: []ServerTool{
			NewServerTool("web_search", map[string]any{"max_uses": 3}),
			NewServerTool("docs_search", nil),
		},
	})
	if err != nil {
		t.Fatalf("CallModel failed: %v", err)
	}
	if res.Text != "ok" {
		t.Fatalf("unexpected text: %q", res.Text)
	}
	if captured["parallel_tool_calls"] != false {
		t.Fatalf("expected parallel_tool_calls=false, got %#v", captured["parallel_tool_calls"])
	}
	tc, _ := captured["tool_choice"].(map[string]any)
	if tc["type"] != "function" || tc["name"] != "get_weather" {
		t.Fatalf("unexpected tool_choice: %#v", captured["tool_choice"])
	}
	tools, _ := captured["tools"].([]any)
	if len(tools) != 3 {
		t.Fatalf("expected 3 wire tools, got %d: %#v", len(tools), tools)
	}
	ws, _ := tools[1].(map[string]any)
	if ws["type"] != "melara:web_search" {
		t.Fatalf("expected melara:web_search, got %#v", ws)
	}
	docs, _ := tools[2].(map[string]any)
	if docs["type"] != "melara:docs_search" {
		t.Fatalf("expected melara:docs_search, got %#v", docs)
	}
}

func TestGoSDKParallelToolCallsConcurrentAndDeterministicOrder(t *testing.T) {
	var mu sync.Mutex
	turn := 0
	var secondTurnInput []any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		turn++
		cur := turn
		if cur == 2 {
			secondTurnInput, _ = body["input"].([]any)
		}
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if cur == 1 {
			_, _ = w.Write([]byte(`{"id":"resp_1","status":"completed","output":[{"type":"function_call","id":"fc_1","call_id":"call_slow","name":"slow_tool","arguments":"{\"label\":\"first\"}"},{"type":"function_call","id":"fc_2","call_id":"call_fast","name":"fast_tool","arguments":"{\"label\":\"second\"}"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"resp_2","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"both done"}]}]}`))
	}))
	defer srv.Close()

	sdk := New(WithSecurity("test-key"), WithServerURL(srv.URL))
	parallel := true
	start := time.Now()
	res, err := sdk.CallModel(context.Background(), CallModelRequest{
		Model:             "openai/gpt-5",
		Prompt:            "run both",
		ParallelToolCalls: &parallel,
		Tools: []AgentTool{
			{
				Name:       "slow_tool",
				Parameters: map[string]any{"type": "object"},
				Execute: func(_ context.Context, _ ToolCallInput, _ func(any)) (any, error) {
					time.Sleep(120 * time.Millisecond)
					return map[string]any{"ran": "first"}, nil
				},
			},
			{
				Name:       "fast_tool",
				Parameters: map[string]any{"type": "object"},
				Execute: func(_ context.Context, _ ToolCallInput, _ func(any)) (any, error) {
					time.Sleep(25 * time.Millisecond)
					return map[string]any{"ran": "second"}, nil
				},
			},
		},
	})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("CallModel failed: %v", err)
	}
	if res.Text != "both done" {
		t.Fatalf("unexpected text: %q", res.Text)
	}
	if len(res.ToolResults) != 2 || res.ToolResults[0].CallID != "call_slow" || res.ToolResults[1].CallID != "call_fast" {
		t.Fatalf("unexpected tool result order: %#v", res.ToolResults)
	}
	if elapsed >= 145*time.Millisecond {
		t.Fatalf("expected concurrent execution under 145ms, took %v", elapsed)
	}
	var outIDs []string
	for _, raw := range secondTurnInput {
		item, _ := raw.(map[string]any)
		if item["type"] == "function_call_output" {
			id, _ := item["call_id"].(string)
			outIDs = append(outIDs, id)
		}
	}
	if len(outIDs) != 2 || outIDs[0] != "call_slow" || outIDs[1] != "call_fast" {
		t.Fatalf("unexpected output order in turn 2: %#v", outIDs)
	}
}

func TestGoSDKStreamMapsCallIDAndHandlesArgumentsDone(t *testing.T) {
	turn := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		turn++
		w.Header().Set("Content-Type", "text/event-stream")
		if turn == 1 {
			_, _ = w.Write([]byte(
				"data: {\"type\":\"response.output_item.added\",\"item\":{\"type\":\"function_call\",\"id\":\"item_abc\",\"call_id\":\"call_real_1\",\"name\":\"get_weather\"}}\n\n" +
					"data: {\"type\":\"response.function_call_arguments.delta\",\"item_id\":\"item_abc\",\"delta\":\"{\\\"city\\\":\\\"Pra\"}\n\n" +
					"data: {\"type\":\"response.function_call_arguments.delta\",\"item_id\":\"item_abc\",\"delta\":\"gue\\\"}\"}\n\n" +
					"data: {\"type\":\"response.function_call_arguments.done\",\"item_id\":\"item_abc\",\"name\":\"get_weather\",\"arguments\":\"{\\\"city\\\":\\\"Prague\\\"}\"}\n\n" +
					"data: [DONE]\n\n",
			))
			return
		}
		_, _ = w.Write([]byte(
			"data: {\"type\":\"response.output_text.delta\",\"delta\":\"Sunny in Prague\"}\n\n" +
				"data: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_2\",\"status\":\"completed\",\"output\":[{\"type\":\"message\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"Sunny in Prague\"}]}]}}\n\n" +
				"data: [DONE]\n\n",
		))
	}))
	defer srv.Close()

	var events []CallModelEvent
	sdk := New(WithSecurity("test-key"), WithServerURL(srv.URL))
	res, err := sdk.CallModel(context.Background(), CallModelRequest{
		Model:  "openai/gpt-5",
		Prompt: "weather?",
		Stream: true,
		OnEvent: func(ev CallModelEvent) {
			events = append(events, ev)
		},
		Tools: []AgentTool{
			{
				Name:       "get_weather",
				Parameters: map[string]any{"type": "object"},
				Execute: func(_ context.Context, _ ToolCallInput, _ func(any)) (any, error) {
					return map[string]any{"temp": 22}, nil
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("CallModel stream failed: %v", err)
	}
	if res.Text != "Sunny in Prague" {
		t.Fatalf("unexpected text: %q", res.Text)
	}
	deltaCount := 0
	for _, ev := range events {
		if ev.Type == "tool.args_delta" {
			deltaCount++
			if ev.CallID != "call_real_1" {
				t.Fatalf("expected tool.args_delta CallID=call_real_1, got %q", ev.CallID)
			}
		}
	}
	if deltaCount != 2 {
		t.Fatalf("expected 2 tool.args_delta events, got %d", deltaCount)
	}
	if len(res.ToolResults) != 1 || res.ToolResults[0].CallID != "call_real_1" {
		t.Fatalf("unexpected tool results: %#v", res.ToolResults)
	}
}
