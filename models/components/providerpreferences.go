package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// DataCollection - "allow" (default) permits endpoints that keep or train on user data;
// "deny" uses only those that collect none. A request nothing can meet fails.
type DataCollection string

const (
	DataCollectionDeny  DataCollection = "deny"
	DataCollectionAllow DataCollection = "allow"
)

func (e DataCollection) ToPointer() *DataCollection {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *DataCollection) IsExact() bool {
	if e != nil {
		switch *e {
		case "deny", "allow":
			return true
		}
	}
	return false
}

// MaxPrice - The object specifying the maximum price you want to pay for this request. USD price per million tokens, for prompt and completion.
type MaxPrice struct {
	// Maximum price in USD per audio unit
	Audio *string `json:"audio,omitzero"`
	// Maximum price in USD per million completion tokens
	Completion *string `json:"completion,omitzero"`
	// Maximum price in USD per image
	Image *string `json:"image,omitzero"`
	// Maximum price in USD per million prompt tokens
	Prompt *string `json:"prompt,omitzero"`
	// Maximum price in USD per request
	Request *string `json:"request,omitzero"`
}

func (m *MaxPrice) GetAudio() *string {
	if m == nil {
		return nil
	}
	return m.Audio
}

func (m *MaxPrice) GetCompletion() *string {
	if m == nil {
		return nil
	}
	return m.Completion
}

func (m *MaxPrice) GetImage() *string {
	if m == nil {
		return nil
	}
	return m.Image
}

func (m *MaxPrice) GetPrompt() *string {
	if m == nil {
		return nil
	}
	return m.Prompt
}

func (m *MaxPrice) GetRequest() *string {
	if m == nil {
		return nil
	}
	return m.Request
}

// ProviderPreferences - Provider routing preferences for the request.
type ProviderPreferences struct {
	// Data collection: "allow" (default) permits endpoints that keep or train on user data;
	// "deny" uses only those that collect none. A request nothing can meet fails.
	DataCollection optionalnullable.OptionalNullable[DataCollection] `json:"data_collection,omitzero"`
	// Whether to restrict routing to only models that allow text distillation. When true, only models where the author has allowed distillation will be used.
	EnforceDistillableText optionalnullable.OptionalNullable[bool] `json:"enforce_distillable_text,omitzero"`
	// The object specifying the maximum price you want to pay for this request. USD price per million tokens, for prompt and completion.
	MaxPrice *MaxPrice `json:"max_price,omitzero"`
	// Provider-specific options keyed by provider slug. The provider segment is case-insensitive; an endpoint tag after `/` must match the endpoint slug exactly. Only options for the matched provider are forwarded; the rest are ignored. Unrecognized keys are silently dropped.
	Options *ProviderOptions `json:"options,omitzero"`
	// Preferred maximum latency (in seconds). Can be a number (applies to p50) or an object with percentile-specific cutoffs. Endpoints above the threshold(s) may still be used, but are deprioritized in routing. When using fallback models, this may cause a fallback model to be used instead of the primary model if it meets the threshold.
	PreferredMaxLatency optionalnullable.OptionalNullable[PreferredMaxLatency] `json:"preferred_max_latency,omitzero"`
	// Preferred minimum throughput (in tokens per second). Can be a number (applies to p50) or an object with percentile-specific cutoffs. Endpoints below the threshold(s) may still be used, but are deprioritized in routing. When using fallback models, this may cause a fallback model to be used instead of the primary model if it meets the threshold.
	PreferredMinThroughput optionalnullable.OptionalNullable[PreferredMinThroughput] `json:"preferred_min_throughput,omitzero"`
	// A list of quantization levels to filter the provider by.
	Quantizations optionalnullable.OptionalNullable[[]Quantization] `json:"quantizations,omitzero"`
	// Whether to filter providers to only those that support the parameters you've provided. If this setting is omitted or set to false, then providers will receive only the parameters they support, and ignore the rest.
	RequireParameters optionalnullable.OptionalNullable[bool] `json:"require_parameters,omitzero"`
	// Whether to restrict routing to only ZDR (Zero Data Retention) endpoints. When true, only endpoints that do not retain prompts will be used.
	Zdr optionalnullable.OptionalNullable[bool] `json:"zdr,omitzero"`
}

func (p ProviderPreferences) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(p, "", false)
}

func (p *ProviderPreferences) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &p, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (p *ProviderPreferences) GetDataCollection() optionalnullable.OptionalNullable[DataCollection] {
	if p == nil {
		return nil
	}
	return p.DataCollection
}

func (p *ProviderPreferences) GetEnforceDistillableText() optionalnullable.OptionalNullable[bool] {
	if p == nil {
		return nil
	}
	return p.EnforceDistillableText
}

func (p *ProviderPreferences) GetMaxPrice() *MaxPrice {
	if p == nil {
		return nil
	}
	return p.MaxPrice
}

func (p *ProviderPreferences) GetOptions() *ProviderOptions {
	if p == nil {
		return nil
	}
	return p.Options
}

func (p *ProviderPreferences) GetPreferredMaxLatency() optionalnullable.OptionalNullable[PreferredMaxLatency] {
	if p == nil {
		return nil
	}
	return p.PreferredMaxLatency
}

func (p *ProviderPreferences) GetPreferredMinThroughput() optionalnullable.OptionalNullable[PreferredMinThroughput] {
	if p == nil {
		return nil
	}
	return p.PreferredMinThroughput
}

func (p *ProviderPreferences) GetQuantizations() optionalnullable.OptionalNullable[[]Quantization] {
	if p == nil {
		return nil
	}
	return p.Quantizations
}

func (p *ProviderPreferences) GetRequireParameters() optionalnullable.OptionalNullable[bool] {
	if p == nil {
		return nil
	}
	return p.RequireParameters
}

func (p *ProviderPreferences) GetZdr() optionalnullable.OptionalNullable[bool] {
	if p == nil {
		return nil
	}
	return p.Zdr
}
