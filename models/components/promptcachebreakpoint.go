package components

import (
	"encoding/json"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"

	"fmt"
)

type PromptCacheBreakpointMode string

const (
	PromptCacheBreakpointModeExplicit PromptCacheBreakpointMode = "explicit"
)

func (e PromptCacheBreakpointMode) ToPointer() *PromptCacheBreakpointMode {
	return &e
}
func (e *PromptCacheBreakpointMode) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "explicit":
		*e = PromptCacheBreakpointMode(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "PromptCacheBreakpointMode", v)
	}
}

// PromptCacheBreakpoint - Marks an explicit prompt-cache boundary on this content block (OpenAI-style). Everything through the block carrying this marker is part of the candidate cached prefix. Supported natively by OpenAI GPT-5.6 and newer; on providers that use Anthropic-style `cache_control`, Melara converts the marker to that format automatically. `ttl` ("30m" or "12h") overrides the request-level `prompt_cache_options.ttl` for this boundary; 12h writes bill at the higher cache-write rate.
type PromptCacheBreakpoint struct {
	Mode PromptCacheBreakpointMode `json:"mode"`
}

func (p PromptCacheBreakpoint) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(p, "", false)
}

func (p *PromptCacheBreakpoint) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &p, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (p *PromptCacheBreakpoint) GetMode() PromptCacheBreakpointMode {
	if p == nil {
		return PromptCacheBreakpointMode("")
	}
	return p.Mode
}
