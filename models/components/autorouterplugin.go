package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

// AutoRouterPluginCostTier - Named cost/quality setting. Tiers select cost-percentile bands: low = [0, 20), medium = [20, 40), high = [40, 60), xhigh = [60, 80), and max = [80, 100]. Takes precedence over the deprecated numeric cost_quality_tradeoff when both are provided. On melara/auto-code, low and high pick a cheaper or stronger version of the Auto Code policy (xhigh and max count as high), and medium, or a version that is not available, runs on the default Auto Code policy.
type AutoRouterPluginCostTier string

const (
	AutoRouterPluginCostTierLow    AutoRouterPluginCostTier = "low"
	AutoRouterPluginCostTierMedium AutoRouterPluginCostTier = "medium"
	AutoRouterPluginCostTierHigh   AutoRouterPluginCostTier = "high"
	AutoRouterPluginCostTierXhigh  AutoRouterPluginCostTier = "xhigh"
	AutoRouterPluginCostTierMax    AutoRouterPluginCostTier = "max"
)

func (e AutoRouterPluginCostTier) ToPointer() *AutoRouterPluginCostTier {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *AutoRouterPluginCostTier) IsExact() bool {
	if e != nil {
		switch *e {
		case "low", "medium", "high", "xhigh", "max":
			return true
		}
	}
	return false
}

type AutoRouterPluginID string

const (
	AutoRouterPluginIDAutoRouter AutoRouterPluginID = "auto-router"
)

func (e AutoRouterPluginID) ToPointer() *AutoRouterPluginID {
	return &e
}
func (e *AutoRouterPluginID) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "auto-router":
		*e = AutoRouterPluginID(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "AutoRouterPluginID", v)
	}
}

type AutoRouterPlugin struct {
	// List of model patterns to filter which models the auto-router can route between. Supports wildcards (e.g., "anthropic/*" matches all Anthropic models). Up to 1024 patterns, each at most 1024 characters, with 65536 total characters across all patterns. When not specified, every model ranked for the classified task type is a candidate, falling back to a default model set when rankings are unavailable.
	AllowedModels []string `json:"allowed_models,omitzero"`
	// Deprecated: Use cost_tier instead; it wins when both are set. This 0 to 10 cost and quality
	// scale (default 9, higher is cheaper) keeps its ceiling behavior but will be removed.
	CostQualityTradeoff *int64 `json:"cost_quality_tradeoff,omitzero"`
	// Named cost/quality setting. Tiers select cost-percentile bands: low = [0, 20), medium = [20, 40), high = [40, 60), xhigh = [60, 80), and max = [80, 100]. Takes precedence over the deprecated numeric cost_quality_tradeoff when both are provided. On melara/auto-code, low and high pick a cheaper or stronger version of the Auto Code policy (xhigh and max count as high), and medium, or a version that is not available, runs on the default Auto Code policy.
	CostTier *AutoRouterPluginCostTier `json:"cost_tier,omitzero"`
	// Set to false to disable the auto-router plugin for this request. Defaults to true.
	Enabled *bool `json:"enabled,omitzero"`
	// List of model patterns to exclude from auto-router selection. Supports wildcards (e.g., "meta-llama/*" excludes all Llama models). Up to 1024 patterns, each at most 1024 characters, with 65536 total characters across all patterns. Applied after allowed_models, so an excluded pattern always wins over an allowed one.
	ExcludedModels []string           `json:"excluded_models,omitzero"`
	ID             AutoRouterPluginID `json:"id"`
	// When true, reuses the model from the most recent assistant message's `model` attribute for subsequent turns. Defaults to false.
	PinModel *bool `json:"pin_model,omitzero"`
}

func (a AutoRouterPlugin) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(a, "", false)
}

func (a *AutoRouterPlugin) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &a, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (a *AutoRouterPlugin) GetAllowedModels() []string {
	if a == nil {
		return nil
	}
	return a.AllowedModels
}

func (a *AutoRouterPlugin) GetCostQualityTradeoff() *int64 {
	if a == nil {
		return nil
	}
	return a.CostQualityTradeoff
}

func (a *AutoRouterPlugin) GetCostTier() *AutoRouterPluginCostTier {
	if a == nil {
		return nil
	}
	return a.CostTier
}

func (a *AutoRouterPlugin) GetEnabled() *bool {
	if a == nil {
		return nil
	}
	return a.Enabled
}

func (a *AutoRouterPlugin) GetExcludedModels() []string {
	if a == nil {
		return nil
	}
	return a.ExcludedModels
}

func (a *AutoRouterPlugin) GetID() AutoRouterPluginID {
	if a == nil {
		return AutoRouterPluginID("")
	}
	return a.ID
}

func (a *AutoRouterPlugin) GetPinModel() *bool {
	if a == nil {
		return nil
	}
	return a.PinModel
}
