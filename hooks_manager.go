package melara

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/melaralabs/melara-go/internal/locales"
)

type HookEvent string

const (
	HookEventUserPromptSubmit HookEvent = "user_prompt_submit"
	HookEventPreToolUse       HookEvent = "pre_tool_use"
	HookEventPostToolUse      HookEvent = "post_tool_use"
)

type HookContextData struct {
	Event    HookEvent
	Turn     int
	ToolName string
	CallID   string
	Prompt   any
	Args     json.RawMessage
	Result   *ExecutedToolResult
}

type HookDecision struct {
	Allow       bool
	Reason      string
	UpdatedArgs json.RawMessage
}

type HookHandler func(ctx context.Context, data HookContextData) (HookDecision, error)

type hookEntry struct {
	event   HookEvent
	pattern *regexp.Regexp
	handler HookHandler
}

type HooksManager struct {
	entries []hookEntry
}

func NewHooksManager() *HooksManager {
	return &HooksManager{}
}

func (m *HooksManager) Register(event HookEvent, matcher string, handler HookHandler) error {
	if handler == nil {
		return fmt.Errorf(locales.InvalidValueFor, "handler", nil)
	}
	var pat *regexp.Regexp
	if matcher != "" && matcher != "*" {
		if len(matcher) > 128 {
			return errors.New(locales.HookMatcherInvalid)
		}
		var err error
		if strings.HasPrefix(matcher, "re:") {
			pat, err = regexp.Compile(matcher[3:])
		} else {
			pat, err = regexp.Compile("^" + regexp.QuoteMeta(matcher) + "$")
		}
		if err != nil {
			return errors.New(locales.HookMatcherInvalid)
		}
	}
	m.entries = append(m.entries, hookEntry{event: event, pattern: pat, handler: handler})
	return nil
}

func (m *HooksManager) Run(ctx context.Context, data HookContextData) HookDecision {
	if m == nil {
		return HookDecision{Allow: true, UpdatedArgs: data.Args}
	}
	updated := data.Args
	for _, entry := range m.entries {
		if entry.event != data.Event {
			continue
		}
		if entry.pattern != nil && !entry.pattern.MatchString(data.ToolName) {
			continue
		}
		if err := ctx.Err(); err != nil {
			if data.Event == HookEventUserPromptSubmit || data.Event == HookEventPreToolUse {
				return HookDecision{Allow: false, Reason: fmt.Sprintf(locales.HookBlocked, data.Event, err.Error())}
			}
			continue
		}
		callData := data
		callData.Args = updated
		decision, err := entry.handler(ctx, callData)
		if err != nil {
			// Fail closed on blocking hook errors or cancellations.
			if data.Event == HookEventUserPromptSubmit || data.Event == HookEventPreToolUse {
				return HookDecision{Allow: false, Reason: fmt.Sprintf(locales.HookBlocked, data.Event, err.Error())}
			}
			continue
		}
		if !decision.Allow {
			reason := decision.Reason
			if reason == "" {
				reason = fmt.Sprintf(locales.HookBlocked, data.Event, "denied")
			}
			return HookDecision{Allow: false, Reason: reason}
		}
		if len(decision.UpdatedArgs) > 0 {
			updated = decision.UpdatedArgs
		}
	}
	return HookDecision{Allow: true, UpdatedArgs: updated}
}
