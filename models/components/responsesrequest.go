package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
	"github.com/melaralabs/melara-go/types"
)

type ResponsesRequestPluginType string

const (
	ResponsesRequestPluginTypeAlignment          ResponsesRequestPluginType = "alignment"
	ResponsesRequestPluginTypeArmor              ResponsesRequestPluginType = "armor"
	ResponsesRequestPluginTypeAutoBetaRouter     ResponsesRequestPluginType = "auto-beta-router"
	ResponsesRequestPluginTypeAutoRouter         ResponsesRequestPluginType = "auto-router"
	ResponsesRequestPluginTypeContextCompression ResponsesRequestPluginType = "context-compression"
	ResponsesRequestPluginTypeFileParser         ResponsesRequestPluginType = "file-parser"
	ResponsesRequestPluginTypeFusion             ResponsesRequestPluginType = "fusion"
	ResponsesRequestPluginTypeJevRouter          ResponsesRequestPluginType = "jev-router"
	ResponsesRequestPluginTypeModeration         ResponsesRequestPluginType = "moderation"
	ResponsesRequestPluginTypeParetoRouter       ResponsesRequestPluginType = "pareto-router"
	ResponsesRequestPluginTypeResponseHealing    ResponsesRequestPluginType = "response-healing"
	ResponsesRequestPluginTypeSwitchyardRouter   ResponsesRequestPluginType = "switchyard-router"
	ResponsesRequestPluginTypeWeb                ResponsesRequestPluginType = "web"
	ResponsesRequestPluginTypeWebFetch           ResponsesRequestPluginType = "web-fetch"
)

type ResponsesRequestPlugin struct {
	AutoRouterPlugin         *AutoRouterPlugin         `queryParam:"inline" union:"member"`
	AutoBetaRouterPlugin     *AutoBetaRouterPlugin     `queryParam:"inline" union:"member"`
	ModerationPlugin         *ModerationPlugin         `queryParam:"inline" union:"member"`
	WebSearchPlugin          *WebSearchPlugin          `queryParam:"inline" union:"member"`
	WebFetchPlugin           *WebFetchPlugin           `queryParam:"inline" union:"member"`
	FileParserPlugin         *FileParserPlugin         `queryParam:"inline" union:"member"`
	ResponseHealingPlugin    *ResponseHealingPlugin    `queryParam:"inline" union:"member"`
	ContextCompressionPlugin *ContextCompressionPlugin `queryParam:"inline" union:"member"`
	ParetoRouterPlugin       *ParetoRouterPlugin       `queryParam:"inline" union:"member"`
	FusionPlugin             *FusionPlugin             `queryParam:"inline" union:"member"`
	SwitchyardRouterPlugin   *SwitchyardRouterPlugin   `queryParam:"inline" union:"member"`
	JevRouterPlugin          *JevRouterPlugin          `queryParam:"inline" union:"member"`
	AlignmentPlugin          *AlignmentPlugin          `queryParam:"inline" union:"member"`

	Type ResponsesRequestPluginType
}

func CreateResponsesRequestPluginAlignment(alignment AlignmentPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeAlignment

	typStr := AlignmentPluginID(typ)
	alignment.ID = typStr

	return ResponsesRequestPlugin{
		AlignmentPlugin: &alignment,
		Type:            typ,
	}
}

func CreateResponsesRequestPluginAutoBetaRouter(autoBetaRouter AutoBetaRouterPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeAutoBetaRouter

	typStr := AutoBetaRouterPluginID(typ)
	autoBetaRouter.ID = typStr

	return ResponsesRequestPlugin{
		AutoBetaRouterPlugin: &autoBetaRouter,
		Type:                 typ,
	}
}

func CreateResponsesRequestPluginAutoRouter(autoRouter AutoRouterPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeAutoRouter

	typStr := AutoRouterPluginID(typ)
	autoRouter.ID = typStr

	return ResponsesRequestPlugin{
		AutoRouterPlugin: &autoRouter,
		Type:             typ,
	}
}

func CreateResponsesRequestPluginContextCompression(contextCompression ContextCompressionPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeContextCompression

	typStr := ContextCompressionPluginID(typ)
	contextCompression.ID = typStr

	return ResponsesRequestPlugin{
		ContextCompressionPlugin: &contextCompression,
		Type:                     typ,
	}
}

func CreateResponsesRequestPluginFileParser(fileParser FileParserPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeFileParser

	typStr := FileParserPluginID(typ)
	fileParser.ID = typStr

	return ResponsesRequestPlugin{
		FileParserPlugin: &fileParser,
		Type:             typ,
	}
}

func CreateResponsesRequestPluginFusion(fusion FusionPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeFusion

	typStr := FusionPluginID(typ)
	fusion.ID = typStr

	return ResponsesRequestPlugin{
		FusionPlugin: &fusion,
		Type:         typ,
	}
}

func CreateResponsesRequestPluginJevRouter(jevRouter JevRouterPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeJevRouter

	typStr := JevRouterPluginID(typ)
	jevRouter.ID = typStr

	return ResponsesRequestPlugin{
		JevRouterPlugin: &jevRouter,
		Type:            typ,
	}
}

func CreateResponsesRequestPluginModeration(moderation ModerationPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeModeration

	typStr := ModerationPluginID(typ)
	moderation.ID = typStr

	return ResponsesRequestPlugin{
		ModerationPlugin: &moderation,
		Type:             typ,
	}
}

func CreateResponsesRequestPluginParetoRouter(paretoRouter ParetoRouterPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeParetoRouter

	typStr := ParetoRouterPluginID(typ)
	paretoRouter.ID = typStr

	return ResponsesRequestPlugin{
		ParetoRouterPlugin: &paretoRouter,
		Type:               typ,
	}
}

func CreateResponsesRequestPluginResponseHealing(responseHealing ResponseHealingPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeResponseHealing

	typStr := ResponseHealingPluginID(typ)
	responseHealing.ID = typStr

	return ResponsesRequestPlugin{
		ResponseHealingPlugin: &responseHealing,
		Type:                  typ,
	}
}

func CreateResponsesRequestPluginSwitchyardRouter(switchyardRouter SwitchyardRouterPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeSwitchyardRouter

	typStr := SwitchyardRouterPluginID(typ)
	switchyardRouter.ID = typStr

	return ResponsesRequestPlugin{
		SwitchyardRouterPlugin: &switchyardRouter,
		Type:                   typ,
	}
}

func CreateResponsesRequestPluginWeb(web WebSearchPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeWeb

	typStr := WebSearchPluginID(typ)
	web.ID = typStr

	return ResponsesRequestPlugin{
		WebSearchPlugin: &web,
		Type:            typ,
	}
}

func CreateResponsesRequestPluginWebFetch(webFetch WebFetchPlugin) ResponsesRequestPlugin {
	typ := ResponsesRequestPluginTypeWebFetch

	typStr := WebFetchPluginID(typ)
	webFetch.ID = typStr

	return ResponsesRequestPlugin{
		WebFetchPlugin: &webFetch,
		Type:           typ,
	}
}

func (u *ResponsesRequestPlugin) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = ResponsesRequestPlugin{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	type discriminator struct {
		ID string `json:"id"`
	}

	dis := new(discriminator)
	if err := json.Unmarshal(data, &dis); err != nil {
		return fmt.Errorf(locales.CouldNotUnmarshalDiscriminator, err)
	}

	switch dis.ID {
	case "alignment":
		alignmentPlugin := new(AlignmentPlugin)
		if err := utils.UnmarshalJSON(data, &alignmentPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == alignment", "AlignmentPlugin", "ResponsesRequestPlugin", err)
		}

		u.AlignmentPlugin = alignmentPlugin
		u.Type = ResponsesRequestPluginTypeAlignment
		return nil
	case "auto-beta-router":
		autoBetaRouterPlugin := new(AutoBetaRouterPlugin)
		if err := utils.UnmarshalJSON(data, &autoBetaRouterPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == auto-beta-router", "AutoBetaRouterPlugin", "ResponsesRequestPlugin", err)
		}

		u.AutoBetaRouterPlugin = autoBetaRouterPlugin
		u.Type = ResponsesRequestPluginTypeAutoBetaRouter
		return nil
	case "auto-router":
		autoRouterPlugin := new(AutoRouterPlugin)
		if err := utils.UnmarshalJSON(data, &autoRouterPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == auto-router", "AutoRouterPlugin", "ResponsesRequestPlugin", err)
		}

		u.AutoRouterPlugin = autoRouterPlugin
		u.Type = ResponsesRequestPluginTypeAutoRouter
		return nil
	case "context-compression":
		contextCompressionPlugin := new(ContextCompressionPlugin)
		if err := utils.UnmarshalJSON(data, &contextCompressionPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == context-compression", "ContextCompressionPlugin", "ResponsesRequestPlugin", err)
		}

		u.ContextCompressionPlugin = contextCompressionPlugin
		u.Type = ResponsesRequestPluginTypeContextCompression
		return nil
	case "file-parser":
		fileParserPlugin := new(FileParserPlugin)
		if err := utils.UnmarshalJSON(data, &fileParserPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == file-parser", "FileParserPlugin", "ResponsesRequestPlugin", err)
		}

		u.FileParserPlugin = fileParserPlugin
		u.Type = ResponsesRequestPluginTypeFileParser
		return nil
	case "fusion":
		fusionPlugin := new(FusionPlugin)
		if err := utils.UnmarshalJSON(data, &fusionPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == fusion", "FusionPlugin", "ResponsesRequestPlugin", err)
		}

		u.FusionPlugin = fusionPlugin
		u.Type = ResponsesRequestPluginTypeFusion
		return nil
	case "jev-router":
		jevRouterPlugin := new(JevRouterPlugin)
		if err := utils.UnmarshalJSON(data, &jevRouterPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == jev-router", "JevRouterPlugin", "ResponsesRequestPlugin", err)
		}

		u.JevRouterPlugin = jevRouterPlugin
		u.Type = ResponsesRequestPluginTypeJevRouter
		return nil
	case "moderation":
		moderationPlugin := new(ModerationPlugin)
		if err := utils.UnmarshalJSON(data, &moderationPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == moderation", "ModerationPlugin", "ResponsesRequestPlugin", err)
		}

		u.ModerationPlugin = moderationPlugin
		u.Type = ResponsesRequestPluginTypeModeration
		return nil
	case "pareto-router":
		paretoRouterPlugin := new(ParetoRouterPlugin)
		if err := utils.UnmarshalJSON(data, &paretoRouterPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == pareto-router", "ParetoRouterPlugin", "ResponsesRequestPlugin", err)
		}

		u.ParetoRouterPlugin = paretoRouterPlugin
		u.Type = ResponsesRequestPluginTypeParetoRouter
		return nil
	case "response-healing":
		responseHealingPlugin := new(ResponseHealingPlugin)
		if err := utils.UnmarshalJSON(data, &responseHealingPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == response-healing", "ResponseHealingPlugin", "ResponsesRequestPlugin", err)
		}

		u.ResponseHealingPlugin = responseHealingPlugin
		u.Type = ResponsesRequestPluginTypeResponseHealing
		return nil
	case "switchyard-router":
		switchyardRouterPlugin := new(SwitchyardRouterPlugin)
		if err := utils.UnmarshalJSON(data, &switchyardRouterPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == switchyard-router", "SwitchyardRouterPlugin", "ResponsesRequestPlugin", err)
		}

		u.SwitchyardRouterPlugin = switchyardRouterPlugin
		u.Type = ResponsesRequestPluginTypeSwitchyardRouter
		return nil
	case "web":
		webSearchPlugin := new(WebSearchPlugin)
		if err := utils.UnmarshalJSON(data, &webSearchPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == web", "WebSearchPlugin", "ResponsesRequestPlugin", err)
		}

		u.WebSearchPlugin = webSearchPlugin
		u.Type = ResponsesRequestPluginTypeWeb
		return nil
	case "web-fetch":
		webFetchPlugin := new(WebFetchPlugin)
		if err := utils.UnmarshalJSON(data, &webFetchPlugin, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "ID == web-fetch", "WebFetchPlugin", "ResponsesRequestPlugin", err)
		}

		u.WebFetchPlugin = webFetchPlugin
		u.Type = ResponsesRequestPluginTypeWebFetch
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ResponsesRequestPlugin")
}

func (u ResponsesRequestPlugin) MarshalJSON() ([]byte, error) {
	if u.AutoRouterPlugin != nil {
		return utils.MarshalJSON(u.AutoRouterPlugin, "", true)
	}

	if u.AutoBetaRouterPlugin != nil {
		return utils.MarshalJSON(u.AutoBetaRouterPlugin, "", true)
	}

	if u.ModerationPlugin != nil {
		return utils.MarshalJSON(u.ModerationPlugin, "", true)
	}

	if u.WebSearchPlugin != nil {
		return utils.MarshalJSON(u.WebSearchPlugin, "", true)
	}

	if u.WebFetchPlugin != nil {
		return utils.MarshalJSON(u.WebFetchPlugin, "", true)
	}

	if u.FileParserPlugin != nil {
		return utils.MarshalJSON(u.FileParserPlugin, "", true)
	}

	if u.ResponseHealingPlugin != nil {
		return utils.MarshalJSON(u.ResponseHealingPlugin, "", true)
	}

	if u.ContextCompressionPlugin != nil {
		return utils.MarshalJSON(u.ContextCompressionPlugin, "", true)
	}

	if u.ParetoRouterPlugin != nil {
		return utils.MarshalJSON(u.ParetoRouterPlugin, "", true)
	}

	if u.FusionPlugin != nil {
		return utils.MarshalJSON(u.FusionPlugin, "", true)
	}

	if u.SwitchyardRouterPlugin != nil {
		return utils.MarshalJSON(u.SwitchyardRouterPlugin, "", true)
	}

	if u.JevRouterPlugin != nil {
		return utils.MarshalJSON(u.JevRouterPlugin, "", true)
	}

	if u.AlignmentPlugin != nil {
		return utils.MarshalJSON(u.AlignmentPlugin, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "ResponsesRequestPlugin")
}

type ReasoningConfig struct {
	// Controls which reasoning is available to the model. `auto` uses the model default (same as omitting); `all_turns` includes reasoning from earlier turns passed in input; `current_turn` limits to the current turn only. Only supported by OpenAI GPT-5.6 and newer.
	Context optionalnullable.OptionalNullable[ReasoningContext] `json:"context,omitzero"`
	Effort  optionalnullable.OptionalNullable[ReasoningEffort]  `json:"effort,omitzero"`
	// Selects the reasoning mode. `standard` is the default; `pro` engages deeper reasoning on models that support it, billed at standard token rates. Only supported by OpenAI GPT-5.6 and newer.
	Mode      optionalnullable.OptionalNullable[ReasoningMode]             `json:"mode,omitzero"`
	Summary   optionalnullable.OptionalNullable[ReasoningSummaryVerbosity] `json:"summary,omitzero"`
	Enabled   optionalnullable.OptionalNullable[bool]                      `json:"enabled,omitzero"`
	MaxTokens optionalnullable.OptionalNullable[int64]                     `json:"max_tokens,omitzero"`
}

func (r *ReasoningConfig) GetContext() optionalnullable.OptionalNullable[ReasoningContext] {
	if r == nil {
		return nil
	}
	return r.Context
}

func (r *ReasoningConfig) GetEffort() optionalnullable.OptionalNullable[ReasoningEffort] {
	if r == nil {
		return nil
	}
	return r.Effort
}

func (r *ReasoningConfig) GetMode() optionalnullable.OptionalNullable[ReasoningMode] {
	if r == nil {
		return nil
	}
	return r.Mode
}

func (r *ReasoningConfig) GetSummary() optionalnullable.OptionalNullable[ReasoningSummaryVerbosity] {
	if r == nil {
		return nil
	}
	return r.Summary
}

func (r *ReasoningConfig) GetEnabled() optionalnullable.OptionalNullable[bool] {
	if r == nil {
		return nil
	}
	return r.Enabled
}

func (r *ReasoningConfig) GetMaxTokens() optionalnullable.OptionalNullable[int64] {
	if r == nil {
		return nil
	}
	return r.MaxTokens
}

// ResponsesRequestServiceTier - The service tier to use for processing this request. `fast` is accepted as an alias for `priority`. `ultrafast` prefers ultrafast endpoints and falls back to `priority`, then default endpoints.
type ResponsesRequestServiceTier string

const (
	ResponsesRequestServiceTierAuto      ResponsesRequestServiceTier = "auto"
	ResponsesRequestServiceTierDefault   ResponsesRequestServiceTier = "default"
	ResponsesRequestServiceTierFast      ResponsesRequestServiceTier = "fast"
	ResponsesRequestServiceTierFlex      ResponsesRequestServiceTier = "flex"
	ResponsesRequestServiceTierPriority  ResponsesRequestServiceTier = "priority"
	ResponsesRequestServiceTierScale     ResponsesRequestServiceTier = "scale"
	ResponsesRequestServiceTierUltrafast ResponsesRequestServiceTier = "ultrafast"
)

func (e ResponsesRequestServiceTier) ToPointer() *ResponsesRequestServiceTier {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *ResponsesRequestServiceTier) IsExact() bool {
	if e != nil {
		switch *e {
		case "auto", "default", "fast", "flex", "priority", "scale", "ultrafast":
			return true
		}
	}
	return false
}

type ResponsesRequestType string

const (
	ResponsesRequestTypeFunction ResponsesRequestType = "function"
)

func (e ResponsesRequestType) ToPointer() *ResponsesRequestType {
	return &e
}
func (e *ResponsesRequestType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "function":
		*e = ResponsesRequestType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "ResponsesRequestType", v)
	}
}

type ResponsesRequestAllowedCaller string

const (
	ResponsesRequestAllowedCallerDirect       ResponsesRequestAllowedCaller = "direct"
	ResponsesRequestAllowedCallerProgrammatic ResponsesRequestAllowedCaller = "programmatic"
)

func (e ResponsesRequestAllowedCaller) ToPointer() *ResponsesRequestAllowedCaller {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *ResponsesRequestAllowedCaller) IsExact() bool {
	if e != nil {
		switch *e {
		case "direct", "programmatic":
			return true
		}
	}
	return false
}

// ResponsesRequestToolFunction - Function tool definition
type ResponsesRequestToolFunction struct {
	Description    optionalnullable.OptionalNullable[string]                          `json:"description,omitzero"`
	Name           string                                                             `json:"name"`
	Parameters     map[string]any                                                     `json:"parameters"`
	Strict         optionalnullable.OptionalNullable[bool]                            `json:"strict,omitzero"`
	Type           ResponsesRequestType                                               `json:"type"`
	AllowedCallers optionalnullable.OptionalNullable[[]ResponsesRequestAllowedCaller] `json:"allowed_callers,omitzero"`
	// Lets the model keep working after calling this tool instead of waiting for its output. The tool is still executed by the client; return the result in a later request as a `function_call_output` with the original `call_id`. Only honored by providers whose Responses API supports async tools; ignored elsewhere.
	Async *bool `json:"async,omitzero"`
	// Withhold this tool from the model until `melara:tool_search` finds it. Where the request declares no search tool, Melara may add `melara:tool_search` to serve the flag, and otherwise sends the tool in full. A request that declares the search tool itself must keep at least one tool non-deferred.
	DeferLoading *bool                                             `json:"defer_loading,omitzero"`
	OutputSchema optionalnullable.OptionalNullable[map[string]any] `json:"output_schema,omitzero"`
}

func (r ResponsesRequestToolFunction) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(r, "", false)
}

func (r *ResponsesRequestToolFunction) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &r, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (r *ResponsesRequestToolFunction) GetDescription() optionalnullable.OptionalNullable[string] {
	if r == nil {
		return nil
	}
	return r.Description
}

func (r *ResponsesRequestToolFunction) GetName() string {
	if r == nil {
		return ""
	}
	return r.Name
}

func (r *ResponsesRequestToolFunction) GetParameters() map[string]any {
	if r == nil {
		return nil
	}
	return r.Parameters
}

func (r *ResponsesRequestToolFunction) GetStrict() optionalnullable.OptionalNullable[bool] {
	if r == nil {
		return nil
	}
	return r.Strict
}

func (r *ResponsesRequestToolFunction) GetType() ResponsesRequestType {
	if r == nil {
		return ResponsesRequestType("")
	}
	return r.Type
}

func (r *ResponsesRequestToolFunction) GetAllowedCallers() optionalnullable.OptionalNullable[[]ResponsesRequestAllowedCaller] {
	if r == nil {
		return nil
	}
	return r.AllowedCallers
}

func (r *ResponsesRequestToolFunction) GetAsync() *bool {
	if r == nil {
		return nil
	}
	return r.Async
}

func (r *ResponsesRequestToolFunction) GetDeferLoading() *bool {
	if r == nil {
		return nil
	}
	return r.DeferLoading
}

func (r *ResponsesRequestToolFunction) GetOutputSchema() optionalnullable.OptionalNullable[map[string]any] {
	if r == nil {
		return nil
	}
	return r.OutputSchema
}

type ResponsesRequestToolUnionType string

const (
	ResponsesRequestToolUnionTypeFunction                       ResponsesRequestToolUnionType = "function"
	ResponsesRequestToolUnionTypeWebSearchPreview               ResponsesRequestToolUnionType = "web_search_preview"
	ResponsesRequestToolUnionTypeWebSearchPreview20250311       ResponsesRequestToolUnionType = "web_search_preview_2025_03_11"
	ResponsesRequestToolUnionTypeWebSearch                      ResponsesRequestToolUnionType = "web_search"
	ResponsesRequestToolUnionTypeWebSearch20250826              ResponsesRequestToolUnionType = "web_search_2025_08_26"
	ResponsesRequestToolUnionTypeFileSearch                     ResponsesRequestToolUnionType = "file_search"
	ResponsesRequestToolUnionTypeComputerUsePreview             ResponsesRequestToolUnionType = "computer_use_preview"
	ResponsesRequestToolUnionTypeCodeInterpreter                ResponsesRequestToolUnionType = "code_interpreter"
	ResponsesRequestToolUnionTypeMcp                            ResponsesRequestToolUnionType = "mcp"
	ResponsesRequestToolUnionTypeImageGeneration                ResponsesRequestToolUnionType = "image_generation"
	ResponsesRequestToolUnionTypeLocalShell                     ResponsesRequestToolUnionType = "local_shell"
	ResponsesRequestToolUnionTypeShell                          ResponsesRequestToolUnionType = "shell"
	ResponsesRequestToolUnionTypeApplyPatch                     ResponsesRequestToolUnionType = "apply_patch"
	ResponsesRequestToolUnionTypeCustom                         ResponsesRequestToolUnionType = "custom"
	ResponsesRequestToolUnionTypeNamespace                      ResponsesRequestToolUnionType = "namespace"
	ResponsesRequestToolUnionTypeMelaraAdvisor                  ResponsesRequestToolUnionType = "melara:advisor"
	ResponsesRequestToolUnionTypeMelaraSubagent                 ResponsesRequestToolUnionType = "melara:subagent"
	ResponsesRequestToolUnionTypeMelaraDatetime                 ResponsesRequestToolUnionType = "melara:datetime"
	ResponsesRequestToolUnionTypeMelaraFiles                    ResponsesRequestToolUnionType = "melara:files"
	ResponsesRequestToolUnionTypeMelaraFusion                   ResponsesRequestToolUnionType = "melara:fusion"
	ResponsesRequestToolUnionTypeMelaraImageGeneration          ResponsesRequestToolUnionType = "melara:image_generation"
	ResponsesRequestToolUnionTypeMelaraExperimentalSearchModels ResponsesRequestToolUnionType = "melara:experimental__search_models"
	ResponsesRequestToolUnionTypeMelaraWebFetch                 ResponsesRequestToolUnionType = "melara:web_fetch"
	ResponsesRequestToolUnionTypeMelaraWebSearch                ResponsesRequestToolUnionType = "melara:web_search"
	ResponsesRequestToolUnionTypeMelaraApplyPatch               ResponsesRequestToolUnionType = "melara:apply_patch"
	ResponsesRequestToolUnionTypeMelaraBash                     ResponsesRequestToolUnionType = "melara:bash"
	ResponsesRequestToolUnionTypeMelaraShell                    ResponsesRequestToolUnionType = "melara:shell"
	ResponsesRequestToolUnionTypeMelaraToolSearch               ResponsesRequestToolUnionType = "melara:tool_search"
	ResponsesRequestToolUnionTypeMelaraMcp                      ResponsesRequestToolUnionType = "melara:mcp"
)

type ResponsesRequestToolUnion struct {
	LocalShellTool                     *LocalShellTool                     `queryParam:"inline" union:"member"`
	ResponsesRequestToolFunction       *ResponsesRequestToolFunction       `queryParam:"inline" union:"member"`
	PreviewWebSearchServerTool         *PreviewWebSearchServerTool         `queryParam:"inline" union:"member"`
	Preview20250311WebSearchServerTool *Preview20250311WebSearchServerTool `queryParam:"inline" union:"member"`
	LegacyWebSearchServerTool          *LegacyWebSearchServerTool          `queryParam:"inline" union:"member"`
	WebSearchServerTool                *WebSearchServerTool                `queryParam:"inline" union:"member"`
	FileSearchServerTool               *FileSearchServerTool               `queryParam:"inline" union:"member"`
	ComputerUseServerTool              *ComputerUseServerTool              `queryParam:"inline" union:"member"`
	CodeInterpreterServerTool          *CodeInterpreterServerTool          `queryParam:"inline" union:"member"`
	McpServerTool                      *McpServerTool                      `queryParam:"inline" union:"member"`
	ImageGenerationServerTool          *ImageGenerationServerTool          `queryParam:"inline" union:"member"`
	ShellServerTool                    *ShellServerTool                    `queryParam:"inline" union:"member"`
	ApplyPatchServerTool               *ApplyPatchServerTool               `queryParam:"inline" union:"member"`
	CustomTool                         *CustomTool                         `queryParam:"inline" union:"member"`
	NamespaceTool                      *NamespaceTool                      `queryParam:"inline" union:"member"`

	Type ResponsesRequestToolUnionType
}

func CreateResponsesRequestToolUnionFunction(function ResponsesRequestToolFunction) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeFunction

	typStr := ResponsesRequestType(typ)
	function.Type = typStr

	return ResponsesRequestToolUnion{
		ResponsesRequestToolFunction: &function,
		Type:                         typ,
	}
}

func CreateResponsesRequestToolUnionWebSearchPreview(webSearchPreview PreviewWebSearchServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeWebSearchPreview

	typStr := PreviewWebSearchServerToolType(typ)
	webSearchPreview.Type = typStr

	return ResponsesRequestToolUnion{
		PreviewWebSearchServerTool: &webSearchPreview,
		Type:                       typ,
	}
}

func CreateResponsesRequestToolUnionWebSearchPreview20250311(webSearchPreview20250311 Preview20250311WebSearchServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeWebSearchPreview20250311

	typStr := Preview20250311WebSearchServerToolType(typ)
	webSearchPreview20250311.Type = typStr

	return ResponsesRequestToolUnion{
		Preview20250311WebSearchServerTool: &webSearchPreview20250311,
		Type:                               typ,
	}
}

func CreateResponsesRequestToolUnionWebSearch(webSearch LegacyWebSearchServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeWebSearch

	typStr := LegacyWebSearchServerToolType(typ)
	webSearch.Type = typStr

	return ResponsesRequestToolUnion{
		LegacyWebSearchServerTool: &webSearch,
		Type:                      typ,
	}
}

func CreateResponsesRequestToolUnionWebSearch20250826(webSearch20250826 WebSearchServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeWebSearch20250826

	typStr := WebSearchServerToolType(typ)
	webSearch20250826.Type = typStr

	return ResponsesRequestToolUnion{
		WebSearchServerTool: &webSearch20250826,
		Type:                typ,
	}
}

func CreateResponsesRequestToolUnionFileSearch(fileSearch FileSearchServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeFileSearch

	typStr := TypeFileSearch(typ)
	fileSearch.Type = typStr

	return ResponsesRequestToolUnion{
		FileSearchServerTool: &fileSearch,
		Type:                 typ,
	}
}

func CreateResponsesRequestToolUnionComputerUsePreview(computerUsePreview ComputerUseServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeComputerUsePreview

	typStr := ComputerUseServerToolType(typ)
	computerUsePreview.Type = typStr

	return ResponsesRequestToolUnion{
		ComputerUseServerTool: &computerUsePreview,
		Type:                  typ,
	}
}

func CreateResponsesRequestToolUnionCodeInterpreter(codeInterpreter CodeInterpreterServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeCodeInterpreter

	typStr := TypeCodeInterpreter(typ)
	codeInterpreter.Type = typStr

	return ResponsesRequestToolUnion{
		CodeInterpreterServerTool: &codeInterpreter,
		Type:                      typ,
	}
}

func CreateResponsesRequestToolUnionMcp(mcp McpServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeMcp

	typStr := McpServerToolType(typ)
	mcp.Type = typStr

	return ResponsesRequestToolUnion{
		McpServerTool: &mcp,
		Type:          typ,
	}
}

func CreateResponsesRequestToolUnionImageGeneration(imageGeneration ImageGenerationServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeImageGeneration

	typStr := ImageGenerationServerToolType(typ)
	imageGeneration.Type = typStr

	return ResponsesRequestToolUnion{
		ImageGenerationServerTool: &imageGeneration,
		Type:                      typ,
	}
}

func CreateResponsesRequestToolUnionShell(shell ShellServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeShell

	typStr := ShellServerToolType(typ)
	shell.Type = typStr

	return ResponsesRequestToolUnion{
		ShellServerTool: &shell,
		Type:            typ,
	}
}

func CreateResponsesRequestToolUnionApplyPatch(applyPatch ApplyPatchServerTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeApplyPatch

	typStr := ApplyPatchServerToolType(typ)
	applyPatch.Type = typStr

	return ResponsesRequestToolUnion{
		ApplyPatchServerTool: &applyPatch,
		Type:                 typ,
	}
}

func CreateResponsesRequestToolUnionCustom(custom CustomTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeCustom

	typStr := CustomToolTypeCustom(typ)
	custom.Type = typStr

	return ResponsesRequestToolUnion{
		CustomTool: &custom,
		Type:       typ,
	}
}

func CreateResponsesRequestToolUnionNamespace(namespace NamespaceTool) ResponsesRequestToolUnion {
	typ := ResponsesRequestToolUnionTypeNamespace

	typStr := NamespaceToolType(typ)
	namespace.Type = typStr

	return ResponsesRequestToolUnion{
		NamespaceTool: &namespace,
		Type:          typ,
	}
}

func (u *ResponsesRequestToolUnion) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = ResponsesRequestToolUnion{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	type discriminator struct {
		Type string `json:"type"`
	}

	dis := new(discriminator)
	if err := json.Unmarshal(data, &dis); err != nil {
		return fmt.Errorf(locales.CouldNotUnmarshalDiscriminator, err)
	}

	switch dis.Type {
	case "local_shell":
		localShellTool := new(LocalShellTool)
		if err := utils.UnmarshalJSON(data, &localShellTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == local_shell", "LocalShellTool", "ResponsesRequestToolUnion", err)
		}

		u.LocalShellTool = localShellTool
		u.Type = ResponsesRequestToolUnionTypeLocalShell
		return nil
	case "function":
		responsesRequestToolFunction := new(ResponsesRequestToolFunction)
		if err := utils.UnmarshalJSON(data, &responsesRequestToolFunction, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == function", "ResponsesRequestToolFunction", "ResponsesRequestToolUnion", err)
		}

		u.ResponsesRequestToolFunction = responsesRequestToolFunction
		u.Type = ResponsesRequestToolUnionTypeFunction
		return nil
	case "web_search_preview":
		previewWebSearchServerTool := new(PreviewWebSearchServerTool)
		if err := utils.UnmarshalJSON(data, &previewWebSearchServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == web_search_preview", "PreviewWebSearchServerTool", "ResponsesRequestToolUnion", err)
		}

		u.PreviewWebSearchServerTool = previewWebSearchServerTool
		u.Type = ResponsesRequestToolUnionTypeWebSearchPreview
		return nil
	case "web_search_preview_2025_03_11":
		preview20250311WebSearchServerTool := new(Preview20250311WebSearchServerTool)
		if err := utils.UnmarshalJSON(data, &preview20250311WebSearchServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == web_search_preview_2025_03_11", "Preview20250311WebSearchServerTool", "ResponsesRequestToolUnion", err)
		}

		u.Preview20250311WebSearchServerTool = preview20250311WebSearchServerTool
		u.Type = ResponsesRequestToolUnionTypeWebSearchPreview20250311
		return nil
	case "web_search":
		legacyWebSearchServerTool := new(LegacyWebSearchServerTool)
		if err := utils.UnmarshalJSON(data, &legacyWebSearchServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == web_search", "LegacyWebSearchServerTool", "ResponsesRequestToolUnion", err)
		}

		u.LegacyWebSearchServerTool = legacyWebSearchServerTool
		u.Type = ResponsesRequestToolUnionTypeWebSearch
		return nil
	case "web_search_2025_08_26":
		webSearchServerTool := new(WebSearchServerTool)
		if err := utils.UnmarshalJSON(data, &webSearchServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == web_search_2025_08_26", "WebSearchServerTool", "ResponsesRequestToolUnion", err)
		}

		u.WebSearchServerTool = webSearchServerTool
		u.Type = ResponsesRequestToolUnionTypeWebSearch20250826
		return nil
	case "file_search":
		fileSearchServerTool := new(FileSearchServerTool)
		if err := utils.UnmarshalJSON(data, &fileSearchServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == file_search", "FileSearchServerTool", "ResponsesRequestToolUnion", err)
		}

		u.FileSearchServerTool = fileSearchServerTool
		u.Type = ResponsesRequestToolUnionTypeFileSearch
		return nil
	case "computer_use_preview":
		computerUseServerTool := new(ComputerUseServerTool)
		if err := utils.UnmarshalJSON(data, &computerUseServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == computer_use_preview", "ComputerUseServerTool", "ResponsesRequestToolUnion", err)
		}

		u.ComputerUseServerTool = computerUseServerTool
		u.Type = ResponsesRequestToolUnionTypeComputerUsePreview
		return nil
	case "code_interpreter":
		codeInterpreterServerTool := new(CodeInterpreterServerTool)
		if err := utils.UnmarshalJSON(data, &codeInterpreterServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == code_interpreter", "CodeInterpreterServerTool", "ResponsesRequestToolUnion", err)
		}

		u.CodeInterpreterServerTool = codeInterpreterServerTool
		u.Type = ResponsesRequestToolUnionTypeCodeInterpreter
		return nil
	case "mcp":
		mcpServerTool := new(McpServerTool)
		if err := utils.UnmarshalJSON(data, &mcpServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == mcp", "McpServerTool", "ResponsesRequestToolUnion", err)
		}

		u.McpServerTool = mcpServerTool
		u.Type = ResponsesRequestToolUnionTypeMcp
		return nil
	case "image_generation":
		imageGenerationServerTool := new(ImageGenerationServerTool)
		if err := utils.UnmarshalJSON(data, &imageGenerationServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == image_generation", "ImageGenerationServerTool", "ResponsesRequestToolUnion", err)
		}

		u.ImageGenerationServerTool = imageGenerationServerTool
		u.Type = ResponsesRequestToolUnionTypeImageGeneration
		return nil
	case "shell":
		shellServerTool := new(ShellServerTool)
		if err := utils.UnmarshalJSON(data, &shellServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == shell", "ShellServerTool", "ResponsesRequestToolUnion", err)
		}

		u.ShellServerTool = shellServerTool
		u.Type = ResponsesRequestToolUnionTypeShell
		return nil
	case "apply_patch":
		applyPatchServerTool := new(ApplyPatchServerTool)
		if err := utils.UnmarshalJSON(data, &applyPatchServerTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == apply_patch", "ApplyPatchServerTool", "ResponsesRequestToolUnion", err)
		}

		u.ApplyPatchServerTool = applyPatchServerTool
		u.Type = ResponsesRequestToolUnionTypeApplyPatch
		return nil
	case "custom":
		customTool := new(CustomTool)
		if err := utils.UnmarshalJSON(data, &customTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == custom", "CustomTool", "ResponsesRequestToolUnion", err)
		}

		u.CustomTool = customTool
		u.Type = ResponsesRequestToolUnionTypeCustom
		return nil
	case "namespace":
		namespaceTool := new(NamespaceTool)
		if err := utils.UnmarshalJSON(data, &namespaceTool, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == namespace", "NamespaceTool", "ResponsesRequestToolUnion", err)
		}

		u.NamespaceTool = namespaceTool
		u.Type = ResponsesRequestToolUnionTypeNamespace
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ResponsesRequestToolUnion")
}

func (u ResponsesRequestToolUnion) MarshalJSON() ([]byte, error) {
	if u.LocalShellTool != nil {
		return utils.MarshalJSON(u.LocalShellTool, "", true)
	}

	if u.ResponsesRequestToolFunction != nil {
		return utils.MarshalJSON(u.ResponsesRequestToolFunction, "", true)
	}

	if u.PreviewWebSearchServerTool != nil {
		return utils.MarshalJSON(u.PreviewWebSearchServerTool, "", true)
	}

	if u.Preview20250311WebSearchServerTool != nil {
		return utils.MarshalJSON(u.Preview20250311WebSearchServerTool, "", true)
	}

	if u.LegacyWebSearchServerTool != nil {
		return utils.MarshalJSON(u.LegacyWebSearchServerTool, "", true)
	}

	if u.WebSearchServerTool != nil {
		return utils.MarshalJSON(u.WebSearchServerTool, "", true)
	}

	if u.FileSearchServerTool != nil {
		return utils.MarshalJSON(u.FileSearchServerTool, "", true)
	}

	if u.ComputerUseServerTool != nil {
		return utils.MarshalJSON(u.ComputerUseServerTool, "", true)
	}

	if u.CodeInterpreterServerTool != nil {
		return utils.MarshalJSON(u.CodeInterpreterServerTool, "", true)
	}

	if u.McpServerTool != nil {
		return utils.MarshalJSON(u.McpServerTool, "", true)
	}

	if u.ImageGenerationServerTool != nil {
		return utils.MarshalJSON(u.ImageGenerationServerTool, "", true)
	}

	if u.ShellServerTool != nil {
		return utils.MarshalJSON(u.ShellServerTool, "", true)
	}

	if u.ApplyPatchServerTool != nil {
		return utils.MarshalJSON(u.ApplyPatchServerTool, "", true)
	}

	if u.CustomTool != nil {
		return utils.MarshalJSON(u.CustomTool, "", true)
	}

	if u.NamespaceTool != nil {
		return utils.MarshalJSON(u.NamespaceTool, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "ResponsesRequestToolUnion")
}

// ResponsesRequest - Request schema for Responses endpoint
type ResponsesRequest struct {
	Guardrails []string                                `json:"guardrails,omitzero"`
	Background optionalnullable.OptionalNullable[bool] `json:"background,omitzero"`
	// Enable automatic prompt caching. When set at the top level, the system automatically applies cache breakpoints to the last cacheable block in the request. When set on an individual content block, it marks an explicit cache breakpoint; block-level markers also work on OpenAI models that support explicit prompt caching — Melara converts them to the provider's native format.
	CacheControl *AnthropicCacheControlDirective `json:"cache_control,omitzero"`
	// Debug options for inspecting request transformations (streaming only)
	Debug *ChatDebugOptions `json:"debug,omitzero"`
	// Opt-in versioned router-level deferred-tool protocol. Replay assistant reasoning unchanged on continuation. The portable profile needs the catalog unchanged across a continuation; the universal profile accepts a changed catalog and, with `announce_catalog_changes`, tells the model about it.
	DeferredTools    *DeferredToolsControl                      `json:"deferred_tools,omitzero"`
	FrequencyPenalty optionalnullable.OptionalNullable[float64] `json:"frequency_penalty,omitzero"`
	// Provider-specific image configuration options. Keys and values vary by model/provider.
	ImageConfig map[string]ImageConfig                                    `json:"image_config,omitzero"`
	Include     optionalnullable.OptionalNullable[[]ResponseIncludesEnum] `json:"include,omitzero"`
	// Input for a response request - can be a string or array of items
	Input           *InputsUnion                              `json:"input,omitzero"`
	Instructions    optionalnullable.OptionalNullable[string] `json:"instructions,omitzero"`
	MaxOutputTokens optionalnullable.OptionalNullable[int64]  `json:"max_output_tokens,omitzero"`
	// Maximum number of server-tool (e.g. `melara:web_search`) agent steps the model may take during a request. Defaults to 30, which is also the maximum. Ignored when `stop_server_tools_when` is set.
	MaxToolCalls optionalnullable.OptionalNullable[int64] `json:"max_tool_calls,omitzero"`
	// Metadata key-value pairs for the request. Keys must be ≤64 characters and cannot contain brackets. Values must be ≤512 characters. Maximum 16 pairs allowed.
	Metadata optionalnullable.OptionalNullable[map[string]string] `json:"metadata,omitzero"`
	// Output modalities for the response. Supported values are "text" and "image".
	Modalities        []OutputModalityEnum                    `json:"modalities,omitzero"`
	Model             *string                                 `json:"model,omitzero"`
	Models            []string                                `json:"models,omitzero"`
	ParallelToolCalls optionalnullable.OptionalNullable[bool] `json:"parallel_tool_calls,omitzero"`
	// Plugins you want to enable for this request, including their settings.
	Plugins         []ResponsesRequestPlugin                   `json:"plugins,omitzero"`
	PresencePenalty optionalnullable.OptionalNullable[float64] `json:"presence_penalty,omitzero"`
	// Not supported on this proxy. Each response request is independent: no responses are stored, so a previous response cannot be referenced. Requests with a non-null value are rejected with a 400 error. Send the full conversation history in `input` instead.
	PreviousResponseID any                                                     `json:"previous_response_id,omitzero"`
	Prompt             optionalnullable.OptionalNullable[StoredPromptTemplate] `json:"prompt,omitzero"`
	PromptCacheKey     optionalnullable.OptionalNullable[string]               `json:"prompt_cache_key,omitzero"`
	// Request-level prompt-cache controls. `mode: "explicit"` disables OpenAI-managed breakpoints so only blocks marked with `prompt_cache_breakpoint` are cached. `ttl` sets the minimum cache lifetime for every breakpoint the request writes: "30m" (default) or "12h" (billed at the higher 12h cache-write rate). Only supported by OpenAI GPT-5.6 and newer.
	PromptCacheOptions optionalnullable.OptionalNullable[PromptCacheOptions] `json:"prompt_cache_options,omitzero"`
	// When multiple model providers are available, optionally indicate your routing preference.
	Provider optionalnullable.OptionalNullable[ProviderPreferences] `json:"provider,omitzero"`
	// Configuration for reasoning mode in the response
	Reasoning optionalnullable.OptionalNullable[ReasoningConfig] `json:"reasoning,omitzero"`
	// Recommended per-end-user identifier for abuse isolation. Use a stable ID, hash, or pseudonym. When a provider requires a user identity, Melara folds it into the hashed identity sent upstream and never forwards it raw. If omitted, requests use an account-level identity, so provider policy blocks can affect the whole account.
	SafetyIdentifier optionalnullable.OptionalNullable[string] `json:"safety_identifier,omitzero"`
	// The service tier to use for processing this request. `fast` is accepted as an alias for `priority`. `ultrafast` prefers ultrafast endpoints and falls back to `priority`, then default endpoints.
	ServiceTier optionalnullable.OptionalNullable[ResponsesRequestServiceTier] `default:"auto" json:"service_tier"`
	// A unique identifier for grouping related requests (e.g., a conversation or agent workflow). When provided, Melara uses it as the sticky routing key, routing all requests in the session to the same provider to maximize prompt cache hits. Also used for observability grouping. If provided in both the request body and the x-session-id header, the body value takes precedence. Maximum of 256 characters.
	SessionID *string `json:"session_id,omitzero"`
	// Stop conditions for the server-tool agent loop. Any condition firing halts the loop (OR logic). When set, this overrides `max_tool_calls`. When a condition fires while the model is still emitting tool calls, the pending tool calls are executed and one final turn is made with tool calls disabled so the response ends with a natural-language answer instead of an unfinished tool call.
	StopServerToolsWhen []StopServerToolsWhenCondition `json:"stop_server_tools_when,omitzero"`
	//lint:ignore U1000 accessed via reflection for JSON marshaling
	store       *bool                                      `const:"false"`
	Stream      *bool                                      `default:"false" json:"stream"`
	Temperature optionalnullable.OptionalNullable[float64] `json:"temperature,omitzero"`
	// Text output configuration including format and verbosity
	Text        *TextExtendedConfig                        `json:"text,omitzero"`
	ToolChoice  *OpenAIResponsesToolChoiceUnion            `json:"tool_choice,omitzero"`
	Tools       []ResponsesRequestToolUnion                `json:"tools,omitzero"`
	TopK        *int64                                     `json:"top_k,omitzero"`
	TopLogprobs optionalnullable.OptionalNullable[int64]   `json:"top_logprobs,omitzero"`
	TopP        optionalnullable.OptionalNullable[float64] `json:"top_p,omitzero"`
	// Metadata for observability and tracing. Known keys (trace_id, trace_name, span_name, generation_name, parent_span_id) have special handling. Additional keys are passed through as custom metadata to configured broadcast destinations.
	Trace      *TraceConfig                                                 `json:"trace,omitzero"`
	Truncation optionalnullable.OptionalNullable[OpenAIResponsesTruncation] `json:"truncation,omitzero"`
	// A unique identifier representing your end-user, which helps distinguish between different users of your app. This allows your app to identify specific users in case of abuse reports, preventing your entire app from being affected by the actions of individual users. Maximum of 256 characters.
	User *string `json:"user,omitzero"`
}

func (r ResponsesRequest) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(r, "", false)
}

func (r *ResponsesRequest) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &r, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (r *ResponsesRequest) GetBackground() optionalnullable.OptionalNullable[bool] {
	if r == nil {
		return nil
	}
	return r.Background
}

func (r *ResponsesRequest) GetCacheControl() *AnthropicCacheControlDirective {
	if r == nil {
		return nil
	}
	return r.CacheControl
}

func (r *ResponsesRequest) GetDebug() *ChatDebugOptions {
	if r == nil {
		return nil
	}
	return r.Debug
}

func (r *ResponsesRequest) GetDeferredTools() *DeferredToolsControl {
	if r == nil {
		return nil
	}
	return r.DeferredTools
}

func (r *ResponsesRequest) GetFrequencyPenalty() optionalnullable.OptionalNullable[float64] {
	if r == nil {
		return nil
	}
	return r.FrequencyPenalty
}

func (r *ResponsesRequest) GetImageConfig() map[string]ImageConfig {
	if r == nil {
		return nil
	}
	return r.ImageConfig
}

func (r *ResponsesRequest) GetInclude() optionalnullable.OptionalNullable[[]ResponseIncludesEnum] {
	if r == nil {
		return nil
	}
	return r.Include
}

func (r *ResponsesRequest) GetInput() *InputsUnion {
	if r == nil {
		return nil
	}
	return r.Input
}

func (r *ResponsesRequest) GetInstructions() optionalnullable.OptionalNullable[string] {
	if r == nil {
		return nil
	}
	return r.Instructions
}

func (r *ResponsesRequest) GetMaxOutputTokens() optionalnullable.OptionalNullable[int64] {
	if r == nil {
		return nil
	}
	return r.MaxOutputTokens
}

func (r *ResponsesRequest) GetMaxToolCalls() optionalnullable.OptionalNullable[int64] {
	if r == nil {
		return nil
	}
	return r.MaxToolCalls
}

func (r *ResponsesRequest) GetMetadata() optionalnullable.OptionalNullable[map[string]string] {
	if r == nil {
		return nil
	}
	return r.Metadata
}

func (r *ResponsesRequest) GetModalities() []OutputModalityEnum {
	if r == nil {
		return nil
	}
	return r.Modalities
}

func (r *ResponsesRequest) GetModel() *string {
	if r == nil {
		return nil
	}
	return r.Model
}

func (r *ResponsesRequest) GetModels() []string {
	if r == nil {
		return nil
	}
	return r.Models
}

func (r *ResponsesRequest) GetParallelToolCalls() optionalnullable.OptionalNullable[bool] {
	if r == nil {
		return nil
	}
	return r.ParallelToolCalls
}

func (r *ResponsesRequest) GetPlugins() []ResponsesRequestPlugin {
	if r == nil {
		return nil
	}
	return r.Plugins
}

func (r *ResponsesRequest) GetPresencePenalty() optionalnullable.OptionalNullable[float64] {
	if r == nil {
		return nil
	}
	return r.PresencePenalty
}

func (r *ResponsesRequest) GetPreviousResponseID() any {
	if r == nil {
		return nil
	}
	return r.PreviousResponseID
}

func (r *ResponsesRequest) GetPrompt() optionalnullable.OptionalNullable[StoredPromptTemplate] {
	if r == nil {
		return nil
	}
	return r.Prompt
}

func (r *ResponsesRequest) GetPromptCacheKey() optionalnullable.OptionalNullable[string] {
	if r == nil {
		return nil
	}
	return r.PromptCacheKey
}

func (r *ResponsesRequest) GetPromptCacheOptions() optionalnullable.OptionalNullable[PromptCacheOptions] {
	if r == nil {
		return nil
	}
	return r.PromptCacheOptions
}

func (r *ResponsesRequest) GetProvider() optionalnullable.OptionalNullable[ProviderPreferences] {
	if r == nil {
		return nil
	}
	return r.Provider
}

func (r *ResponsesRequest) GetReasoning() optionalnullable.OptionalNullable[ReasoningConfig] {
	if r == nil {
		return nil
	}
	return r.Reasoning
}

func (r *ResponsesRequest) GetSafetyIdentifier() optionalnullable.OptionalNullable[string] {
	if r == nil {
		return nil
	}
	return r.SafetyIdentifier
}

func (r *ResponsesRequest) GetServiceTier() optionalnullable.OptionalNullable[ResponsesRequestServiceTier] {
	if r == nil {
		return nil
	}
	return r.ServiceTier
}

func (r *ResponsesRequest) GetSessionID() *string {
	if r == nil {
		return nil
	}
	return r.SessionID
}

func (r *ResponsesRequest) GetStopServerToolsWhen() []StopServerToolsWhenCondition {
	if r == nil {
		return nil
	}
	return r.StopServerToolsWhen
}

func (r *ResponsesRequest) GetStore() *bool {
	return types.Pointer(false)
}

func (r *ResponsesRequest) GetStream() *bool {
	if r == nil {
		return nil
	}
	return r.Stream
}

func (r *ResponsesRequest) GetTemperature() optionalnullable.OptionalNullable[float64] {
	if r == nil {
		return nil
	}
	return r.Temperature
}

func (r *ResponsesRequest) GetText() *TextExtendedConfig {
	if r == nil {
		return nil
	}
	return r.Text
}

func (r *ResponsesRequest) GetToolChoice() *OpenAIResponsesToolChoiceUnion {
	if r == nil {
		return nil
	}
	return r.ToolChoice
}

func (r *ResponsesRequest) GetTools() []ResponsesRequestToolUnion {
	if r == nil {
		return nil
	}
	return r.Tools
}

func (r *ResponsesRequest) GetTopK() *int64 {
	if r == nil {
		return nil
	}
	return r.TopK
}

func (r *ResponsesRequest) GetTopLogprobs() optionalnullable.OptionalNullable[int64] {
	if r == nil {
		return nil
	}
	return r.TopLogprobs
}

func (r *ResponsesRequest) GetTopP() optionalnullable.OptionalNullable[float64] {
	if r == nil {
		return nil
	}
	return r.TopP
}

func (r *ResponsesRequest) GetTrace() *TraceConfig {
	if r == nil {
		return nil
	}
	return r.Trace
}

func (r *ResponsesRequest) GetTruncation() optionalnullable.OptionalNullable[OpenAIResponsesTruncation] {
	if r == nil {
		return nil
	}
	return r.Truncation
}

func (r *ResponsesRequest) GetUser() *string {
	if r == nil {
		return nil
	}
	return r.User
}

func CreateResponsesRequestToolUnionLocalShell(localShellTool LocalShellTool) ResponsesRequestToolUnion {
	localShellTool.Type = LocalShellToolType(ResponsesRequestToolUnionTypeLocalShell)
	return ResponsesRequestToolUnion{
		LocalShellTool: &localShellTool,
		Type:           ResponsesRequestToolUnionTypeLocalShell,
	}
}
