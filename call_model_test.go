package melara_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/melaratest"
	"github.com/melaralabs/melara-go/models/sdkerrors"
)

func TestCallModelStreamingToolLoopWithPreliminaryEvents(t *testing.T) {
	srv := melaratest.NewServer(t,
		melaratest.ResponsesToolCallsStep("resp_1", "test-model", []melaratest.ToolCallSpec{
			{CallID: "call_w", Name: "weather", Arguments: `{"city":"Almaty"}`},
		}, true),
		melaratest.ResponsesTextStep("resp_2", "test-model", "It is sunny in Almaty.", true),
	)
	client := srv.Client()

	var events []string
	res, err := client.CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "Weather in Almaty?",
		Stream: true,
		OnEvent: func(ev melara.CallModelEvent) {
			events = append(events, ev.Type)
		},
		Tools: []melara.AgentTool{
			{
				Name:        "weather",
				Description: "Get weather",
				Execute: func(_ context.Context, input melara.ToolCallInput, emit func(any)) (any, error) {
					emit(map[string]any{"status": "fetching"})
					return map[string]any{"tempC": 24}, nil
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("CallModel failed: %v", err)
	}
	if res.Status != melara.ConversationStatusCompleted {
		t.Fatalf("expected completed, got %s", res.Status)
	}
	if res.Text != "It is sunny in Almaty." {
		t.Fatalf("unexpected text %q", res.Text)
	}
	if res.Turns != 2 || len(res.ToolResults) != 1 || len(res.ToolResults[0].PreliminaryEvents) != 1 {
		t.Fatalf("unexpected turns/results: turns=%d results=%#v", res.Turns, res.ToolResults)
	}
	joined := strings.Join(events, ",")
	if !strings.Contains(joined, "tool.preliminary_result") || !strings.Contains(joined, "text.delta") {
		t.Fatalf("missing expected stream events: %s", joined)
	}

	reqs := srv.Requests()
	if len(reqs) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(reqs))
	}
	var second map[string]any
	if err := json.Unmarshal(reqs[1].Body, &second); err != nil {
		t.Fatalf("unmarshal second body: %v", err)
	}
	if second["store"] != false {
		t.Fatalf("expected store=false, got %v", second["store"])
	}
}

func TestCallModelHITLPartialApprovalMixedManualAndRejectionReason(t *testing.T) {
	srv := melaratest.NewServer(t,
		melaratest.ResponsesToolCallsStep("resp_1", "test-model", []melaratest.ToolCallSpec{
			{CallID: "call_auto", Name: "lookup", Arguments: `{"id":1}`},
			{CallID: "call_ap1", Name: "deploy", Arguments: `{"env":"staging"}`},
			{CallID: "call_ap2", Name: "delete_db", Arguments: `{"env":"prod"}`},
			{CallID: "call_manual", Name: "ask_questions", Arguments: `{"q":"region?"}`},
		}, false),
		melaratest.ResponsesTextStep("resp_2", "test-model", "Done safely.", false),
	)
	client := srv.Client()

	tools := []melara.AgentTool{
		{
			Name: "lookup",
			Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
				return map[string]any{"found": true}, nil
			},
		},
		{
			Name:            "deploy",
			RequireApproval: true,
			Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
				return map[string]any{"deployed": true}, nil
			},
		},
		{
			Name:            "delete_db",
			RequireApproval: true,
			Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
				t.Fatal("rejected tool must never execute")
				return nil, nil
			},
		},
		{
			Name:    "ask_questions",
			Execute: nil,
		},
	}

	r1, err := client.CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "Ship release",
		Tools:  tools,
	})
	if err != nil {
		t.Fatalf("initial CallModel failed: %v", err)
	}
	if !r1.RequiresApproval() || len(r1.PendingApprovals) != 2 || len(r1.PendingToolOutputs) != 1 {
		t.Fatalf("expected 2 approvals + 1 manual pending, got status=%s ap=%d manual=%d", r1.Status, len(r1.PendingApprovals), len(r1.PendingToolOutputs))
	}

	if _, err := r1.Resume(context.Background(), melara.ResumeDecision{
		Approve: []string{"call_ap1"},
		Reject:  map[string]string{"call_ap1": "conflict"},
	}); err == nil {
		t.Fatal("expected error when call ID is both approved and rejected")
	}

	r2, err := r1.Resume(context.Background(), melara.ResumeDecision{
		Approve: []string{"call_ap1"},
	})
	if err != nil {
		t.Fatalf("partial resume failed: %v", err)
	}
	if !r2.RequiresApproval() || len(r2.PendingApprovals) != 1 || r2.PendingApprovals[0].CallID != "call_ap2" {
		t.Fatalf("expected 1 remaining approval (call_ap2), got %#v", r2.PendingApprovals)
	}

	r3, err := r2.Resume(context.Background(), melara.ResumeDecision{
		Reject: map[string]string{"call_ap2": "Prod deletion forbidden"},
	})
	if err != nil {
		t.Fatalf("second resume failed: %v", err)
	}
	if !r3.RequiresToolOutputs() || len(r3.PendingToolOutputs) != 1 || r3.PendingToolOutputs[0].CallID != "call_manual" {
		t.Fatalf("expected awaiting_tool_output for call_manual, got status=%s pending=%#v", r3.Status, r3.PendingToolOutputs)
	}

	r4, err := r3.Resume(context.Background(), melara.ResumeDecision{
		ToolOutputs: []melara.ToolOutputInput{
			{CallID: "call_manual", Output: map[string]any{"region": "eu-west"}},
		},
	})
	if err != nil {
		t.Fatalf("final resume failed: %v", err)
	}
	if r4.Status != melara.ConversationStatusCompleted || r4.Text != "Done safely." {
		t.Fatalf("expected completed with final text, got status=%s text=%q", r4.Status, r4.Text)
	}

	reqs := srv.Requests()
	if len(reqs) != 2 {
		t.Fatalf("expected exactly 2 model calls (zero partial orphaned sends), got %d", len(reqs))
	}
	rawSecond := string(reqs[1].Body)
	for _, want := range []string{"call_auto", "call_ap1", "call_ap2", "Prod deletion forbidden", "call_manual", "eu-west"} {
		if !strings.Contains(rawSecond, want) {
			t.Fatalf("second request missing %q in %s", want, rawSecond)
		}
	}
}

func TestCallModelMalformedArgsStopConditionCancelAndNoCredits(t *testing.T) {
	srv := melaratest.NewServer(t,
		melaratest.ResponsesToolCallsStep("resp_bad", "test-model", []melaratest.ToolCallSpec{
			{CallID: "call_bad", Name: "calc", Arguments: `{not-json`},
		}, false),
		melaratest.ResponsesTextStep("resp_ok", "test-model", "Recovered from bad JSON.", false),
	)
	client := srv.Client()

	res, err := client.CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "Calculate",
		Tools: []melara.AgentTool{
			{
				Name: "calc",
				Execute: func(_ context.Context, _ melara.ToolCallInput, _ func(any)) (any, error) {
					t.Fatal("malformed JSON must not reach Execute")
					return nil, nil
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("expected graceful recovery on malformed args, got %v", err)
	}
	if res.Text != "Recovered from bad JSON." || len(res.ToolResults) != 1 || res.ToolResults[0].Error == "" {
		t.Fatalf("unexpected recovery result: %#v", res)
	}

	errSrv := melaratest.NewServer(t, melaratest.NoCreditsStep())
	_, err = errSrv.Client().CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "Hi",
	})
	var payErr *sdkerrors.PaymentRequiredResponseError
	if !errors.As(err, &payErr) {
		t.Fatalf("expected PaymentRequiredResponseError from NoCreditsStep, got %T: %v", err, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = errSrv.Client().CallModel(ctx, melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "Cancelled",
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestCallModelFollowUpPromptTruncatedSSEAndBareErrorEvent(t *testing.T) {
	srv := melaratest.NewServer(t,
		melaratest.ResponsesTextStep("resp_1", "test-model", "First answer.", false),
		melaratest.ResponsesTextStep("resp_2", "test-model", "Follow-up answer.", false),
	)
	client := srv.Client()

	first, err := client.CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "First question",
	})
	if err != nil || first.Text != "First answer." {
		t.Fatalf("first turn failed: res=%#v err=%v", first, err)
	}

	second, err := client.CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		State:  first.State,
		Prompt: "Second question",
	})
	if err != nil || second.Text != "Follow-up answer." {
		t.Fatalf("follow-up turn failed: res=%#v err=%v", second, err)
	}
	if !strings.Contains(string(srv.Requests()[1].Body), "Second question") {
		t.Fatalf("expected follow-up prompt in second request body: %s", string(srv.Requests()[1].Body))
	}

	truncSrv := melaratest.NewServer(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data: {\"type\":\"response.output_text.delta\",\"delta\":\"half\"}\n\n"))
	})
	_, err = truncSrv.Client().CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "Truncate",
		Stream: true,
	})
	if err == nil {
		t.Fatal("expected error for truncated SSE stream without terminal event or [DONE]")
	}

	bareErrSrv := melaratest.NewServer(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data: {\"type\":\"error\",\"code\":\"guardrail_blocked\",\"message\":\"Blocked\"}\n\n"))
	})
	_, err = bareErrSrv.Client().CallModel(context.Background(), melara.CallModelRequest{
		Model:  "test-model",
		Prompt: "Blocked",
		Stream: true,
	})
	var forbidden *sdkerrors.ForbiddenResponseError
	if !errors.As(err, &forbidden) {
		t.Fatalf("expected ForbiddenResponseError for bare SSE error event, got %T (%v)", err, err)
	}
}
