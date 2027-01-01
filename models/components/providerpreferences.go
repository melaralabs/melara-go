package components

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

type ZdrPreferenceType string

const (
	ZdrPreferenceTypeBool     ZdrPreferenceType = "bool"
	ZdrPreferenceTypeVerified ZdrPreferenceType = "verified"
)

type ZdrPreference struct {
	Bool   *bool
	String *string

	Type ZdrPreferenceType
}

func CreateZdrBool(b bool) ZdrPreference {
	return ZdrPreference{
		Bool: &b,
		Type: ZdrPreferenceTypeBool,
	}
}

func CreateZdrVerified() ZdrPreference {
	v := string(ZdrPreferenceTypeVerified)
	return ZdrPreference{
		String: &v,
		Type:   ZdrPreferenceTypeVerified,
	}
}

func (u ZdrPreference) MarshalJSON() ([]byte, error) {
	if u.Bool != nil && u.String != nil {
		return nil, fmt.Errorf(locales.InvalidValueFor, "zdr", "both bool and string set")
	}
	if u.Bool != nil {
		if u.Type != "" && u.Type != ZdrPreferenceTypeBool {
			return nil, fmt.Errorf(locales.InvalidValueFor, "zdr", u.Type)
		}
		return json.Marshal(*u.Bool)
	}
	if u.String != nil {
		if u.Type != "" && u.Type != ZdrPreferenceTypeVerified {
			return nil, fmt.Errorf(locales.InvalidValueFor, "zdr", u.Type)
		}
		if *u.String != string(ZdrPreferenceTypeVerified) {
			return nil, fmt.Errorf(locales.InvalidValueFor, "zdr", *u.String)
		}
		return json.Marshal(*u.String)
	}
	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "ZdrPreference")
}

func (u *ZdrPreference) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = ZdrPreference{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ZdrPreference")
	}

	var b bool
	if json.Unmarshal(data, &b) == nil {
		u.Bool = &b
		u.Type = ZdrPreferenceTypeBool
		return nil
	}
	var s string
	if json.Unmarshal(data, &s) == nil && s == string(ZdrPreferenceTypeVerified) {
		u.String = &s
		u.Type = ZdrPreferenceTypeVerified
		return nil
	}
	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ZdrPreference")
}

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
	// Whether to restrict routing to ZDR (Zero Data Retention) endpoints. Use true for ZDR endpoints, or "verified" to require Verified ZDR endpoints.
	Zdr *ZdrPreference `json:"zdr,omitzero"`
	// Whether to restrict routing to Verified ZDR endpoints only.
	VerifiedZdr *bool `json:"verified_zdr,omitzero"`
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

func (p *ProviderPreferences) GetZdr() *ZdrPreference {
	if p == nil {
		return nil
	}
	return p.Zdr
}

func (p *ProviderPreferences) GetVerifiedZdr() *bool {
	if p == nil {
		return nil
	}
	return p.VerifiedZdr
}
