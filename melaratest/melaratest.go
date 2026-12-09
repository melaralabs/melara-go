package melaratest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/internal/locales"
)

type RecordedRequest struct {
	Method string
	Path   string
	Header http.Header
	Body   []byte
}

type Step func(w http.ResponseWriter, r *http.Request, body []byte)

type Server struct {
	URL        string
	httpServer *httptest.Server

	mu       sync.Mutex
	steps    []Step
	index    int
	requests []RecordedRequest
}

func NewServer(t testing.TB, steps ...Step) *Server {
	t.Helper()
	srv := &Server{steps: steps}
	srv.httpServer = httptest.NewServer(http.HandlerFunc(srv.handle))
	srv.URL = srv.httpServer.URL + "/v1"
	t.Cleanup(srv.httpServer.Close)
	return srv
}

func (s *Server) Client(opts ...melara.SDKOption) *melara.Melara {
	base := []melara.SDKOption{
		melara.WithServerURL(s.URL),
		melara.WithSecurity("melara-test-key"),
	}
	base = append(base, opts...)
	return melara.New(base...)
}

func (s *Server) Requests() []RecordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedRequest, len(s.requests))
	copy(out, s.requests)
	return out
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.requests = append(s.requests, RecordedRequest{
		Method: r.Method,
		Path:   r.URL.Path,
		Header: r.Header.Clone(),
		Body:   body,
	})
	var step Step
	if s.index < len(s.steps) {
		step = s.steps[s.index]
		s.index++
	}
	s.mu.Unlock()
	if step == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"code":    500,
				"message": locales.TestingUnexpectedRequest,
			},
		})
		return
	}
	step(w, r, body)
}

func JSONStep(status int, payload any) Step {
	return func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func ErrorStep(status int, code any, message string) Step {
	return JSONStep(status, map[string]any{
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
}

func NoCreditsStep() Step {
	return ErrorStep(http.StatusPaymentRequired, "no_credits", locales.TestingNoCredits)
}

func GuardrailBlockedStep(guardrail string) Step {
	return JSONStep(http.StatusForbidden, map[string]any{
		"error": map[string]any{
			"code":    "guardrail_blocked",
			"message": fmt.Sprintf(locales.TestingGuardrailBlocked, guardrail),
		},
	})
}

func ResponsesTextStep(id, model, text string, streamSSE bool) Step {
	resp := map[string]any{
		"id":     id,
		"object": "response",
		"status": "completed",
		"model":  model,
		"output": []map[string]any{
			{
				"type":   "message",
				"id":     "msg_" + id,
				"role":   "assistant",
				"status": "completed",
				"content": []map[string]any{
					{"type": "output_text", "text": text, "annotations": []any{}},
				},
			},
		},
		"usage": map[string]any{"input_tokens": 10, "output_tokens": 5, "total_tokens": 15},
	}
	if !streamSSE {
		return JSONStep(http.StatusOK, resp)
	}
	return func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		writeSSE(w, map[string]any{"type": "response.output_text.delta", "delta": text})
		writeSSE(w, map[string]any{"type": "response.completed", "response": resp})
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}
}

type ToolCallSpec struct {
	CallID    string
	Name      string
	Arguments string
}

func ResponsesToolCallsStep(id, model string, calls []ToolCallSpec, streamSSE bool) Step {
	output := make([]map[string]any, 0, len(calls))
	for _, c := range calls {
		output = append(output, map[string]any{
			"type":      "function_call",
			"id":        "fc_" + c.CallID,
			"call_id":   c.CallID,
			"name":      c.Name,
			"arguments": c.Arguments,
			"status":    "completed",
		})
	}
	resp := map[string]any{
		"id":     id,
		"object": "response",
		"status": "completed",
		"model":  model,
		"output": output,
		"usage":  map[string]any{"input_tokens": 12, "output_tokens": 8, "total_tokens": 20},
	}
	if !streamSSE {
		return JSONStep(http.StatusOK, resp)
	}
	return func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		for _, c := range calls {
			writeSSE(w, map[string]any{
				"type":    "response.function_call_arguments.delta",
				"item_id": c.CallID,
				"delta":   c.Arguments,
			})
		}
		writeSSE(w, map[string]any{"type": "response.completed", "response": resp})
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}
}

func writeSSE(w http.ResponseWriter, payload any) {
	b, _ := json.Marshal(payload)
	_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
}
