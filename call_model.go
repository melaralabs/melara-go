package melara

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/melaralabs/melara-go/internal/hooks"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/retry"
	"github.com/melaralabs/melara-go/types/stream"
)

type ConversationStatus string

const (
	ConversationStatusCompleted          ConversationStatus = "completed"
	ConversationStatusAwaitingApproval   ConversationStatus = "awaiting_approval"
	ConversationStatusAwaitingToolOutput ConversationStatus = "awaiting_tool_output"
	ConversationStatusStopped            ConversationStatus = "stopped"
	ConversationStatusIncomplete         ConversationStatus = "incomplete"
	ConversationStatusFailed             ConversationStatus = "failed"
)

const (
	ServerToolWebSearch       = "melara:web_search"
	ServerToolWebFetch        = "melara:web_fetch"
	ServerToolAdvisor         = "melara:advisor"
	ServerToolSubagent        = "melara:subagent"
	ServerToolFusion          = "melara:fusion"
	ServerToolApplyPatch      = "melara:apply_patch"
	ServerToolFiles           = "melara:files"
	ServerToolImageGeneration = "melara:image_generation"
	ServerToolDatetime        = "melara:datetime"
	ServerToolDocsSearch      = "melara:docs_search"
	ServerToolToolSearch      = "melara:tool_search"
	ServerToolSearchModels    = "melara:search_models"
)

var MelaraServerToolNames = []string{
	"web_search",
	"web_fetch",
	"advisor",
	"subagent",
	"fusion",
	"apply_patch",
	"files",
	"image_generation",
	"datetime",
	"docs_search",
	"tool_search",
	"search_models",
}

type ServerTool struct {
	Type       string         `json:"type"`
	Parameters map[string]any `json:"parameters,omitempty"`
}

func NewServerTool(name string, params map[string]any) ServerTool {
	toolType := name
	if !strings.HasPrefix(toolType, "melara:") {
		toolType = "melara:" + toolType
	}
	return ServerTool{Type: toolType, Parameters: params}
}

type PendingToolCall struct {
	CallID    string          `json:"call_id"`
	Name      string          `json:"name"`
	Arguments string          `json:"arguments"`
	Parsed    json.RawMessage `json:"parsed,omitempty"`
}

type ToolOutputInput struct {
	CallID string `json:"call_id"`
	Output any    `json:"output"`
	Error  string `json:"error,omitempty"`
}

type ExecutedToolResult struct {
	CallID            string `json:"call_id"`
	Name              string `json:"name"`
	Output            string `json:"output"`
	PreliminaryEvents []any  `json:"preliminary_events,omitempty"`
	Rejected          bool   `json:"rejected,omitempty"`
	Error             string `json:"error,omitempty"`
}

type ConversationState struct {
	Model              string               `json:"model"`
	Input              []map[string]any     `json:"input"`
	PendingApprovals   []PendingToolCall    `json:"pending_approvals,omitempty"`
	PendingToolOutputs []PendingToolCall    `json:"pending_tool_outputs,omitempty"`
	UnsentOutputs      []ExecutedToolResult `json:"unsent_outputs,omitempty"`
	TurnCount          int                  `json:"turn_count"`
	Status             ConversationStatus   `json:"status"`
}

type CallModelEvent struct {
	Type     string           `json:"type"`
	Turn     int              `json:"turn"`
	Delta    string           `json:"delta,omitempty"`
	CallID   string           `json:"call_id,omitempty"`
	ToolName string           `json:"tool_name,omitempty"`
	Payload  any              `json:"payload,omitempty"`
	Pending  *PendingToolCall `json:"pending,omitempty"`
}

type ToolCallInput struct {
	CallID       string
	Name         string
	RawArguments string
	Arguments    json.RawMessage
	Turn         int
}

type AgentTool struct {
	Name                string
	Description         string
	Parameters          map[string]any
	Strict              *bool
	RequireApproval     bool
	RequireApprovalFunc func(ctx context.Context, call PendingToolCall) (bool, error)
	ValidateInput       func(raw json.RawMessage) error
	// Execute runs the tool. Leave nil for client-executed manual tools that pause the run.
	Execute func(ctx context.Context, input ToolCallInput, emit func(any)) (any, error)
}

type StopContext struct {
	Turns       int
	TotalTokens int64
	LastStatus  string
	ToolResults []ExecutedToolResult
}

type StopCondition func(ctx StopContext) bool

func StepCountIs(maxSteps int) StopCondition {
	return func(sc StopContext) bool {
		return maxSteps > 0 && sc.Turns >= maxSteps
	}
}

func HasToolCall(toolName string) StopCondition {
	return func(sc StopContext) bool {
		for _, r := range sc.ToolResults {
			if r.Name == toolName {
				return true
			}
		}
		return false
	}
}

func MaxTokensUsed(limit int64) StopCondition {
	return func(sc StopContext) bool {
		return limit > 0 && sc.TotalTokens >= limit
	}
}

func FinishReasonIs(status string) StopCondition {
	return func(sc StopContext) bool {
		return sc.LastStatus == status
	}
}

type ResumeDecision struct {
	Approve     []string
	Reject      map[string]string
	ToolOutputs []ToolOutputInput
}

type CallModelRequest struct {
	Model             string
	Prompt            string
	Input             []map[string]any
	Instructions      string
	MaxOutputTokens   *int64
	Temperature       *float64
	TopP              *float64
	Reasoning         *components.ReasoningConfig
	Guardrails        []string
	Tools             []AgentTool
	ServerTools       []ServerTool
	ToolChoice        any
	ParallelToolCalls *bool
	MaxTurns          int
	StopWhen          []StopCondition
	Stream            bool
	OnEvent           func(CallModelEvent)
	State             *ConversationState
	ApproveToolCalls  []string
	RejectToolCalls   map[string]string
	ToolOutputs       []ToolOutputInput
	Hooks             *HooksManager
	DoomLoop          *DoomLoopDetector
	Options           []operations.Option
}

type CallModelResult struct {
	Status             ConversationStatus
	Text               string
	Reasoning          string
	Response           map[string]any
	PendingApprovals   []PendingToolCall
	PendingToolOutputs []PendingToolCall
	ToolResults        []ExecutedToolResult
	Turns              int
	TotalTokens        int64
	State              *ConversationState

	sdk *Melara
	req CallModelRequest
}

func (r *CallModelResult) RequiresApproval() bool {
	return r != nil && r.Status == ConversationStatusAwaitingApproval && len(r.PendingApprovals) > 0
}

func (r *CallModelResult) RequiresToolOutputs() bool {
	return r != nil && r.Status == ConversationStatusAwaitingToolOutput && len(r.PendingToolOutputs) > 0
}

func (r *CallModelResult) Resume(ctx context.Context, decision ResumeDecision) (*CallModelResult, error) {
	if r == nil || r.sdk == nil {
		return nil, errors.New(locales.CallModelNoResponse)
	}
	nextReq := r.req
	nextReq.Prompt = ""
	nextReq.Input = nil
	nextReq.State = cloneState(r.State)
	nextReq.ApproveToolCalls = decision.Approve
	nextReq.RejectToolCalls = decision.Reject
	nextReq.ToolOutputs = decision.ToolOutputs
	return r.sdk.CallModel(ctx, nextReq)
}

func cloneState(s *ConversationState) *ConversationState {
	if s == nil {
		return nil
	}
	raw, err := json.Marshal(s)
	if err != nil {
		cp := *s
		return &cp
	}
	var out ConversationState
	if json.Unmarshal(raw, &out) != nil {
		cp := *s
		return &cp
	}
	return &out
}

func encodeToolValue(value any) string {
	if value == nil {
		return "null"
	}
	if s, ok := value.(string); ok {
		return s
	}
	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(b)
}

func isForcedToolChoice(choice any) bool {
	if choice == nil {
		return false
	}
	if s, ok := choice.(string); ok {
		return s == "required"
	}
	if m, ok := choice.(map[string]any); ok {
		t, _ := m["type"].(string)
		if t == "allowed_tools" {
			mode, _ := m["mode"].(string)
			return mode == "required"
		}
		return t != "auto" && t != "none"
	}
	raw, err := json.Marshal(choice)
	if err != nil || string(raw) == "null" {
		return false
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s == "required"
	}
	var obj map[string]any
	if json.Unmarshal(raw, &obj) == nil {
		t, _ := obj["type"].(string)
		if t == "allowed_tools" {
			mode, _ := obj["mode"].(string)
			return mode == "required"
		}
		return t != "auto" && t != "none"
	}
	return false
}

func normalizeToolOutput(res ExecutedToolResult) map[string]any {
	return map[string]any{
		"type":    "function_call_output",
		"call_id": res.CallID,
		"output":  res.Output,
	}
}

func (s *Melara) CallModel(ctx context.Context, req CallModelRequest) (*CallModelResult, error) {
	model := strings.TrimSpace(req.Model)
	if model == "" && req.State != nil {
		model = strings.TrimSpace(req.State.Model)
	}
	if model == "" {
		return nil, errors.New(locales.CallModelMissingModel)
	}

	toolMap := make(map[string]AgentTool, len(req.Tools))
	wireTools := make([]map[string]any, 0, len(req.Tools))
	for _, tool := range req.Tools {
		if _, dup := toolMap[tool.Name]; dup {
			return nil, fmt.Errorf(locales.ToolDuplicateName, tool.Name)
		}
		toolMap[tool.Name] = tool
		def := map[string]any{
			"type": "function",
			"name": tool.Name,
		}
		if tool.Description != "" {
			def["description"] = tool.Description
		}
		if tool.Parameters != nil {
			def["parameters"] = tool.Parameters
		} else {
			def["parameters"] = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		if tool.Strict != nil {
			def["strict"] = *tool.Strict
		}
		wireTools = append(wireTools, def)
	}
	for _, st := range req.ServerTools {
		toolType := strings.TrimSpace(st.Type)
		if toolType == "" {
			continue
		}
		if !strings.HasPrefix(toolType, "melara:") {
			toolType = "melara:" + toolType
		}
		def := map[string]any{"type": toolType}
		if len(st.Parameters) > 0 {
			def["parameters"] = st.Parameters
		}
		wireTools = append(wireTools, def)
	}

	newItems := make([]map[string]any, 0, len(req.Input)+1)
	for _, item := range req.Input {
		newItems = append(newItems, item)
	}
	if req.Prompt != "" {
		newItems = append(newItems, map[string]any{
			"role":    "user",
			"content": req.Prompt,
		})
	}

	state := cloneState(req.State)
	if state == nil {
		state = &ConversationState{
			Model:  model,
			Input:  []map[string]any{},
			Status: ConversationStatusCompleted,
		}
	} else if state.Model == "" {
		state.Model = model
	}

	emit := func(ev CallModelEvent) {
		if req.OnEvent != nil {
			req.OnEvent(ev)
		}
	}

	allToolResults := make([]ExecutedToolResult, 0)
	if req.Hooks != nil && len(state.PendingApprovals) == 0 && len(state.PendingToolOutputs) == 0 {
		decision := req.Hooks.Run(ctx, HookContextData{
			Event:  HookEventUserPromptSubmit,
			Turn:   state.TurnCount,
			Prompt: promptHookPayload(req.Prompt, req.Input),
		})
		if !decision.Allow {
			state.Status = ConversationStatusStopped
			emit(CallModelEvent{Type: "turn.end", Turn: state.TurnCount, Payload: decision.Reason})
			return &CallModelResult{
				Status: ConversationStatusStopped,
				Turns:  state.TurnCount,
				State:  cloneState(state),
				sdk:    s,
				req:    req,
			}, nil
		}
	}
	if len(state.PendingApprovals) == 0 && len(state.PendingToolOutputs) == 0 && len(newItems) > 0 {
		state.Input = append(state.Input, newItems...)
	}
	if len(state.PendingApprovals) > 0 || len(state.PendingToolOutputs) > 0 {
		paused, doomTripped, resumedResults, err := s.applyResumeDecisions(ctx, state, toolMap, req, emit)
		if err != nil {
			return nil, err
		}
		allToolResults = append(allToolResults, resumedResults...)
		if doomTripped != "" {
			doomMsg := fmt.Sprintf(locales.DoomLoopStopped, doomTripped)
			stoppedPending := finalizePendingForDoomLoop(state.PendingApprovals, state.PendingToolOutputs, doomMsg)
			for _, item := range stoppedPending {
				state.UnsentOutputs = append(state.UnsentOutputs, item)
				allToolResults = append(allToolResults, item)
				evType := "tool.result"
				if item.Rejected {
					evType = "tool.rejected"
				}
				emit(CallModelEvent{Type: evType, Turn: state.TurnCount, CallID: item.CallID, ToolName: item.Name, Payload: item})
			}
			state.PendingApprovals = nil
			state.PendingToolOutputs = nil
			for _, item := range state.UnsentOutputs {
				state.Input = append(state.Input, normalizeToolOutput(item))
			}
			state.UnsentOutputs = nil
			state.Status = ConversationStatusStopped
			emit(CallModelEvent{Type: "turn.end", Turn: state.TurnCount, Payload: doomMsg})
			return &CallModelResult{
				Status:      ConversationStatusStopped,
				ToolResults: allToolResults,
				Turns:       state.TurnCount,
				State:       cloneState(state),
				sdk:         s,
				req:         req,
			}, nil
		}
		if paused {
			return &CallModelResult{
				Status:             state.Status,
				PendingApprovals:   state.PendingApprovals,
				PendingToolOutputs: state.PendingToolOutputs,
				ToolResults:        allToolResults,
				Turns:              state.TurnCount,
				State:              cloneState(state),
				sdk:                s,
				req:                req,
			}, nil
		}
		for _, item := range state.UnsentOutputs {
			state.Input = append(state.Input, normalizeToolOutput(item))
		}
		state.UnsentOutputs = nil
	}

	maxTurns := req.MaxTurns
	if maxTurns <= 0 {
		maxTurns = 10
	}
	useStream := req.Stream || req.OnEvent != nil
	activeToolChoice := req.ToolChoice

	var lastResponse map[string]any
	var lastText string
	var lastReasoning string
	var totalTokens int64

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		state.TurnCount++
		emit(CallModelEvent{Type: "turn.start", Turn: state.TurnCount})

		wireBody := map[string]any{
			"model":  state.Model,
			"input":  state.Input,
			"store":  false,
			"stream": useStream,
		}
		if req.Instructions != "" {
			wireBody["instructions"] = req.Instructions
		}
		if req.MaxOutputTokens != nil {
			wireBody["max_output_tokens"] = *req.MaxOutputTokens
		}
		if req.Temperature != nil {
			wireBody["temperature"] = *req.Temperature
		}
		if req.TopP != nil {
			wireBody["top_p"] = *req.TopP
		}
		if req.Reasoning != nil {
			wireBody["reasoning"] = req.Reasoning
		}
		if len(req.Guardrails) > 0 {
			wireBody["guardrails"] = req.Guardrails
		}
		if len(wireTools) > 0 {
			wireBody["tools"] = wireTools
		}
		if activeToolChoice != nil {
			wireBody["tool_choice"] = activeToolChoice
		}
		if req.ParallelToolCalls != nil {
			wireBody["parallel_tool_calls"] = *req.ParallelToolCalls
		}

		turnResp, text, reasoning, err := s.sendResponsesTurn(ctx, wireBody, useStream, state.TurnCount, req.Options, emit)
		if isForcedToolChoice(activeToolChoice) {
			activeToolChoice = nil
			req.ToolChoice = nil
		}
		if err != nil {
			return nil, err
		}
		lastResponse = turnResp
		lastText = text
		lastReasoning = reasoning
		totalTokens += extractTotalTokens(turnResp)

		outputItems := extractOutputItems(turnResp)
		calls := extractFunctionCalls(outputItems)
		respStatus, _ := turnResp["status"].(string)
		if respStatus == "" {
			respStatus = "completed"
		}
		if respStatus != "completed" {
			for _, outItem := range outputItems {
				if typ, _ := outItem["type"].(string); typ != "function_call" {
					state.Input = append(state.Input, outItem)
				}
			}
			if respStatus == "incomplete" {
				state.Status = ConversationStatusIncomplete
			} else {
				state.Status = ConversationStatusFailed
			}
			emit(CallModelEvent{Type: "turn.end", Turn: state.TurnCount, Payload: respStatus})
			break
		}
		for _, outItem := range outputItems {
			state.Input = append(state.Input, outItem)
		}

		if len(calls) == 0 {
			state.Status = ConversationStatusCompleted
			emit(CallModelEvent{Type: "turn.end", Turn: state.TurnCount, Payload: respStatus})
			if checkStopConditions(req.StopWhen, StopContext{
				Turns:       state.TurnCount,
				TotalTokens: totalTokens,
				LastStatus:  respStatus,
				ToolResults: allToolResults,
			}) {
				state.Status = ConversationStatusStopped
			}
			break
		}

		var approvals []PendingToolCall
		var manualOutputs []PendingToolCall
		orderedSlots := make([]*ExecutedToolResult, len(calls))

		type doomEntry struct {
			name string
			args json.RawMessage
		}
		doomEntries := make([]*doomEntry, len(calls))

		type runnableCall struct {
			idx  int
			tool AgentTool
			call PendingToolCall
		}
		var runnable []runnableCall

		for idx, call := range calls {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			tool, exists := toolMap[call.Name]
			if !exists {
				errText := fmt.Sprintf(locales.ToolNotFound, call.Name)
				res := ExecutedToolResult{
					CallID: call.CallID,
					Name:   call.Name,
					Output: encodeToolValue(map[string]any{"error": errText}),
					Error:  errText,
				}
				resCopy := res
				orderedSlots[idx] = &resCopy
				doomEntries[idx] = &doomEntry{name: call.Name, args: rawArgsForFingerprint(call.Arguments)}
				emit(CallModelEvent{Type: "tool.result", Turn: state.TurnCount, CallID: call.CallID, ToolName: call.Name, Payload: res})
				continue
			}

			rawJSON, parseErr := parseJSONArgs(call.Arguments)
			if parseErr != nil {
				errText := fmt.Sprintf(locales.ToolInvalidArguments, call.Name, parseErr)
				res := ExecutedToolResult{
					CallID: call.CallID,
					Name:   call.Name,
					Output: encodeToolValue(map[string]any{"error": errText}),
					Error:  errText,
				}
				resCopy := res
				orderedSlots[idx] = &resCopy
				doomEntries[idx] = &doomEntry{name: call.Name, args: rawArgsForFingerprint(call.Arguments)}
				emit(CallModelEvent{Type: "tool.result", Turn: state.TurnCount, CallID: call.CallID, ToolName: call.Name, Payload: res})
				continue
			}
			call.Parsed = rawJSON

			if tool.ValidateInput != nil {
				if valErr := tool.ValidateInput(rawJSON); valErr != nil {
					errText := fmt.Sprintf(locales.ToolInvalidArguments, call.Name, valErr)
					res := ExecutedToolResult{
						CallID: call.CallID,
						Name:   call.Name,
						Output: encodeToolValue(map[string]any{"error": errText}),
						Error:  errText,
					}
					resCopy := res
					orderedSlots[idx] = &resCopy
					doomEntries[idx] = &doomEntry{name: call.Name, args: rawJSON}
					emit(CallModelEvent{Type: "tool.result", Turn: state.TurnCount, CallID: call.CallID, ToolName: call.Name, Payload: res})
					continue
				}
			}

			needsApproval := tool.RequireApproval
			if !needsApproval && tool.RequireApprovalFunc != nil {
				var checkErr error
				needsApproval, checkErr = tool.RequireApprovalFunc(ctx, call)
				if checkErr != nil {
					return nil, checkErr
				}
			}
			if needsApproval {
				approvals = append(approvals, call)
				pendingCopy := call
				emit(CallModelEvent{Type: "tool.approval_required", Turn: state.TurnCount, CallID: call.CallID, ToolName: call.Name, Pending: &pendingCopy})
				continue
			}
			if tool.Execute == nil {
				manualOutputs = append(manualOutputs, call)
				pendingCopy := call
				emit(CallModelEvent{Type: "tool.output_required", Turn: state.TurnCount, CallID: call.CallID, ToolName: call.Name, Pending: &pendingCopy})
				continue
			}

			if req.Hooks != nil {
				pre := req.Hooks.Run(ctx, HookContextData{
					Event:    HookEventPreToolUse,
					Turn:     state.TurnCount,
					ToolName: call.Name,
					CallID:   call.CallID,
					Args:     call.Parsed,
				})
				if !pre.Allow {
					reason := pre.Reason
					if reason == "" {
						reason = locales.ToolRejectedByUser
					}
					res := ExecutedToolResult{
						CallID:   call.CallID,
						Name:     call.Name,
						Output:   encodeToolValue(map[string]any{"error": reason, "rejected": true}),
						Rejected: true,
						Error:    reason,
					}
					resCopy := res
					orderedSlots[idx] = &resCopy
					doomEntries[idx] = &doomEntry{name: call.Name, args: call.Parsed}
					emit(CallModelEvent{Type: "tool.rejected", Turn: state.TurnCount, CallID: call.CallID, ToolName: call.Name, Payload: res})
					continue
				}
				if len(pre.UpdatedArgs) > 0 {
					revalidated, valErr := revalidateUpdatedArgs(tool, pre.UpdatedArgs)
					if valErr != nil {
						errText := fmt.Sprintf(locales.ToolInvalidArguments, call.Name, valErr)
						res := ExecutedToolResult{
							CallID: call.CallID,
							Name:   call.Name,
							Output: encodeToolValue(map[string]any{"error": errText}),
							Error:  errText,
						}
						resCopy := res
						orderedSlots[idx] = &resCopy
						doomEntries[idx] = &doomEntry{name: call.Name, args: pre.UpdatedArgs}
						emit(CallModelEvent{Type: "tool.result", Turn: state.TurnCount, CallID: call.CallID, ToolName: call.Name, Payload: res})
						continue
					}
					call.Parsed = revalidated
					call.Arguments = string(revalidated)
				}
			}

			doomEntries[idx] = &doomEntry{name: call.Name, args: call.Parsed}
			runnable = append(runnable, runnableCall{idx: idx, tool: tool, call: call})
		}

		if len(runnable) > 0 {
			const maxConcurrentTools = 8
			sem := make(chan struct{}, maxConcurrentTools)
			var wg sync.WaitGroup
			var emitMu sync.Mutex
			safeEmit := func(ev CallModelEvent) {
				emitMu.Lock()
				defer emitMu.Unlock()
				emit(ev)
			}
			execErrs := make([]error, len(runnable))
			for rIdx, item := range runnable {
				wg.Add(1)
				go func(pos int, rc runnableCall) {
					defer wg.Done()
					sem <- struct{}{}
					defer func() { <-sem }()
					res, execErr := runAgentTool(ctx, rc.tool, rc.call, state.TurnCount, safeEmit)
					if execErr != nil {
						execErrs[pos] = execErr
						return
					}
					resCopy := res
					orderedSlots[rc.idx] = &resCopy
				}(rIdx, item)
			}
			wg.Wait()
			for _, execErr := range execErrs {
				if execErr != nil {
					return nil, execErr
				}
			}
		}

		var autoOutputs []ExecutedToolResult
		for _, slot := range orderedSlots {
			if slot != nil {
				autoOutputs = append(autoOutputs, *slot)
				allToolResults = append(allToolResults, *slot)
			}
		}
		if req.Hooks != nil {
			for _, rc := range runnable {
				if slot := orderedSlots[rc.idx]; slot != nil {
					slotCopy := *slot
					req.Hooks.Run(ctx, HookContextData{
						Event:    HookEventPostToolUse,
						Turn:     state.TurnCount,
						ToolName: rc.call.Name,
						CallID:   rc.call.CallID,
						Args:     rc.call.Parsed,
						Result:   &slotCopy,
					})
				}
			}
		}
		if req.DoomLoop != nil {
			trippedTool := ""
			for idx, slot := range orderedSlots {
				entry := doomEntries[idx]
				if slot != nil && entry != nil && req.DoomLoop.Record(entry.name, entry.args, slot.Error) && trippedTool == "" {
					trippedTool = entry.name
				}
			}
			if trippedTool != "" {
				doomMsg := fmt.Sprintf(locales.DoomLoopStopped, trippedTool)
				stoppedPending := finalizePendingForDoomLoop(approvals, manualOutputs, doomMsg)
				for _, item := range stoppedPending {
					autoOutputs = append(autoOutputs, item)
					allToolResults = append(allToolResults, item)
					evType := "tool.result"
					if item.Rejected {
						evType = "tool.rejected"
					}
					emit(CallModelEvent{Type: evType, Turn: state.TurnCount, CallID: item.CallID, ToolName: item.Name, Payload: item})
				}
				for _, out := range autoOutputs {
					state.Input = append(state.Input, normalizeToolOutput(out))
				}
				state.Status = ConversationStatusStopped
				emit(CallModelEvent{Type: "turn.end", Turn: state.TurnCount, Payload: doomMsg})
				return &CallModelResult{
					Status:      ConversationStatusStopped,
					Text:        lastText,
					Reasoning:   lastReasoning,
					Response:    lastResponse,
					ToolResults: allToolResults,
					Turns:       state.TurnCount,
					TotalTokens: totalTokens,
					State:       cloneState(state),
					sdk:         s,
					req:         req,
				}, nil
			}
		}

		if len(approvals) > 0 || len(manualOutputs) > 0 {
			state.PendingApprovals = approvals
			state.PendingToolOutputs = manualOutputs
			state.UnsentOutputs = autoOutputs
			if len(approvals) > 0 {
				state.Status = ConversationStatusAwaitingApproval
			} else {
				state.Status = ConversationStatusAwaitingToolOutput
			}
			emit(CallModelEvent{Type: "turn.end", Turn: state.TurnCount, Payload: string(state.Status)})
			return &CallModelResult{
				Status:             state.Status,
				Text:               lastText,
				Reasoning:          lastReasoning,
				Response:           lastResponse,
				PendingApprovals:   state.PendingApprovals,
				PendingToolOutputs: state.PendingToolOutputs,
				ToolResults:        allToolResults,
				Turns:              state.TurnCount,
				TotalTokens:        totalTokens,
				State:              cloneState(state),
				sdk:                s,
				req:                req,
			}, nil
		}

		for _, out := range autoOutputs {
			state.Input = append(state.Input, normalizeToolOutput(out))
		}
		emit(CallModelEvent{Type: "turn.end", Turn: state.TurnCount, Payload: respStatus})

		if checkStopConditions(req.StopWhen, StopContext{
			Turns:       state.TurnCount,
			TotalTokens: totalTokens,
			LastStatus:  respStatus,
			ToolResults: allToolResults,
		}) || state.TurnCount >= maxTurns {
			state.Status = ConversationStatusStopped
			break
		}
	}

	return &CallModelResult{
		Status:      state.Status,
		Text:        lastText,
		Reasoning:   lastReasoning,
		Response:    lastResponse,
		ToolResults: allToolResults,
		Turns:       state.TurnCount,
		TotalTokens: totalTokens,
		State:       cloneState(state),
		sdk:         s,
		req:         req,
	}, nil
}

func (s *Melara) applyResumeDecisions(
	ctx context.Context,
	state *ConversationState,
	toolMap map[string]AgentTool,
	req CallModelRequest,
	emit func(CallModelEvent),
) (bool, string, []ExecutedToolResult, error) {
	approveSet := make(map[string]struct{}, len(req.ApproveToolCalls))
	for _, id := range req.ApproveToolCalls {
		approveSet[id] = struct{}{}
	}
	for id := range req.RejectToolCalls {
		if _, both := approveSet[id]; both {
			return false, "", nil, fmt.Errorf(locales.ToolCallIDConflict, id)
		}
	}

	outputByID := make(map[string]ToolOutputInput, len(req.ToolOutputs))
	for _, provided := range req.ToolOutputs {
		outputByID[provided.CallID] = provided
	}

	var results []ExecutedToolResult
	var remainingApprovals []PendingToolCall
	var doomTripped string
	for _, pending := range state.PendingApprovals {
		if _, approved := approveSet[pending.CallID]; approved {
			tool, exists := toolMap[pending.Name]
			if !exists {
				errText := fmt.Sprintf(locales.ToolNotFound, pending.Name)
				res := ExecutedToolResult{
					CallID: pending.CallID,
					Name:   pending.Name,
					Output: encodeToolValue(map[string]any{"error": errText}),
					Error:  errText,
				}
				state.UnsentOutputs = append(state.UnsentOutputs, res)
				results = append(results, res)
				if req.DoomLoop != nil && req.DoomLoop.Record(pending.Name, rawArgsForFingerprint(pending.Arguments), res.Error) && doomTripped == "" {
					doomTripped = pending.Name
				}
				continue
			}
			if tool.Execute == nil {
				state.PendingToolOutputs = append(state.PendingToolOutputs, pending)
				continue
			}
			rawJSON, parseErr := parseJSONArgs(pending.Arguments)
			if parseErr != nil {
				errText := fmt.Sprintf(locales.ToolInvalidArguments, pending.Name, parseErr)
				res := ExecutedToolResult{
					CallID: pending.CallID,
					Name:   pending.Name,
					Output: encodeToolValue(map[string]any{"error": errText}),
					Error:  errText,
				}
				state.UnsentOutputs = append(state.UnsentOutputs, res)
				results = append(results, res)
				emit(CallModelEvent{Type: "tool.result", Turn: state.TurnCount, CallID: pending.CallID, ToolName: pending.Name, Payload: res})
				if req.DoomLoop != nil && req.DoomLoop.Record(pending.Name, rawArgsForFingerprint(pending.Arguments), res.Error) && doomTripped == "" {
					doomTripped = pending.Name
				}
				continue
			}
			if tool.ValidateInput != nil {
				if valErr := tool.ValidateInput(rawJSON); valErr != nil {
					errText := fmt.Sprintf(locales.ToolInvalidArguments, pending.Name, valErr)
					res := ExecutedToolResult{
						CallID: pending.CallID,
						Name:   pending.Name,
						Output: encodeToolValue(map[string]any{"error": errText}),
						Error:  errText,
					}
					state.UnsentOutputs = append(state.UnsentOutputs, res)
					results = append(results, res)
					emit(CallModelEvent{Type: "tool.result", Turn: state.TurnCount, CallID: pending.CallID, ToolName: pending.Name, Payload: res})
					if req.DoomLoop != nil && req.DoomLoop.Record(pending.Name, rawJSON, res.Error) && doomTripped == "" {
						doomTripped = pending.Name
					}
					continue
				}
			}
			pending.Parsed = rawJSON
			if req.Hooks != nil {
				pre := req.Hooks.Run(ctx, HookContextData{
					Event:    HookEventPreToolUse,
					Turn:     state.TurnCount,
					ToolName: pending.Name,
					CallID:   pending.CallID,
					Args:     pending.Parsed,
				})
				if !pre.Allow {
					reason := pre.Reason
					if reason == "" {
						reason = locales.ToolRejectedByUser
					}
					res := ExecutedToolResult{
						CallID:   pending.CallID,
						Name:     pending.Name,
						Output:   encodeToolValue(map[string]any{"error": reason, "rejected": true}),
						Rejected: true,
						Error:    reason,
					}
					state.UnsentOutputs = append(state.UnsentOutputs, res)
					results = append(results, res)
					emit(CallModelEvent{Type: "tool.rejected", Turn: state.TurnCount, CallID: pending.CallID, ToolName: pending.Name, Payload: res})
					if req.DoomLoop != nil && req.DoomLoop.Record(pending.Name, pending.Parsed, res.Error) && doomTripped == "" {
						doomTripped = pending.Name
					}
					continue
				}
				if len(pre.UpdatedArgs) > 0 {
					revalidated, valErr := revalidateUpdatedArgs(tool, pre.UpdatedArgs)
					if valErr != nil {
						errText := fmt.Sprintf(locales.ToolInvalidArguments, pending.Name, valErr)
						res := ExecutedToolResult{
							CallID: pending.CallID,
							Name:   pending.Name,
							Output: encodeToolValue(map[string]any{"error": errText}),
							Error:  errText,
						}
						state.UnsentOutputs = append(state.UnsentOutputs, res)
						results = append(results, res)
						emit(CallModelEvent{Type: "tool.result", Turn: state.TurnCount, CallID: pending.CallID, ToolName: pending.Name, Payload: res})
						if req.DoomLoop != nil && req.DoomLoop.Record(pending.Name, pre.UpdatedArgs, res.Error) && doomTripped == "" {
							doomTripped = pending.Name
						}
						continue
					}
					pending.Parsed = revalidated
					pending.Arguments = string(revalidated)
				}
			}
			res, err := runAgentTool(ctx, tool, pending, state.TurnCount, emit)
			if err != nil {
				return false, "", nil, err
			}
			if req.Hooks != nil {
				resCopy := res
				req.Hooks.Run(ctx, HookContextData{
					Event:    HookEventPostToolUse,
					Turn:     state.TurnCount,
					ToolName: pending.Name,
					CallID:   pending.CallID,
					Args:     pending.Parsed,
					Result:   &resCopy,
				})
			}
			state.UnsentOutputs = append(state.UnsentOutputs, res)
			results = append(results, res)
			if req.DoomLoop != nil && req.DoomLoop.Record(pending.Name, pending.Parsed, res.Error) && doomTripped == "" {
				doomTripped = pending.Name
			}
			continue
		}
		if reason, rejected := req.RejectToolCalls[pending.CallID]; rejected {
			msg := strings.TrimSpace(reason)
			if msg == "" {
				msg = locales.ToolRejectedByUser
			}
			res := ExecutedToolResult{
				CallID:   pending.CallID,
				Name:     pending.Name,
				Output:   encodeToolValue(map[string]any{"error": msg, "rejected": true}),
				Rejected: true,
				Error:    msg,
			}
			state.UnsentOutputs = append(state.UnsentOutputs, res)
			results = append(results, res)
			emit(CallModelEvent{Type: "tool.rejected", Turn: state.TurnCount, CallID: pending.CallID, ToolName: pending.Name, Payload: res})
			continue
		}
		remainingApprovals = append(remainingApprovals, pending)
	}
	state.PendingApprovals = remainingApprovals

	var remainingOutputs []PendingToolCall
	for _, pending := range state.PendingToolOutputs {
		if provided, ok := outputByID[pending.CallID]; ok {
			outStr := encodeToolValue(provided.Output)
			if provided.Error != "" {
				outStr = encodeToolValue(map[string]any{"error": provided.Error})
			}
			res := ExecutedToolResult{
				CallID: pending.CallID,
				Name:   pending.Name,
				Output: outStr,
				Error:  provided.Error,
			}
			state.UnsentOutputs = append(state.UnsentOutputs, res)
			results = append(results, res)
			emit(CallModelEvent{Type: "tool.result", Turn: state.TurnCount, CallID: pending.CallID, ToolName: pending.Name, Payload: res})
			continue
		}
		remainingOutputs = append(remainingOutputs, pending)
	}
	state.PendingToolOutputs = remainingOutputs

	if doomTripped != "" {
		return false, doomTripped, results, nil
	}
	if len(state.PendingApprovals) > 0 {
		state.Status = ConversationStatusAwaitingApproval
		return true, "", results, nil
	}
	if len(state.PendingToolOutputs) > 0 {
		state.Status = ConversationStatusAwaitingToolOutput
		return true, "", results, nil
	}
	return false, "", results, nil
}

func runAgentTool(
	ctx context.Context,
	tool AgentTool,
	call PendingToolCall,
	turn int,
	emit func(CallModelEvent),
) (ExecutedToolResult, error) {
	if err := ctx.Err(); err != nil {
		return ExecutedToolResult{}, err
	}
	var prelim []any
	val, err := tool.Execute(ctx, ToolCallInput{
		CallID:       call.CallID,
		Name:         call.Name,
		RawArguments: call.Arguments,
		Arguments:    call.Parsed,
		Turn:         turn,
	}, func(ev any) {
		prelim = append(prelim, ev)
		emit(CallModelEvent{
			Type:     "tool.preliminary_result",
			Turn:     turn,
			CallID:   call.CallID,
			ToolName: call.Name,
			Payload:  ev,
		})
	})
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return ExecutedToolResult{}, err
		}
		res := ExecutedToolResult{
			CallID:            call.CallID,
			Name:              call.Name,
			Output:            encodeToolValue(map[string]any{"error": err.Error()}),
			PreliminaryEvents: prelim,
			Error:             err.Error(),
		}
		emit(CallModelEvent{Type: "tool.result", Turn: turn, CallID: call.CallID, ToolName: call.Name, Payload: res})
		return res, nil
	}
	res := ExecutedToolResult{
		CallID:            call.CallID,
		Name:              call.Name,
		Output:            encodeToolValue(val),
		PreliminaryEvents: prelim,
	}
	emit(CallModelEvent{Type: "tool.result", Turn: turn, CallID: call.CallID, ToolName: call.Name, Payload: res})
	return res, nil
}

func (s *Melara) sendResponsesTurn(
	ctx context.Context,
	wireBody map[string]any,
	useStream bool,
	turn int,
	opts []operations.Option,
	emit func(CallModelEvent),
) (map[string]any, string, string, error) {
	o, base, err := s.callOptions(opts)
	if err != nil {
		return nil, "", "", err
	}
	target, err := url.JoinPath(base, "/responses")
	if err != nil {
		return nil, "", "", fmt.Errorf(locales.ErrorGeneratingURL, err)
	}
	payload, err := json.Marshal(wireBody)
	if err != nil {
		return nil, "", "", err
	}
	req, err := s.newRequest(ctx, "POST", target, payload, o)
	if err != nil {
		return nil, "", "", err
	}
	if useStream {
		req.Header.Set("Accept", "text/event-stream, application/json")
	}
	retries := o.Retries
	if retries == nil {
		retries = s.sdkConfiguration.RetryConfig
	}
	if retries == nil {
		retries = retry.DefaultConfig()
	}
	hookCtx := s.hookContext(ctx, "callModel", base)

	timeout := o.Timeout
	if timeout == nil {
		timeout = s.sdkConfiguration.Timeout
	}
	if timeout != nil {
		bounded, cancel := context.WithTimeout(ctx, *timeout)
		defer cancel()
		req = req.WithContext(bounded)
		ctx = bounded
	}

	once := func() (*http.Response, error) {
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = body
		}
		prepared, err := s.hooks.BeforeRequest(hooks.BeforeRequestContext{HookContext: hookCtx}, req)
		if err != nil {
			return nil, retry.Permanent(err)
		}
		res, err := s.sdkConfiguration.Client.Do(prepared)
		if err != nil {
			_, err = s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, nil, err)
		}
		return res, err
	}

	var res *http.Response
	if retries != nil {
		res, err = utils.Retry(ctx, utils.Retries{Config: retries, StatusCodes: retry.StatusCodes()}, once)
	} else {
		res, err = once()
	}
	if err != nil {
		return nil, "", "", err
	}

	if utils.MatchStatusCodes([]string{"4XX", "5XX"}, res.StatusCode) {
		afterRes, afterErr := s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, res, nil)
		if afterErr != nil {
			return nil, "", "", afterErr
		}
		if afterRes != nil {
			res = afterRes
		}
		// Keep HTTP status and partial body when a 4XX/5XX body truncates mid-read.
		rawBody, _ := utils.ConsumeRawBodyPartial(res)
		return nil, "", "", mapAPIError(res, rawBody)
	}

	res, err = s.hooks.AfterSuccess(hooks.AfterSuccessContext{HookContext: hookCtx}, res)
	if err != nil {
		return nil, "", "", err
	}

	ct := res.Header.Get("Content-Type")
	if utils.MatchContentType(ct, `text/event-stream`) {
		res.Body = s.wrapIdleTimeout(res.Body, s.resolveStreamIdleTimeout(o))
		return readResponsesStream(ctx, res, turn, emit)
	}

	rawBody, err := utils.ConsumeRawBody(res)
	if err != nil {
		return nil, "", "", err
	}
	var parsed map[string]any
	if err := json.Unmarshal(rawBody, &parsed); err != nil {
		return nil, "", "", sdkerrors.NewResponseValidationError(locales.ResponseValidationFailed, res.StatusCode, string(rawBody), res, err)
	}
	text, reasoning := extractTextAndReasoning(parsed)
	if text != "" {
		emit(CallModelEvent{Type: "text.delta", Turn: turn, Delta: text})
	}
	if reasoning != "" {
		emit(CallModelEvent{Type: "reasoning.delta", Turn: turn, Delta: reasoning})
	}
	return parsed, text, reasoning, nil
}

func readResponsesStream(
	ctx context.Context,
	res *http.Response,
	turn int,
	emit func(CallModelEvent),
) (map[string]any, string, string, error) {
	es := stream.NewEventStream(ctx, res.Body, func(frame []byte) (map[string]any, error) {
		if err := streamError(frame, res); err != nil {
			return nil, err
		}
		var wrapper struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(frame, &wrapper); err != nil {
			return nil, err
		}
		var ev map[string]any
		if err := json.Unmarshal(wrapper.Data, &ev); err != nil {
			return nil, err
		}
		return ev, nil
	}, "[DONE]")
	defer es.Close()

	var textBuf strings.Builder
	var reasoningBuf strings.Builder
	var completed map[string]any
	var outputItems []any
	itemIDToCallID := map[string]string{}
	pendingCalls := map[string]map[string]any{}
	doneCalls := map[string]bool{}
	var pendingOrder []string

	for es.Next() {
		ev := es.Value()
		if ev == nil {
			continue
		}
		evType, _ := (*ev)["type"].(string)
		switch evType {
		case "response.output_text.delta":
			if d, ok := (*ev)["delta"].(string); ok && d != "" {
				textBuf.WriteString(d)
				emit(CallModelEvent{Type: "text.delta", Turn: turn, Delta: d})
			}
		case "response.reasoning_text.delta", "response.reasoning_summary_text.delta":
			if d, ok := (*ev)["delta"].(string); ok && d != "" {
				reasoningBuf.WriteString(d)
				emit(CallModelEvent{Type: "reasoning.delta", Turn: turn, Delta: d})
			}
		case "response.output_item.added":
			if item, ok := (*ev)["item"].(map[string]any); ok && item["type"] == "function_call" {
				itemID, _ := item["id"].(string)
				callID, _ := item["call_id"].(string)
				if callID == "" {
					callID = itemID
				}
				if itemID != "" && callID != "" {
					itemIDToCallID[itemID] = callID
				}
				key := itemID
				if key == "" {
					key = callID
				}
				if key != "" {
					if _, exists := pendingCalls[key]; !exists {
						pendingOrder = append(pendingOrder, key)
					}
					name, _ := item["name"].(string)
					args, _ := item["arguments"].(string)
					pendingCalls[key] = map[string]any{
						"type":      "function_call",
						"id":        key,
						"call_id":   callID,
						"name":      name,
						"arguments": args,
					}
				}
			}
		case "response.function_call_arguments.delta":
			if d, ok := (*ev)["delta"].(string); ok {
				itemID, _ := (*ev)["item_id"].(string)
				callID, _ := (*ev)["call_id"].(string)
				if callID == "" {
					if mapped, ok := itemIDToCallID[itemID]; ok {
						callID = mapped
					} else {
						callID = itemID
					}
				}
				key := itemID
				if key == "" {
					key = callID
				}
				if key != "" {
					entry, exists := pendingCalls[key]
					if !exists {
						pendingOrder = append(pendingOrder, key)
						name, _ := (*ev)["name"].(string)
						entry = map[string]any{
							"type":      "function_call",
							"id":        key,
							"call_id":   callID,
							"name":      name,
							"arguments": "",
						}
						pendingCalls[key] = entry
					}
					prev, _ := entry["arguments"].(string)
					entry["arguments"] = prev + d
				}
				emit(CallModelEvent{Type: "tool.args_delta", Turn: turn, CallID: callID, Delta: d})
			}
		case "response.function_call_arguments.done":
			itemID, _ := (*ev)["item_id"].(string)
			callID, _ := (*ev)["call_id"].(string)
			if callID == "" {
				if mapped, ok := itemIDToCallID[itemID]; ok {
					callID = mapped
				} else {
					callID = itemID
				}
			}
			key := itemID
			if key == "" {
				key = callID
			}
			if key != "" {
				entry, exists := pendingCalls[key]
				if !exists {
					pendingOrder = append(pendingOrder, key)
					entry = map[string]any{
						"type":      "function_call",
						"id":        key,
						"call_id":   callID,
						"name":      "",
						"arguments": "",
					}
					pendingCalls[key] = entry
				}
				if name, ok := (*ev)["name"].(string); ok && name != "" {
					entry["name"] = name
				}
				if args, ok := (*ev)["arguments"].(string); ok {
					entry["arguments"] = args
				}
				doneCalls[key] = true
			}
		case "response.output_item.done":
			if item, ok := (*ev)["item"].(map[string]any); ok {
				outputItems = append(outputItems, item)
				if id, ok := item["id"].(string); ok && id != "" {
					delete(pendingCalls, id)
					delete(doneCalls, id)
				}
				if cid, ok := item["call_id"].(string); ok && cid != "" {
					delete(pendingCalls, cid)
					delete(doneCalls, cid)
				}
			}
		case "response.completed", "response.incomplete", "response.failed":
			if respObj, ok := (*ev)["response"].(map[string]any); ok {
				completed = respObj
			}
		case "error":
			errPayload, ok := (*ev)["error"].(map[string]any)
			if !ok {
				errPayload = map[string]any{
					"code":    (*ev)["code"],
					"message": (*ev)["message"],
				}
			}
			wrapped, _ := json.Marshal(map[string]any{"data": map[string]any{"error": errPayload}})
			if mapped := streamError(wrapped, res); mapped != nil {
				return nil, "", "", mapped
			}
			return nil, "", "", sdkerrors.NewAPIError(locales.APIErrorOccurred, res.StatusCode, string(wrapped), res)
		}
	}
	if err := es.Err(); err != nil {
		return nil, "", "", err
	}
	if completed == nil {
		if !es.SentinelReceived() {
			return nil, "", "", sdkerrors.NewAPIError(locales.CallModelStreamTruncated, res.StatusCode, "", res)
		}
		unfinished := false
		for key := range pendingCalls {
			if !doneCalls[key] {
				unfinished = true
				break
			}
		}
		if unfinished {
			completed = map[string]any{
				"status": "incomplete",
				"output": outputItems,
			}
		} else {
			for _, key := range pendingOrder {
				if entry, ok := pendingCalls[key]; ok {
					outputItems = append(outputItems, entry)
				}
			}
			completed = map[string]any{
				"status": "completed",
				"output": outputItems,
			}
		}
	}
	text := textBuf.String()
	reasoning := reasoningBuf.String()
	if text == "" && reasoning == "" {
		text, reasoning = extractTextAndReasoning(completed)
	}
	return completed, text, reasoning, nil
}

func extractOutputItems(resp map[string]any) []map[string]any {
	raw, ok := resp["output"].([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func extractFunctionCalls(items []map[string]any) []PendingToolCall {
	var calls []PendingToolCall
	for _, item := range items {
		if typ, _ := item["type"].(string); typ != "function_call" {
			continue
		}
		callID, _ := item["call_id"].(string)
		if callID == "" {
			callID, _ = item["id"].(string)
		}
		name, _ := item["name"].(string)
		args, _ := item["arguments"].(string)
		calls = append(calls, PendingToolCall{
			CallID:    callID,
			Name:      name,
			Arguments: args,
		})
	}
	return calls
}

func extractTextAndReasoning(resp map[string]any) (string, string) {
	var text strings.Builder
	var reasoning strings.Builder
	for _, item := range extractOutputItems(resp) {
		typ, _ := item["type"].(string)
		switch typ {
		case "message":
			parts, _ := item["content"].([]any)
			for _, p := range parts {
				pm, _ := p.(map[string]any)
				if pt, _ := pm["type"].(string); pt == "output_text" || pt == "text" {
					if s, ok := pm["text"].(string); ok {
						text.WriteString(s)
					}
				}
			}
		case "reasoning":
			parts, _ := item["summary"].([]any)
			for _, p := range parts {
				pm, _ := p.(map[string]any)
				if s, ok := pm["text"].(string); ok {
					reasoning.WriteString(s)
				}
			}
			content, _ := item["content"].([]any)
			for _, p := range content {
				pm, _ := p.(map[string]any)
				if s, ok := pm["text"].(string); ok {
					reasoning.WriteString(s)
				}
			}
		}
	}
	if text.Len() == 0 {
		if ot, ok := resp["output_text"].(string); ok {
			text.WriteString(ot)
		}
	}
	return text.String(), reasoning.String()
}

func extractTotalTokens(resp map[string]any) int64 {
	usage, ok := resp["usage"].(map[string]any)
	if !ok {
		return 0
	}
	if v, ok := usage["total_tokens"].(float64); ok {
		return int64(v)
	}
	var sum float64
	if in, ok := usage["input_tokens"].(float64); ok {
		sum += in
	}
	if out, ok := usage["output_tokens"].(float64); ok {
		sum += out
	}
	return int64(sum)
}

func parseJSONArgs(raw string) (json.RawMessage, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return json.RawMessage(`{}`), nil
	}
	if !json.Valid([]byte(trimmed)) {
		return nil, errors.New(locales.ToolMalformedJSON)
	}
	return json.RawMessage(trimmed), nil
}

func revalidateUpdatedArgs(tool AgentTool, raw json.RawMessage) (json.RawMessage, error) {
	parsed, err := parseJSONArgs(string(raw))
	if err != nil {
		return nil, err
	}
	if tool.ValidateInput != nil {
		if valErr := tool.ValidateInput(parsed); valErr != nil {
			return nil, valErr
		}
	}
	return parsed, nil
}

func rawArgsForFingerprint(raw string) json.RawMessage {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(trimmed)
}

func promptHookPayload(prompt string, input []map[string]any) any {
	if prompt != "" && len(input) > 0 {
		return map[string]any{"prompt": prompt, "input": input}
	}
	if prompt != "" {
		return prompt
	}
	return input
}

func finalizePendingForDoomLoop(approvals, manualOutputs []PendingToolCall, doomMsg string) []ExecutedToolResult {
	stopped := make([]ExecutedToolResult, 0, len(approvals)+len(manualOutputs))
	for _, pending := range approvals {
		stopped = append(stopped, ExecutedToolResult{
			CallID:   pending.CallID,
			Name:     pending.Name,
			Output:   encodeToolValue(map[string]any{"error": doomMsg, "rejected": true}),
			Rejected: true,
			Error:    doomMsg,
		})
	}
	for _, pending := range manualOutputs {
		stopped = append(stopped, ExecutedToolResult{
			CallID: pending.CallID,
			Name:   pending.Name,
			Output: encodeToolValue(map[string]any{"error": doomMsg}),
			Error:  doomMsg,
		})
	}
	return stopped
}

func checkStopConditions(conds []StopCondition, sc StopContext) bool {
	for _, cond := range conds {
		if cond != nil && cond(sc) {
			return true
		}
	}
	return false
}
