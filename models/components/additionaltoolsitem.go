package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

type AdditionalToolsItemRole string

const (
	AdditionalToolsItemRoleUnknown       AdditionalToolsItemRole = "unknown"
	AdditionalToolsItemRoleUser          AdditionalToolsItemRole = "user"
	AdditionalToolsItemRoleAssistant     AdditionalToolsItemRole = "assistant"
	AdditionalToolsItemRoleSystem        AdditionalToolsItemRole = "system"
	AdditionalToolsItemRoleCritic        AdditionalToolsItemRole = "critic"
	AdditionalToolsItemRoleDiscriminator AdditionalToolsItemRole = "discriminator"
	AdditionalToolsItemRoleDeveloper     AdditionalToolsItemRole = "developer"
	AdditionalToolsItemRoleTool          AdditionalToolsItemRole = "tool"
)

func (e AdditionalToolsItemRole) ToPointer() *AdditionalToolsItemRole {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *AdditionalToolsItemRole) IsExact() bool {
	if e != nil {
		switch *e {
		case "unknown", "user", "assistant", "system", "critic", "discriminator", "developer", "tool":
			return true
		}
	}
	return false
}

type AdditionalToolsItemTool struct {
	Type                 string         `json:"type"`
	AdditionalProperties map[string]any `additionalProperties:"true" json:"-"`
}

func (a AdditionalToolsItemTool) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(a, "", false)
}

func (a *AdditionalToolsItemTool) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &a, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (a *AdditionalToolsItemTool) GetType() string {
	if a == nil {
		return ""
	}
	return a.Type
}

func (a *AdditionalToolsItemTool) GetAdditionalProperties() map[string]any {
	if a == nil {
		return nil
	}
	return a.AdditionalProperties
}

type AdditionalToolsItemTypeFunction string

const (
	AdditionalToolsItemTypeFunctionFunction AdditionalToolsItemTypeFunction = "function"
)

func (e AdditionalToolsItemTypeFunction) ToPointer() *AdditionalToolsItemTypeFunction {
	return &e
}
func (e *AdditionalToolsItemTypeFunction) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "function":
		*e = AdditionalToolsItemTypeFunction(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "AdditionalToolsItemTypeFunction", v)
	}
}

type AdditionalToolsItemAllowedCaller string

const (
	AdditionalToolsItemAllowedCallerDirect       AdditionalToolsItemAllowedCaller = "direct"
	AdditionalToolsItemAllowedCallerProgrammatic AdditionalToolsItemAllowedCaller = "programmatic"
)

func (e AdditionalToolsItemAllowedCaller) ToPointer() *AdditionalToolsItemAllowedCaller {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *AdditionalToolsItemAllowedCaller) IsExact() bool {
	if e != nil {
		switch *e {
		case "direct", "programmatic":
			return true
		}
	}
	return false
}

// AdditionalToolsItemToolFunction - Function tool definition
type AdditionalToolsItemToolFunction struct {
	Description    optionalnullable.OptionalNullable[string]                             `json:"description,omitzero"`
	Name           string                                                                `json:"name"`
	Parameters     map[string]any                                                        `json:"parameters"`
	Strict         optionalnullable.OptionalNullable[bool]                               `json:"strict,omitzero"`
	Type           AdditionalToolsItemTypeFunction                                       `json:"type"`
	AllowedCallers optionalnullable.OptionalNullable[[]AdditionalToolsItemAllowedCaller] `json:"allowed_callers,omitzero"`
	// Lets the model keep working after calling this tool instead of waiting for its output. The tool is still executed by the client; return the result in a later request as a `function_call_output` with the original `call_id`. Only honored by providers whose Responses API supports async tools; ignored elsewhere.
	Async *bool `json:"async,omitzero"`
	// Withhold this tool from the model until `melara:tool_search` finds it. Where the request declares no search tool, Melara may add `melara:tool_search` to serve the flag, and otherwise sends the tool in full. A request that declares the search tool itself must keep at least one tool non-deferred.
	DeferLoading *bool                                             `json:"defer_loading,omitzero"`
	OutputSchema optionalnullable.OptionalNullable[map[string]any] `json:"output_schema,omitzero"`
}

func (a AdditionalToolsItemToolFunction) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(a, "", false)
}

func (a *AdditionalToolsItemToolFunction) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &a, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (a *AdditionalToolsItemToolFunction) GetDescription() optionalnullable.OptionalNullable[string] {
	if a == nil {
		return nil
	}
	return a.Description
}

func (a *AdditionalToolsItemToolFunction) GetName() string {
	if a == nil {
		return ""
	}
	return a.Name
}

func (a *AdditionalToolsItemToolFunction) GetParameters() map[string]any {
	if a == nil {
		return nil
	}
	return a.Parameters
}

func (a *AdditionalToolsItemToolFunction) GetStrict() optionalnullable.OptionalNullable[bool] {
	if a == nil {
		return nil
	}
	return a.Strict
}

func (a *AdditionalToolsItemToolFunction) GetType() AdditionalToolsItemTypeFunction {
	if a == nil {
		return AdditionalToolsItemTypeFunction("")
	}
	return a.Type
}

func (a *AdditionalToolsItemToolFunction) GetAllowedCallers() optionalnullable.OptionalNullable[[]AdditionalToolsItemAllowedCaller] {
	if a == nil {
		return nil
	}
	return a.AllowedCallers
}

func (a *AdditionalToolsItemToolFunction) GetAsync() *bool {
	if a == nil {
		return nil
	}
	return a.Async
}

func (a *AdditionalToolsItemToolFunction) GetDeferLoading() *bool {
	if a == nil {
		return nil
	}
	return a.DeferLoading
}

func (a *AdditionalToolsItemToolFunction) GetOutputSchema() optionalnullable.OptionalNullable[map[string]any] {
	if a == nil {
		return nil
	}
	return a.OutputSchema
}

type AdditionalToolsItemToolUnionType string

const (
	AdditionalToolsItemToolUnionTypeLocalShellTool                     AdditionalToolsItemToolUnionType = "LocalShellTool"
	AdditionalToolsItemToolUnionTypeAdditionalToolsItemToolFunction    AdditionalToolsItemToolUnionType = "AdditionalToolsItem_tool_Function"
	AdditionalToolsItemToolUnionTypePreviewWebSearchServerTool         AdditionalToolsItemToolUnionType = "Preview_WebSearchServerTool"
	AdditionalToolsItemToolUnionTypePreview20250311WebSearchServerTool AdditionalToolsItemToolUnionType = "Preview_20250311_WebSearchServerTool"
	AdditionalToolsItemToolUnionTypeLegacyWebSearchServerTool          AdditionalToolsItemToolUnionType = "Legacy_WebSearchServerTool"
	AdditionalToolsItemToolUnionTypeWebSearchServerTool                AdditionalToolsItemToolUnionType = "WebSearchServerTool"
	AdditionalToolsItemToolUnionTypeFileSearchServerTool               AdditionalToolsItemToolUnionType = "FileSearchServerTool"
	AdditionalToolsItemToolUnionTypeComputerUseServerTool              AdditionalToolsItemToolUnionType = "ComputerUseServerTool"
	AdditionalToolsItemToolUnionTypeCodeInterpreterServerTool          AdditionalToolsItemToolUnionType = "CodeInterpreterServerTool"
	AdditionalToolsItemToolUnionTypeMcpServerTool                      AdditionalToolsItemToolUnionType = "McpServerTool"
	AdditionalToolsItemToolUnionTypeImageGenerationServerTool          AdditionalToolsItemToolUnionType = "ImageGenerationServerTool"
	AdditionalToolsItemToolUnionTypeShellServerTool                    AdditionalToolsItemToolUnionType = "ShellServerTool"
	AdditionalToolsItemToolUnionTypeApplyPatchServerTool               AdditionalToolsItemToolUnionType = "ApplyPatchServerTool"
	AdditionalToolsItemToolUnionTypeCustomTool                         AdditionalToolsItemToolUnionType = "CustomTool"
	AdditionalToolsItemToolUnionTypeNamespaceTool                      AdditionalToolsItemToolUnionType = "NamespaceTool"
	AdditionalToolsItemToolUnionTypeAdditionalToolsItemTool            AdditionalToolsItemToolUnionType = "AdditionalToolsItem_tool"
)

type AdditionalToolsItemToolUnion struct {
	LocalShellTool                     *LocalShellTool                     `queryParam:"inline" union:"member"`
	AdditionalToolsItemToolFunction    *AdditionalToolsItemToolFunction    `queryParam:"inline" union:"member"`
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
	AdditionalToolsItemTool            *AdditionalToolsItemTool            `queryParam:"inline" union:"member"`

	Type AdditionalToolsItemToolUnionType
}

func CreateAdditionalToolsItemToolUnionAdditionalToolsItemToolFunction(additionalToolsItemToolFunction AdditionalToolsItemToolFunction) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeAdditionalToolsItemToolFunction

	return AdditionalToolsItemToolUnion{
		AdditionalToolsItemToolFunction: &additionalToolsItemToolFunction,
		Type:                            typ,
	}
}

func CreateAdditionalToolsItemToolUnionPreviewWebSearchServerTool(previewWebSearchServerTool PreviewWebSearchServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypePreviewWebSearchServerTool

	return AdditionalToolsItemToolUnion{
		PreviewWebSearchServerTool: &previewWebSearchServerTool,
		Type:                       typ,
	}
}

func CreateAdditionalToolsItemToolUnionPreview20250311WebSearchServerTool(preview20250311WebSearchServerTool Preview20250311WebSearchServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypePreview20250311WebSearchServerTool

	return AdditionalToolsItemToolUnion{
		Preview20250311WebSearchServerTool: &preview20250311WebSearchServerTool,
		Type:                               typ,
	}
}

func CreateAdditionalToolsItemToolUnionLegacyWebSearchServerTool(legacyWebSearchServerTool LegacyWebSearchServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeLegacyWebSearchServerTool

	return AdditionalToolsItemToolUnion{
		LegacyWebSearchServerTool: &legacyWebSearchServerTool,
		Type:                      typ,
	}
}

func CreateAdditionalToolsItemToolUnionWebSearchServerTool(webSearchServerTool WebSearchServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeWebSearchServerTool

	return AdditionalToolsItemToolUnion{
		WebSearchServerTool: &webSearchServerTool,
		Type:                typ,
	}
}

func CreateAdditionalToolsItemToolUnionFileSearchServerTool(fileSearchServerTool FileSearchServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeFileSearchServerTool

	return AdditionalToolsItemToolUnion{
		FileSearchServerTool: &fileSearchServerTool,
		Type:                 typ,
	}
}

func CreateAdditionalToolsItemToolUnionComputerUseServerTool(computerUseServerTool ComputerUseServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeComputerUseServerTool

	return AdditionalToolsItemToolUnion{
		ComputerUseServerTool: &computerUseServerTool,
		Type:                  typ,
	}
}

func CreateAdditionalToolsItemToolUnionCodeInterpreterServerTool(codeInterpreterServerTool CodeInterpreterServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeCodeInterpreterServerTool

	return AdditionalToolsItemToolUnion{
		CodeInterpreterServerTool: &codeInterpreterServerTool,
		Type:                      typ,
	}
}

func CreateAdditionalToolsItemToolUnionMcpServerTool(mcpServerTool McpServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeMcpServerTool

	return AdditionalToolsItemToolUnion{
		McpServerTool: &mcpServerTool,
		Type:          typ,
	}
}

func CreateAdditionalToolsItemToolUnionImageGenerationServerTool(imageGenerationServerTool ImageGenerationServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeImageGenerationServerTool

	return AdditionalToolsItemToolUnion{
		ImageGenerationServerTool: &imageGenerationServerTool,
		Type:                      typ,
	}
}

func CreateAdditionalToolsItemToolUnionShellServerTool(shellServerTool ShellServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeShellServerTool

	return AdditionalToolsItemToolUnion{
		ShellServerTool: &shellServerTool,
		Type:            typ,
	}
}

func CreateAdditionalToolsItemToolUnionApplyPatchServerTool(applyPatchServerTool ApplyPatchServerTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeApplyPatchServerTool

	return AdditionalToolsItemToolUnion{
		ApplyPatchServerTool: &applyPatchServerTool,
		Type:                 typ,
	}
}

func CreateAdditionalToolsItemToolUnionCustomTool(customTool CustomTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeCustomTool

	return AdditionalToolsItemToolUnion{
		CustomTool: &customTool,
		Type:       typ,
	}
}

func CreateAdditionalToolsItemToolUnionNamespaceTool(namespaceTool NamespaceTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeNamespaceTool

	return AdditionalToolsItemToolUnion{
		NamespaceTool: &namespaceTool,
		Type:          typ,
	}
}

func CreateAdditionalToolsItemToolUnionAdditionalToolsItemTool(additionalToolsItemTool AdditionalToolsItemTool) AdditionalToolsItemToolUnion {
	typ := AdditionalToolsItemToolUnionTypeAdditionalToolsItemTool

	return AdditionalToolsItemToolUnion{
		AdditionalToolsItemTool: &additionalToolsItemTool,
		Type:                    typ,
	}
}

func (u *AdditionalToolsItemToolUnion) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = AdditionalToolsItemToolUnion{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	var candidates []utils.UnionCandidate

	var localShellTool LocalShellTool = LocalShellTool{}
	if err := utils.UnmarshalJSON(data, &localShellTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeLocalShellTool,
			Value: &localShellTool,
		})
	}

	// Collect all valid candidates
	var additionalToolsItemToolFunction AdditionalToolsItemToolFunction = AdditionalToolsItemToolFunction{}
	if err := utils.UnmarshalJSON(data, &additionalToolsItemToolFunction, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeAdditionalToolsItemToolFunction,
			Value: &additionalToolsItemToolFunction,
		})
	}

	var previewWebSearchServerTool PreviewWebSearchServerTool = PreviewWebSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &previewWebSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypePreviewWebSearchServerTool,
			Value: &previewWebSearchServerTool,
		})
	}

	var preview20250311WebSearchServerTool Preview20250311WebSearchServerTool = Preview20250311WebSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &preview20250311WebSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypePreview20250311WebSearchServerTool,
			Value: &preview20250311WebSearchServerTool,
		})
	}

	var legacyWebSearchServerTool LegacyWebSearchServerTool = LegacyWebSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &legacyWebSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeLegacyWebSearchServerTool,
			Value: &legacyWebSearchServerTool,
		})
	}

	var webSearchServerTool WebSearchServerTool = WebSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &webSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeWebSearchServerTool,
			Value: &webSearchServerTool,
		})
	}

	var fileSearchServerTool FileSearchServerTool = FileSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &fileSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeFileSearchServerTool,
			Value: &fileSearchServerTool,
		})
	}

	var computerUseServerTool ComputerUseServerTool = ComputerUseServerTool{}
	if err := utils.UnmarshalJSON(data, &computerUseServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeComputerUseServerTool,
			Value: &computerUseServerTool,
		})
	}

	var codeInterpreterServerTool CodeInterpreterServerTool = CodeInterpreterServerTool{}
	if err := utils.UnmarshalJSON(data, &codeInterpreterServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeCodeInterpreterServerTool,
			Value: &codeInterpreterServerTool,
		})
	}

	var mcpServerTool McpServerTool = McpServerTool{}
	if err := utils.UnmarshalJSON(data, &mcpServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeMcpServerTool,
			Value: &mcpServerTool,
		})
	}

	var imageGenerationServerTool ImageGenerationServerTool = ImageGenerationServerTool{}
	if err := utils.UnmarshalJSON(data, &imageGenerationServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeImageGenerationServerTool,
			Value: &imageGenerationServerTool,
		})
	}

	var shellServerTool ShellServerTool = ShellServerTool{}
	if err := utils.UnmarshalJSON(data, &shellServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeShellServerTool,
			Value: &shellServerTool,
		})
	}

	var applyPatchServerTool ApplyPatchServerTool = ApplyPatchServerTool{}
	if err := utils.UnmarshalJSON(data, &applyPatchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeApplyPatchServerTool,
			Value: &applyPatchServerTool,
		})
	}

	var customTool CustomTool = CustomTool{}
	if err := utils.UnmarshalJSON(data, &customTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeCustomTool,
			Value: &customTool,
		})
	}

	var namespaceTool NamespaceTool = NamespaceTool{}
	if err := utils.UnmarshalJSON(data, &namespaceTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeNamespaceTool,
			Value: &namespaceTool,
		})
	}

	var additionalToolsItemTool AdditionalToolsItemTool = AdditionalToolsItemTool{}
	if err := utils.UnmarshalJSON(data, &additionalToolsItemTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AdditionalToolsItemToolUnionTypeAdditionalToolsItemTool,
			Value: &additionalToolsItemTool,
		})
	}

	if len(candidates) == 0 {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "AdditionalToolsItemToolUnion")
	}

	// Pick the best candidate using multi-stage filtering
	best := utils.PickBestUnionCandidate(candidates, data)
	if best == nil {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "AdditionalToolsItemToolUnion")
	}

	// Set the union type and value based on the best candidate
	u.Type = best.Type.(AdditionalToolsItemToolUnionType)
	switch best.Type {
	case AdditionalToolsItemToolUnionTypeLocalShellTool:
		u.LocalShellTool = best.Value.(*LocalShellTool)
		return nil
	case AdditionalToolsItemToolUnionTypeAdditionalToolsItemToolFunction:
		u.AdditionalToolsItemToolFunction = best.Value.(*AdditionalToolsItemToolFunction)
		return nil
	case AdditionalToolsItemToolUnionTypePreviewWebSearchServerTool:
		u.PreviewWebSearchServerTool = best.Value.(*PreviewWebSearchServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypePreview20250311WebSearchServerTool:
		u.Preview20250311WebSearchServerTool = best.Value.(*Preview20250311WebSearchServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeLegacyWebSearchServerTool:
		u.LegacyWebSearchServerTool = best.Value.(*LegacyWebSearchServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeWebSearchServerTool:
		u.WebSearchServerTool = best.Value.(*WebSearchServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeFileSearchServerTool:
		u.FileSearchServerTool = best.Value.(*FileSearchServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeComputerUseServerTool:
		u.ComputerUseServerTool = best.Value.(*ComputerUseServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeCodeInterpreterServerTool:
		u.CodeInterpreterServerTool = best.Value.(*CodeInterpreterServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeMcpServerTool:
		u.McpServerTool = best.Value.(*McpServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeImageGenerationServerTool:
		u.ImageGenerationServerTool = best.Value.(*ImageGenerationServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeShellServerTool:
		u.ShellServerTool = best.Value.(*ShellServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeApplyPatchServerTool:
		u.ApplyPatchServerTool = best.Value.(*ApplyPatchServerTool)
		return nil
	case AdditionalToolsItemToolUnionTypeCustomTool:
		u.CustomTool = best.Value.(*CustomTool)
		return nil
	case AdditionalToolsItemToolUnionTypeNamespaceTool:
		u.NamespaceTool = best.Value.(*NamespaceTool)
		return nil
	case AdditionalToolsItemToolUnionTypeAdditionalToolsItemTool:
		u.AdditionalToolsItemTool = best.Value.(*AdditionalToolsItemTool)
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "AdditionalToolsItemToolUnion")
}

func (u AdditionalToolsItemToolUnion) MarshalJSON() ([]byte, error) {
	if u.LocalShellTool != nil {
		return utils.MarshalJSON(u.LocalShellTool, "", true)
	}

	if u.AdditionalToolsItemToolFunction != nil {
		return utils.MarshalJSON(u.AdditionalToolsItemToolFunction, "", true)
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

	if u.AdditionalToolsItemTool != nil {
		return utils.MarshalJSON(u.AdditionalToolsItemTool, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "AdditionalToolsItemToolUnion")
}

type TypeAdditionalTools string

const (
	TypeAdditionalToolsAdditionalTools TypeAdditionalTools = "additional_tools"
)

func (e TypeAdditionalTools) ToPointer() *TypeAdditionalTools {
	return &e
}
func (e *TypeAdditionalTools) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "additional_tools":
		*e = TypeAdditionalTools(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "TypeAdditionalTools", v)
	}
}

// AdditionalToolsItem - Additional tools made available to the model at this point in the input
type AdditionalToolsItem struct {
	ID    optionalnullable.OptionalNullable[string] `json:"id,omitzero"`
	Role  AdditionalToolsItemRole                   `json:"role"`
	Tools []AdditionalToolsItemToolUnion            `json:"tools"`
	Type  TypeAdditionalTools                       `json:"type"`
}

func (a AdditionalToolsItem) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(a, "", false)
}

func (a *AdditionalToolsItem) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &a, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (a *AdditionalToolsItem) GetID() optionalnullable.OptionalNullable[string] {
	if a == nil {
		return nil
	}
	return a.ID
}

func (a *AdditionalToolsItem) GetRole() AdditionalToolsItemRole {
	if a == nil {
		return AdditionalToolsItemRole("")
	}
	return a.Role
}

func (a *AdditionalToolsItem) GetTools() []AdditionalToolsItemToolUnion {
	if a == nil {
		return []AdditionalToolsItemToolUnion{}
	}
	return a.Tools
}

func (a *AdditionalToolsItem) GetType() TypeAdditionalTools {
	if a == nil {
		return TypeAdditionalTools("")
	}
	return a.Type
}

func CreateAdditionalToolsItemToolUnionLocalShellTool(localShellTool LocalShellTool) AdditionalToolsItemToolUnion {
	return AdditionalToolsItemToolUnion{
		LocalShellTool: &localShellTool,
		Type:           AdditionalToolsItemToolUnionTypeLocalShellTool,
	}
}
