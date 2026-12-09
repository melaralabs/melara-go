package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

// AutoBetaRouterPluginCostTier - Named cost/quality setting. For auto-beta-router, tiers select cost-percentile bands: low = [0, 20), medium = [20, 40), high = [40, 60), xhigh = [60, 80), and max = [80, 100]. Takes precedence over the deprecated numeric cost_quality_tradeoff when both are provided.
type AutoBetaRouterPluginCostTier string

const (
	AutoBetaRouterPluginCostTierLow    AutoBetaRouterPluginCostTier = "low"
	AutoBetaRouterPluginCostTierMedium AutoBetaRouterPluginCostTier = "medium"
	AutoBetaRouterPluginCostTierHigh   AutoBetaRouterPluginCostTier = "high"
	AutoBetaRouterPluginCostTierXhigh  AutoBetaRouterPluginCostTier = "xhigh"
	AutoBetaRouterPluginCostTierMax    AutoBetaRouterPluginCostTier = "max"
)

func (e AutoBetaRouterPluginCostTier) ToPointer() *AutoBetaRouterPluginCostTier {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *AutoBetaRouterPluginCostTier) IsExact() bool {
	if e != nil {
		switch *e {
		case "low", "medium", "high", "xhigh", "max":
			return true
		}
	}
	return false
}

type AutoBetaRouterPluginID string

const (
	AutoBetaRouterPluginIDAutoBetaRouter AutoBetaRouterPluginID = "auto-beta-router"
)

func (e AutoBetaRouterPluginID) ToPointer() *AutoBetaRouterPluginID {
	return &e
}
func (e *AutoBetaRouterPluginID) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "auto-beta-router":
		*e = AutoBetaRouterPluginID(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "AutoBetaRouterPluginID", v)
	}
}

type AutoBetaRouterPlugin struct {
	// List of model patterns to filter which models the auto-beta-router can route between. Supports wildcards (e.g., "anthropic/*" matches all Anthropic models). Up to 1024 patterns, each at most 1024 characters, with 65536 total characters across all patterns. When not specified, every model ranked for the classified task type is a candidate, falling back to a default model set when rankings are unavailable.
	AllowedModels []string `json:"allowed_models,omitzero"`
	// Deprecated: Use cost_tier instead; it wins when both are set. This 0 to 10 cost and quality
	// scale (default 9, higher is cheaper) keeps its ceiling behavior but will be removed.
	CostQualityTradeoff *int64 `json:"cost_quality_tradeoff,omitzero"`
	// Named cost/quality setting. For auto-beta-router, tiers select cost-percentile bands: low = [0, 20), medium = [20, 40), high = [40, 60), xhigh = [60, 80), and max = [80, 100]. Takes precedence over the deprecated numeric cost_quality_tradeoff when both are provided.
	CostTier *AutoBetaRouterPluginCostTier `json:"cost_tier,omitzero"`
	// Set to false to disable the auto-beta-router plugin for this request. Defaults to true.
	Enabled *bool `json:"enabled,omitzero"`
	// List of model patterns to exclude from auto-beta-router selection. Supports wildcards (e.g., "meta-llama/*" excludes all Llama models). Up to 1024 patterns, each at most 1024 characters, with 65536 total characters across all patterns. Applied after allowed_models, so an excluded pattern always wins over an allowed one.
	ExcludedModels []string               `json:"excluded_models,omitzero"`
	ID             AutoBetaRouterPluginID `json:"id"`
}

func (a AutoBetaRouterPlugin) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(a, "", false)
}

func (a *AutoBetaRouterPlugin) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &a, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (a *AutoBetaRouterPlugin) GetAllowedModels() []string {
	if a == nil {
		return nil
	}
	return a.AllowedModels
}

func (a *AutoBetaRouterPlugin) GetCostQualityTradeoff() *int64 {
	if a == nil {
		return nil
	}
	return a.CostQualityTradeoff
}

func (a *AutoBetaRouterPlugin) GetCostTier() *AutoBetaRouterPluginCostTier {
	if a == nil {
		return nil
	}
	return a.CostTier
}

func (a *AutoBetaRouterPlugin) GetEnabled() *bool {
	if a == nil {
		return nil
	}
	return a.Enabled
}

func (a *AutoBetaRouterPlugin) GetExcludedModels() []string {
	if a == nil {
		return nil
	}
	return a.ExcludedModels
}

func (a *AutoBetaRouterPlugin) GetID() AutoBetaRouterPluginID {
	if a == nil {
		return AutoBetaRouterPluginID("")
	}
	return a.ID
}
