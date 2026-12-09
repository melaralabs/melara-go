package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

type ToolSearchOutputItemExecution string

const (
	ToolSearchOutputItemExecutionServer ToolSearchOutputItemExecution = "server"
	ToolSearchOutputItemExecutionClient ToolSearchOutputItemExecution = "client"
)

func (e ToolSearchOutputItemExecution) ToPointer() *ToolSearchOutputItemExecution {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *ToolSearchOutputItemExecution) IsExact() bool {
	if e != nil {
		switch *e {
		case "server", "client":
			return true
		}
	}
	return false
}

type ToolSearchOutputItemStatus string

const (
	ToolSearchOutputItemStatusInProgress ToolSearchOutputItemStatus = "in_progress"
	ToolSearchOutputItemStatusCompleted  ToolSearchOutputItemStatus = "completed"
	ToolSearchOutputItemStatusIncomplete ToolSearchOutputItemStatus = "incomplete"
)

func (e ToolSearchOutputItemStatus) ToPointer() *ToolSearchOutputItemStatus {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *ToolSearchOutputItemStatus) IsExact() bool {
	if e != nil {
		switch *e {
		case "in_progress", "completed", "incomplete":
			return true
		}
	}
	return false
}

type ToolSearchOutputItemTool struct {
	Type                 string         `json:"type"`
	AdditionalProperties map[string]any `additionalProperties:"true" json:"-"`
}

func (t ToolSearchOutputItemTool) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(t, "", false)
}

func (t *ToolSearchOutputItemTool) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &t, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (t *ToolSearchOutputItemTool) GetType() string {
	if t == nil {
		return ""
	}
	return t.Type
}

func (t *ToolSearchOutputItemTool) GetAdditionalProperties() map[string]any {
	if t == nil {
		return nil
	}
	return t.AdditionalProperties
}

type ToolSearchOutputItemTypeFunction string

const (
	ToolSearchOutputItemTypeFunctionFunction ToolSearchOutputItemTypeFunction = "function"
)

func (e ToolSearchOutputItemTypeFunction) ToPointer() *ToolSearchOutputItemTypeFunction {
	return &e
}
func (e *ToolSearchOutputItemTypeFunction) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "function":
		*e = ToolSearchOutputItemTypeFunction(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "ToolSearchOutputItemTypeFunction", v)
	}
}

type ToolSearchOutputItemAllowedCaller string

const (
	ToolSearchOutputItemAllowedCallerDirect       ToolSearchOutputItemAllowedCaller = "direct"
	ToolSearchOutputItemAllowedCallerProgrammatic ToolSearchOutputItemAllowedCaller = "programmatic"
)

func (e ToolSearchOutputItemAllowedCaller) ToPointer() *ToolSearchOutputItemAllowedCaller {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *ToolSearchOutputItemAllowedCaller) IsExact() bool {
	if e != nil {
		switch *e {
		case "direct", "programmatic":
			return true
		}
	}
	return false
}

// ToolSearchOutputItemToolFunction - Function tool definition
type ToolSearchOutputItemToolFunction struct {
	Description    optionalnullable.OptionalNullable[string]                              `json:"description,omitzero"`
	Name           string                                                                 `json:"name"`
	Parameters     map[string]any                                                         `json:"parameters"`
	Strict         optionalnullable.OptionalNullable[bool]                                `json:"strict,omitzero"`
	Type           ToolSearchOutputItemTypeFunction                                       `json:"type"`
	AllowedCallers optionalnullable.OptionalNullable[[]ToolSearchOutputItemAllowedCaller] `json:"allowed_callers,omitzero"`
	// Lets the model keep working after calling this tool instead of waiting for its output. The tool is still executed by the client; return the result in a later request as a `function_call_output` with the original `call_id`. Only honored by providers whose Responses API supports async tools; ignored elsewhere.
	Async *bool `json:"async,omitzero"`
	// Withhold this tool from the model until `melara:tool_search` finds it. Where the request declares no search tool, Melara may add `melara:tool_search` to serve the flag, and otherwise sends the tool in full. A request that declares the search tool itself must keep at least one tool non-deferred.
	DeferLoading *bool                                             `json:"defer_loading,omitzero"`
	OutputSchema optionalnullable.OptionalNullable[map[string]any] `json:"output_schema,omitzero"`
}

func (t ToolSearchOutputItemToolFunction) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(t, "", false)
}

func (t *ToolSearchOutputItemToolFunction) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &t, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (t *ToolSearchOutputItemToolFunction) GetDescription() optionalnullable.OptionalNullable[string] {
	if t == nil {
		return nil
	}
	return t.Description
}

func (t *ToolSearchOutputItemToolFunction) GetName() string {
	if t == nil {
		return ""
	}
	return t.Name
}

func (t *ToolSearchOutputItemToolFunction) GetParameters() map[string]any {
	if t == nil {
		return nil
	}
	return t.Parameters
}

func (t *ToolSearchOutputItemToolFunction) GetStrict() optionalnullable.OptionalNullable[bool] {
	if t == nil {
		return nil
	}
	return t.Strict
}

func (t *ToolSearchOutputItemToolFunction) GetType() ToolSearchOutputItemTypeFunction {
	if t == nil {
		return ToolSearchOutputItemTypeFunction("")
	}
	return t.Type
}

func (t *ToolSearchOutputItemToolFunction) GetAllowedCallers() optionalnullable.OptionalNullable[[]ToolSearchOutputItemAllowedCaller] {
	if t == nil {
		return nil
	}
	return t.AllowedCallers
}

func (t *ToolSearchOutputItemToolFunction) GetAsync() *bool {
	if t == nil {
		return nil
	}
	return t.Async
}

func (t *ToolSearchOutputItemToolFunction) GetDeferLoading() *bool {
	if t == nil {
		return nil
	}
	return t.DeferLoading
}

func (t *ToolSearchOutputItemToolFunction) GetOutputSchema() optionalnullable.OptionalNullable[map[string]any] {
	if t == nil {
		return nil
	}
	return t.OutputSchema
}

type ToolSearchOutputItemToolUnionType string

const (
	ToolSearchOutputItemToolUnionTypeLocalShellTool                     ToolSearchOutputItemToolUnionType = "LocalShellTool"
	ToolSearchOutputItemToolUnionTypeToolSearchOutputItemToolFunction   ToolSearchOutputItemToolUnionType = "ToolSearchOutputItem_tool_Function"
	ToolSearchOutputItemToolUnionTypePreviewWebSearchServerTool         ToolSearchOutputItemToolUnionType = "Preview_WebSearchServerTool"
	ToolSearchOutputItemToolUnionTypePreview20250311WebSearchServerTool ToolSearchOutputItemToolUnionType = "Preview_20250311_WebSearchServerTool"
	ToolSearchOutputItemToolUnionTypeLegacyWebSearchServerTool          ToolSearchOutputItemToolUnionType = "Legacy_WebSearchServerTool"
	ToolSearchOutputItemToolUnionTypeWebSearchServerTool                ToolSearchOutputItemToolUnionType = "WebSearchServerTool"
	ToolSearchOutputItemToolUnionTypeFileSearchServerTool               ToolSearchOutputItemToolUnionType = "FileSearchServerTool"
	ToolSearchOutputItemToolUnionTypeComputerUseServerTool              ToolSearchOutputItemToolUnionType = "ComputerUseServerTool"
	ToolSearchOutputItemToolUnionTypeCodeInterpreterServerTool          ToolSearchOutputItemToolUnionType = "CodeInterpreterServerTool"
	ToolSearchOutputItemToolUnionTypeMcpServerTool                      ToolSearchOutputItemToolUnionType = "McpServerTool"
	ToolSearchOutputItemToolUnionTypeImageGenerationServerTool          ToolSearchOutputItemToolUnionType = "ImageGenerationServerTool"
	ToolSearchOutputItemToolUnionTypeShellServerTool                    ToolSearchOutputItemToolUnionType = "ShellServerTool"
	ToolSearchOutputItemToolUnionTypeApplyPatchServerTool               ToolSearchOutputItemToolUnionType = "ApplyPatchServerTool"
	ToolSearchOutputItemToolUnionTypeCustomTool                         ToolSearchOutputItemToolUnionType = "CustomTool"
	ToolSearchOutputItemToolUnionTypeNamespaceTool                      ToolSearchOutputItemToolUnionType = "NamespaceTool"
	ToolSearchOutputItemToolUnionTypeToolSearchOutputItemTool           ToolSearchOutputItemToolUnionType = "ToolSearchOutputItem_tool"
)

type ToolSearchOutputItemToolUnion struct {
	LocalShellTool                     *LocalShellTool                     `queryParam:"inline" union:"member"`
	ToolSearchOutputItemToolFunction   *ToolSearchOutputItemToolFunction   `queryParam:"inline" union:"member"`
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
	ToolSearchOutputItemTool           *ToolSearchOutputItemTool           `queryParam:"inline" union:"member"`

	Type ToolSearchOutputItemToolUnionType
}

func CreateToolSearchOutputItemToolUnionToolSearchOutputItemToolFunction(toolSearchOutputItemToolFunction ToolSearchOutputItemToolFunction) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeToolSearchOutputItemToolFunction

	return ToolSearchOutputItemToolUnion{
		ToolSearchOutputItemToolFunction: &toolSearchOutputItemToolFunction,
		Type:                             typ,
	}
}

func CreateToolSearchOutputItemToolUnionPreviewWebSearchServerTool(previewWebSearchServerTool PreviewWebSearchServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypePreviewWebSearchServerTool

	return ToolSearchOutputItemToolUnion{
		PreviewWebSearchServerTool: &previewWebSearchServerTool,
		Type:                       typ,
	}
}

func CreateToolSearchOutputItemToolUnionPreview20250311WebSearchServerTool(preview20250311WebSearchServerTool Preview20250311WebSearchServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypePreview20250311WebSearchServerTool

	return ToolSearchOutputItemToolUnion{
		Preview20250311WebSearchServerTool: &preview20250311WebSearchServerTool,
		Type:                               typ,
	}
}

func CreateToolSearchOutputItemToolUnionLegacyWebSearchServerTool(legacyWebSearchServerTool LegacyWebSearchServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeLegacyWebSearchServerTool

	return ToolSearchOutputItemToolUnion{
		LegacyWebSearchServerTool: &legacyWebSearchServerTool,
		Type:                      typ,
	}
}

func CreateToolSearchOutputItemToolUnionWebSearchServerTool(webSearchServerTool WebSearchServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeWebSearchServerTool

	return ToolSearchOutputItemToolUnion{
		WebSearchServerTool: &webSearchServerTool,
		Type:                typ,
	}
}

func CreateToolSearchOutputItemToolUnionFileSearchServerTool(fileSearchServerTool FileSearchServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeFileSearchServerTool

	return ToolSearchOutputItemToolUnion{
		FileSearchServerTool: &fileSearchServerTool,
		Type:                 typ,
	}
}

func CreateToolSearchOutputItemToolUnionComputerUseServerTool(computerUseServerTool ComputerUseServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeComputerUseServerTool

	return ToolSearchOutputItemToolUnion{
		ComputerUseServerTool: &computerUseServerTool,
		Type:                  typ,
	}
}

func CreateToolSearchOutputItemToolUnionCodeInterpreterServerTool(codeInterpreterServerTool CodeInterpreterServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeCodeInterpreterServerTool

	return ToolSearchOutputItemToolUnion{
		CodeInterpreterServerTool: &codeInterpreterServerTool,
		Type:                      typ,
	}
}

func CreateToolSearchOutputItemToolUnionMcpServerTool(mcpServerTool McpServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeMcpServerTool

	return ToolSearchOutputItemToolUnion{
		McpServerTool: &mcpServerTool,
		Type:          typ,
	}
}

func CreateToolSearchOutputItemToolUnionImageGenerationServerTool(imageGenerationServerTool ImageGenerationServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeImageGenerationServerTool

	return ToolSearchOutputItemToolUnion{
		ImageGenerationServerTool: &imageGenerationServerTool,
		Type:                      typ,
	}
}

func CreateToolSearchOutputItemToolUnionShellServerTool(shellServerTool ShellServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeShellServerTool

	return ToolSearchOutputItemToolUnion{
		ShellServerTool: &shellServerTool,
		Type:            typ,
	}
}

func CreateToolSearchOutputItemToolUnionApplyPatchServerTool(applyPatchServerTool ApplyPatchServerTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeApplyPatchServerTool

	return ToolSearchOutputItemToolUnion{
		ApplyPatchServerTool: &applyPatchServerTool,
		Type:                 typ,
	}
}

func CreateToolSearchOutputItemToolUnionCustomTool(customTool CustomTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeCustomTool

	return ToolSearchOutputItemToolUnion{
		CustomTool: &customTool,
		Type:       typ,
	}
}

func CreateToolSearchOutputItemToolUnionNamespaceTool(namespaceTool NamespaceTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeNamespaceTool

	return ToolSearchOutputItemToolUnion{
		NamespaceTool: &namespaceTool,
		Type:          typ,
	}
}

func CreateToolSearchOutputItemToolUnionToolSearchOutputItemTool(toolSearchOutputItemTool ToolSearchOutputItemTool) ToolSearchOutputItemToolUnion {
	typ := ToolSearchOutputItemToolUnionTypeToolSearchOutputItemTool

	return ToolSearchOutputItemToolUnion{
		ToolSearchOutputItemTool: &toolSearchOutputItemTool,
		Type:                     typ,
	}
}

func (u *ToolSearchOutputItemToolUnion) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = ToolSearchOutputItemToolUnion{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	var candidates []utils.UnionCandidate

	var localShellTool LocalShellTool = LocalShellTool{}
	if err := utils.UnmarshalJSON(data, &localShellTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeLocalShellTool,
			Value: &localShellTool,
		})
	}

	// Collect all valid candidates
	var toolSearchOutputItemToolFunction ToolSearchOutputItemToolFunction = ToolSearchOutputItemToolFunction{}
	if err := utils.UnmarshalJSON(data, &toolSearchOutputItemToolFunction, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeToolSearchOutputItemToolFunction,
			Value: &toolSearchOutputItemToolFunction,
		})
	}

	var previewWebSearchServerTool PreviewWebSearchServerTool = PreviewWebSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &previewWebSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypePreviewWebSearchServerTool,
			Value: &previewWebSearchServerTool,
		})
	}

	var preview20250311WebSearchServerTool Preview20250311WebSearchServerTool = Preview20250311WebSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &preview20250311WebSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypePreview20250311WebSearchServerTool,
			Value: &preview20250311WebSearchServerTool,
		})
	}

	var legacyWebSearchServerTool LegacyWebSearchServerTool = LegacyWebSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &legacyWebSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeLegacyWebSearchServerTool,
			Value: &legacyWebSearchServerTool,
		})
	}

	var webSearchServerTool WebSearchServerTool = WebSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &webSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeWebSearchServerTool,
			Value: &webSearchServerTool,
		})
	}

	var fileSearchServerTool FileSearchServerTool = FileSearchServerTool{}
	if err := utils.UnmarshalJSON(data, &fileSearchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeFileSearchServerTool,
			Value: &fileSearchServerTool,
		})
	}

	var computerUseServerTool ComputerUseServerTool = ComputerUseServerTool{}
	if err := utils.UnmarshalJSON(data, &computerUseServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeComputerUseServerTool,
			Value: &computerUseServerTool,
		})
	}

	var codeInterpreterServerTool CodeInterpreterServerTool = CodeInterpreterServerTool{}
	if err := utils.UnmarshalJSON(data, &codeInterpreterServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeCodeInterpreterServerTool,
			Value: &codeInterpreterServerTool,
		})
	}

	var mcpServerTool McpServerTool = McpServerTool{}
	if err := utils.UnmarshalJSON(data, &mcpServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeMcpServerTool,
			Value: &mcpServerTool,
		})
	}

	var imageGenerationServerTool ImageGenerationServerTool = ImageGenerationServerTool{}
	if err := utils.UnmarshalJSON(data, &imageGenerationServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeImageGenerationServerTool,
			Value: &imageGenerationServerTool,
		})
	}

	var shellServerTool ShellServerTool = ShellServerTool{}
	if err := utils.UnmarshalJSON(data, &shellServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeShellServerTool,
			Value: &shellServerTool,
		})
	}

	var applyPatchServerTool ApplyPatchServerTool = ApplyPatchServerTool{}
	if err := utils.UnmarshalJSON(data, &applyPatchServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeApplyPatchServerTool,
			Value: &applyPatchServerTool,
		})
	}

	var customTool CustomTool = CustomTool{}
	if err := utils.UnmarshalJSON(data, &customTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeCustomTool,
			Value: &customTool,
		})
	}

	var namespaceTool NamespaceTool = NamespaceTool{}
	if err := utils.UnmarshalJSON(data, &namespaceTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeNamespaceTool,
			Value: &namespaceTool,
		})
	}

	var toolSearchOutputItemTool ToolSearchOutputItemTool = ToolSearchOutputItemTool{}
	if err := utils.UnmarshalJSON(data, &toolSearchOutputItemTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ToolSearchOutputItemToolUnionTypeToolSearchOutputItemTool,
			Value: &toolSearchOutputItemTool,
		})
	}

	if len(candidates) == 0 {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ToolSearchOutputItemToolUnion")
	}

	// Pick the best candidate using multi-stage filtering
	best := utils.PickBestUnionCandidate(candidates, data)
	if best == nil {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ToolSearchOutputItemToolUnion")
	}

	// Set the union type and value based on the best candidate
	u.Type = best.Type.(ToolSearchOutputItemToolUnionType)
	switch best.Type {
	case ToolSearchOutputItemToolUnionTypeLocalShellTool:
		u.LocalShellTool = best.Value.(*LocalShellTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeToolSearchOutputItemToolFunction:
		u.ToolSearchOutputItemToolFunction = best.Value.(*ToolSearchOutputItemToolFunction)
		return nil
	case ToolSearchOutputItemToolUnionTypePreviewWebSearchServerTool:
		u.PreviewWebSearchServerTool = best.Value.(*PreviewWebSearchServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypePreview20250311WebSearchServerTool:
		u.Preview20250311WebSearchServerTool = best.Value.(*Preview20250311WebSearchServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeLegacyWebSearchServerTool:
		u.LegacyWebSearchServerTool = best.Value.(*LegacyWebSearchServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeWebSearchServerTool:
		u.WebSearchServerTool = best.Value.(*WebSearchServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeFileSearchServerTool:
		u.FileSearchServerTool = best.Value.(*FileSearchServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeComputerUseServerTool:
		u.ComputerUseServerTool = best.Value.(*ComputerUseServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeCodeInterpreterServerTool:
		u.CodeInterpreterServerTool = best.Value.(*CodeInterpreterServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeMcpServerTool:
		u.McpServerTool = best.Value.(*McpServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeImageGenerationServerTool:
		u.ImageGenerationServerTool = best.Value.(*ImageGenerationServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeShellServerTool:
		u.ShellServerTool = best.Value.(*ShellServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeApplyPatchServerTool:
		u.ApplyPatchServerTool = best.Value.(*ApplyPatchServerTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeCustomTool:
		u.CustomTool = best.Value.(*CustomTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeNamespaceTool:
		u.NamespaceTool = best.Value.(*NamespaceTool)
		return nil
	case ToolSearchOutputItemToolUnionTypeToolSearchOutputItemTool:
		u.ToolSearchOutputItemTool = best.Value.(*ToolSearchOutputItemTool)
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ToolSearchOutputItemToolUnion")
}

func (u ToolSearchOutputItemToolUnion) MarshalJSON() ([]byte, error) {
	if u.LocalShellTool != nil {
		return utils.MarshalJSON(u.LocalShellTool, "", true)
	}

	if u.ToolSearchOutputItemToolFunction != nil {
		return utils.MarshalJSON(u.ToolSearchOutputItemToolFunction, "", true)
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

	if u.ToolSearchOutputItemTool != nil {
		return utils.MarshalJSON(u.ToolSearchOutputItemTool, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "ToolSearchOutputItemToolUnion")
}

type TypeToolSearchOutput string

const (
	TypeToolSearchOutputToolSearchOutput TypeToolSearchOutput = "tool_search_output"
)

func (e TypeToolSearchOutput) ToPointer() *TypeToolSearchOutput {
	return &e
}
func (e *TypeToolSearchOutput) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "tool_search_output":
		*e = TypeToolSearchOutput(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "TypeToolSearchOutput", v)
	}
}

// ToolSearchOutputItem - The tools a client-executed tool search loaded
type ToolSearchOutputItem struct {
	CallID    string                                                        `json:"call_id"`
	Execution ToolSearchOutputItemExecution                                 `json:"execution"`
	ID        optionalnullable.OptionalNullable[string]                     `json:"id,omitzero"`
	Status    optionalnullable.OptionalNullable[ToolSearchOutputItemStatus] `json:"status,omitzero"`
	Tools     []ToolSearchOutputItemToolUnion                               `json:"tools"`
	Type      TypeToolSearchOutput                                          `json:"type"`
}

func (t ToolSearchOutputItem) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(t, "", false)
}

func (t *ToolSearchOutputItem) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &t, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (t *ToolSearchOutputItem) GetCallID() string {
	if t == nil {
		return ""
	}
	return t.CallID
}

func (t *ToolSearchOutputItem) GetExecution() ToolSearchOutputItemExecution {
	if t == nil {
		return ToolSearchOutputItemExecution("")
	}
	return t.Execution
}

func (t *ToolSearchOutputItem) GetID() optionalnullable.OptionalNullable[string] {
	if t == nil {
		return nil
	}
	return t.ID
}

func (t *ToolSearchOutputItem) GetStatus() optionalnullable.OptionalNullable[ToolSearchOutputItemStatus] {
	if t == nil {
		return nil
	}
	return t.Status
}

func (t *ToolSearchOutputItem) GetTools() []ToolSearchOutputItemToolUnion {
	if t == nil {
		return []ToolSearchOutputItemToolUnion{}
	}
	return t.Tools
}

func (t *ToolSearchOutputItem) GetType() TypeToolSearchOutput {
	if t == nil {
		return TypeToolSearchOutput("")
	}
	return t.Type
}

func CreateToolSearchOutputItemToolUnionLocalShellTool(localShellTool LocalShellTool) ToolSearchOutputItemToolUnion {
	return ToolSearchOutputItemToolUnion{
		LocalShellTool: &localShellTool,
		Type:           ToolSearchOutputItemToolUnionTypeLocalShellTool,
	}
}
