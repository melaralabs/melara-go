package components

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type OutputItemsType string

const (
	OutputItemsTypeApplyPatchCall                 OutputItemsType = "apply_patch_call"
	OutputItemsTypeCodeInterpreterCall            OutputItemsType = "code_interpreter_call"
	OutputItemsTypeCompaction                     OutputItemsType = "compaction"
	OutputItemsTypeComputerCall                   OutputItemsType = "computer_call"
	OutputItemsTypeCustomToolCall                 OutputItemsType = "custom_tool_call"
	OutputItemsTypeFileSearchCall                 OutputItemsType = "file_search_call"
	OutputItemsTypeFunctionCall                   OutputItemsType = "function_call"
	OutputItemsTypeImageGenerationCall            OutputItemsType = "image_generation_call"
	OutputItemsTypeMcpApprovalRequest             OutputItemsType = "mcp_approval_request"
	OutputItemsTypeMcpCall                        OutputItemsType = "mcp_call"
	OutputItemsTypeMcpListTools                   OutputItemsType = "mcp_list_tools"
	OutputItemsTypeMessage                        OutputItemsType = "message"
	OutputItemsTypeMelaraAdvisor                  OutputItemsType = "melara:advisor"
	OutputItemsTypeMelaraApplyPatch               OutputItemsType = "melara:apply_patch"
	OutputItemsTypeMelaraArmorBlocked             OutputItemsType = "melara:armor_blocked"
	OutputItemsTypeMelaraBash                     OutputItemsType = "melara:bash"
	OutputItemsTypeMelaraBrowserUse               OutputItemsType = "melara:browser_use"
	OutputItemsTypeMelaraCodeInterpreter          OutputItemsType = "melara:code_interpreter"
	OutputItemsTypeMelaraDatetime                 OutputItemsType = "melara:datetime"
	OutputItemsTypeMelaraExperimentalSearchModels OutputItemsType = "melara:experimental__search_models"
	OutputItemsTypeMelaraFileSearch               OutputItemsType = "melara:file_search"
	OutputItemsTypeMelaraFiles                    OutputItemsType = "melara:files"
	OutputItemsTypeMelaraFusion                   OutputItemsType = "melara:fusion"
	OutputItemsTypeMelaraImageGeneration          OutputItemsType = "melara:image_generation"
	OutputItemsTypeMelaraMemory                   OutputItemsType = "melara:memory"
	OutputItemsTypeMelaraShell                    OutputItemsType = "melara:shell"
	OutputItemsTypeMelaraSubagent                 OutputItemsType = "melara:subagent"
	OutputItemsTypeMelaraTextEditor               OutputItemsType = "melara:text_editor"
	OutputItemsTypeMelaraToolSearch               OutputItemsType = "melara:tool_search"
	OutputItemsTypeMelaraWebFetch                 OutputItemsType = "melara:web_fetch"
	OutputItemsTypeMelaraWebSearch                OutputItemsType = "melara:web_search"
	OutputItemsTypeReasoning                      OutputItemsType = "reasoning"
	OutputItemsTypeShellCall                      OutputItemsType = "shell_call"
	OutputItemsTypeShellCallOutput                OutputItemsType = "shell_call_output"
	OutputItemsTypeToolSearchCall                 OutputItemsType = "tool_search_call"
	OutputItemsTypeWebSearchCall                  OutputItemsType = "web_search_call"
	OutputItemsTypeUnknown                        OutputItemsType = "UNKNOWN"
)

// OutputItems - An output item from the response
type OutputItems struct {
	OutputMessageItem             *OutputMessageItem             `queryParam:"inline" union:"member"`
	OutputReasoningItem           *OutputReasoningItem           `queryParam:"inline" union:"member"`
	OutputFunctionCallItem        *OutputFunctionCallItem        `queryParam:"inline" union:"member"`
	OutputWebSearchCallItem       *OutputWebSearchCallItem       `queryParam:"inline" union:"member"`
	OutputFileSearchCallItem      *OutputFileSearchCallItem      `queryParam:"inline" union:"member"`
	OutputImageGenerationCallItem *OutputImageGenerationCallItem `queryParam:"inline" union:"member"`
	OutputCodeInterpreterCallItem *OutputCodeInterpreterCallItem `queryParam:"inline" union:"member"`
	OutputComputerCallItem        *OutputComputerCallItem        `queryParam:"inline" union:"member"`
	OutputWebSearchServerToolItem *OutputWebSearchServerToolItem `queryParam:"inline" union:"member"`
	OutputApplyPatchCallItem      *OutputApplyPatchCallItem      `queryParam:"inline" union:"member"`
	OutputShellCallItem           *OutputShellCallItem           `queryParam:"inline" union:"member"`
	OutputShellCallOutputItem     *OutputShellCallOutputItem     `queryParam:"inline" union:"member"`
	McpListToolsItem              *McpListToolsItem              `queryParam:"inline" union:"member"`
	McpCallItem                   *McpCallItem                   `queryParam:"inline" union:"member"`
	McpApprovalRequestItem        *McpApprovalRequestItem        `queryParam:"inline" union:"member"`
	OutputCustomToolCallItem      *OutputCustomToolCallItem      `queryParam:"inline" union:"member"`
	OutputToolSearchCallItem      *OutputToolSearchCallItem      `queryParam:"inline" union:"member"`
	UnknownRaw                    json.RawMessage                `json:"-" union:"unknown"`

	Type OutputItemsType
}

func CreateOutputItemsApplyPatchCall(applyPatchCall OutputApplyPatchCallItem) OutputItems {
	typ := OutputItemsTypeApplyPatchCall

	typStr := OutputApplyPatchCallItemType(typ)
	applyPatchCall.Type = typStr

	return OutputItems{
		OutputApplyPatchCallItem: &applyPatchCall,
		Type:                     typ,
	}
}

func CreateOutputItemsCodeInterpreterCall(codeInterpreterCall OutputCodeInterpreterCallItem) OutputItems {
	typ := OutputItemsTypeCodeInterpreterCall

	typStr := OutputCodeInterpreterCallItemType(typ)
	codeInterpreterCall.Type = typStr

	return OutputItems{
		OutputCodeInterpreterCallItem: &codeInterpreterCall,
		Type:                          typ,
	}
}

func CreateOutputItemsComputerCall(computerCall OutputComputerCallItem) OutputItems {
	typ := OutputItemsTypeComputerCall

	typStr := OutputComputerCallItemType(typ)
	computerCall.Type = typStr

	return OutputItems{
		OutputComputerCallItem: &computerCall,
		Type:                   typ,
	}
}

func CreateOutputItemsCustomToolCall(customToolCall OutputCustomToolCallItem) OutputItems {
	typ := OutputItemsTypeCustomToolCall

	typStr := OutputCustomToolCallItemType(typ)
	customToolCall.Type = typStr

	return OutputItems{
		OutputCustomToolCallItem: &customToolCall,
		Type:                     typ,
	}
}

func CreateOutputItemsFileSearchCall(fileSearchCall OutputFileSearchCallItem) OutputItems {
	typ := OutputItemsTypeFileSearchCall

	typStr := OutputFileSearchCallItemType(typ)
	fileSearchCall.Type = typStr

	return OutputItems{
		OutputFileSearchCallItem: &fileSearchCall,
		Type:                     typ,
	}
}

func CreateOutputItemsFunctionCall(functionCall OutputFunctionCallItem) OutputItems {
	typ := OutputItemsTypeFunctionCall

	typStr := OutputFunctionCallItemType(typ)
	functionCall.Type = typStr

	return OutputItems{
		OutputFunctionCallItem: &functionCall,
		Type:                   typ,
	}
}

func CreateOutputItemsImageGenerationCall(imageGenerationCall OutputImageGenerationCallItem) OutputItems {
	typ := OutputItemsTypeImageGenerationCall

	typStr := OutputImageGenerationCallItemType(typ)
	imageGenerationCall.Type = typStr

	return OutputItems{
		OutputImageGenerationCallItem: &imageGenerationCall,
		Type:                          typ,
	}
}

func CreateOutputItemsMcpApprovalRequest(mcpApprovalRequest McpApprovalRequestItem) OutputItems {
	typ := OutputItemsTypeMcpApprovalRequest

	typStr := McpApprovalRequestItemType(typ)
	mcpApprovalRequest.Type = typStr

	return OutputItems{
		McpApprovalRequestItem: &mcpApprovalRequest,
		Type:                   typ,
	}
}

func CreateOutputItemsMcpCall(mcpCall McpCallItem) OutputItems {
	typ := OutputItemsTypeMcpCall

	typStr := McpCallItemType(typ)
	mcpCall.Type = typStr

	return OutputItems{
		McpCallItem: &mcpCall,
		Type:        typ,
	}
}

func CreateOutputItemsMcpListTools(mcpListTools McpListToolsItem) OutputItems {
	typ := OutputItemsTypeMcpListTools

	typStr := McpListToolsItemType(typ)
	mcpListTools.Type = typStr

	return OutputItems{
		McpListToolsItem: &mcpListTools,
		Type:             typ,
	}
}

func CreateOutputItemsMessage(message OutputMessageItem) OutputItems {
	typ := OutputItemsTypeMessage

	typStr := OutputMessageItemType(typ)
	message.Type = typStr

	return OutputItems{
		OutputMessageItem: &message,
		Type:              typ,
	}
}

func CreateOutputItemsMelaraWebSearch(melaraWebSearch OutputWebSearchServerToolItem) OutputItems {
	typ := OutputItemsTypeMelaraWebSearch

	typStr := OutputWebSearchServerToolItemTypeMelaraWebSearch(typ)
	melaraWebSearch.Type = typStr

	return OutputItems{
		OutputWebSearchServerToolItem: &melaraWebSearch,
		Type:                          typ,
	}
}

func CreateOutputItemsReasoning(reasoning OutputReasoningItem) OutputItems {
	typ := OutputItemsTypeReasoning

	typStr := OutputReasoningItemType(typ)
	reasoning.Type = typStr

	return OutputItems{
		OutputReasoningItem: &reasoning,
		Type:                typ,
	}
}

func CreateOutputItemsShellCall(shellCall OutputShellCallItem) OutputItems {
	typ := OutputItemsTypeShellCall

	typStr := OutputShellCallItemType(typ)
	shellCall.Type = typStr

	return OutputItems{
		OutputShellCallItem: &shellCall,
		Type:                typ,
	}
}

func CreateOutputItemsShellCallOutput(shellCallOutput OutputShellCallOutputItem) OutputItems {
	typ := OutputItemsTypeShellCallOutput

	typStr := OutputShellCallOutputItemTypeShellCallOutput(typ)
	shellCallOutput.Type = typStr

	return OutputItems{
		OutputShellCallOutputItem: &shellCallOutput,
		Type:                      typ,
	}
}

func CreateOutputItemsToolSearchCall(toolSearchCall OutputToolSearchCallItem) OutputItems {
	typ := OutputItemsTypeToolSearchCall

	typStr := OutputToolSearchCallItemType(typ)
	toolSearchCall.Type = typStr

	return OutputItems{
		OutputToolSearchCallItem: &toolSearchCall,
		Type:                     typ,
	}
}

func CreateOutputItemsWebSearchCall(webSearchCall OutputWebSearchCallItem) OutputItems {
	typ := OutputItemsTypeWebSearchCall

	typStr := OutputWebSearchCallItemTypeWebSearchCall(typ)
	webSearchCall.Type = typStr

	return OutputItems{
		OutputWebSearchCallItem: &webSearchCall,
		Type:                    typ,
	}
}

func CreateOutputItemsUnknown(raw json.RawMessage) OutputItems {
	return OutputItems{
		UnknownRaw: raw,
		Type:       OutputItemsTypeUnknown,
	}
}

func (u OutputItems) GetUnknownRaw() json.RawMessage {
	return u.UnknownRaw
}

func (u OutputItems) IsUnknown() bool {
	return u.Type == OutputItemsTypeUnknown
}

func (u *OutputItems) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = OutputItems{}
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
		var syntaxErr *json.SyntaxError
		if errors.As(err, &syntaxErr) {
			return fmt.Errorf(locales.CouldNotUnmarshalDiscriminator, err)
		}
		u.UnknownRaw = json.RawMessage(data)
		u.Type = OutputItemsTypeUnknown
		return nil
	}
	if dis == nil {
		u.UnknownRaw = json.RawMessage(data)
		u.Type = OutputItemsTypeUnknown
		return nil
	}

	switch dis.Type {
	case "apply_patch_call":
		outputApplyPatchCallItem := new(OutputApplyPatchCallItem)
		if err := utils.UnmarshalJSON(data, &outputApplyPatchCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == apply_patch_call", "OutputApplyPatchCallItem", "OutputItems", err)
		}

		u.OutputApplyPatchCallItem = outputApplyPatchCallItem
		u.Type = OutputItemsTypeApplyPatchCall
		return nil
	case "code_interpreter_call":
		outputCodeInterpreterCallItem := new(OutputCodeInterpreterCallItem)
		if err := utils.UnmarshalJSON(data, &outputCodeInterpreterCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == code_interpreter_call", "OutputCodeInterpreterCallItem", "OutputItems", err)
		}

		u.OutputCodeInterpreterCallItem = outputCodeInterpreterCallItem
		u.Type = OutputItemsTypeCodeInterpreterCall
		return nil
	case "computer_call":
		outputComputerCallItem := new(OutputComputerCallItem)
		if err := utils.UnmarshalJSON(data, &outputComputerCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == computer_call", "OutputComputerCallItem", "OutputItems", err)
		}

		u.OutputComputerCallItem = outputComputerCallItem
		u.Type = OutputItemsTypeComputerCall
		return nil
	case "custom_tool_call":
		outputCustomToolCallItem := new(OutputCustomToolCallItem)
		if err := utils.UnmarshalJSON(data, &outputCustomToolCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == custom_tool_call", "OutputCustomToolCallItem", "OutputItems", err)
		}

		u.OutputCustomToolCallItem = outputCustomToolCallItem
		u.Type = OutputItemsTypeCustomToolCall
		return nil
	case "file_search_call":
		outputFileSearchCallItem := new(OutputFileSearchCallItem)
		if err := utils.UnmarshalJSON(data, &outputFileSearchCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == file_search_call", "OutputFileSearchCallItem", "OutputItems", err)
		}

		u.OutputFileSearchCallItem = outputFileSearchCallItem
		u.Type = OutputItemsTypeFileSearchCall
		return nil
	case "function_call":
		outputFunctionCallItem := new(OutputFunctionCallItem)
		if err := utils.UnmarshalJSON(data, &outputFunctionCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == function_call", "OutputFunctionCallItem", "OutputItems", err)
		}

		u.OutputFunctionCallItem = outputFunctionCallItem
		u.Type = OutputItemsTypeFunctionCall
		return nil
	case "image_generation_call":
		outputImageGenerationCallItem := new(OutputImageGenerationCallItem)
		if err := utils.UnmarshalJSON(data, &outputImageGenerationCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == image_generation_call", "OutputImageGenerationCallItem", "OutputItems", err)
		}

		u.OutputImageGenerationCallItem = outputImageGenerationCallItem
		u.Type = OutputItemsTypeImageGenerationCall
		return nil
	case "mcp_approval_request":
		mcpApprovalRequestItem := new(McpApprovalRequestItem)
		if err := utils.UnmarshalJSON(data, &mcpApprovalRequestItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == mcp_approval_request", "McpApprovalRequestItem", "OutputItems", err)
		}

		u.McpApprovalRequestItem = mcpApprovalRequestItem
		u.Type = OutputItemsTypeMcpApprovalRequest
		return nil
	case "mcp_call":
		mcpCallItem := new(McpCallItem)
		if err := utils.UnmarshalJSON(data, &mcpCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == mcp_call", "McpCallItem", "OutputItems", err)
		}

		u.McpCallItem = mcpCallItem
		u.Type = OutputItemsTypeMcpCall
		return nil
	case "mcp_list_tools":
		mcpListToolsItem := new(McpListToolsItem)
		if err := utils.UnmarshalJSON(data, &mcpListToolsItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == mcp_list_tools", "McpListToolsItem", "OutputItems", err)
		}

		u.McpListToolsItem = mcpListToolsItem
		u.Type = OutputItemsTypeMcpListTools
		return nil
	case "message":
		outputMessageItem := new(OutputMessageItem)
		if err := utils.UnmarshalJSON(data, &outputMessageItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == message", "OutputMessageItem", "OutputItems", err)
		}

		u.OutputMessageItem = outputMessageItem
		u.Type = OutputItemsTypeMessage
		return nil
	case "melara:web_search":
		outputWebSearchServerToolItem := new(OutputWebSearchServerToolItem)
		if err := utils.UnmarshalJSON(data, &outputWebSearchServerToolItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == melara:web_search", "OutputWebSearchServerToolItem", "OutputItems", err)
		}

		u.OutputWebSearchServerToolItem = outputWebSearchServerToolItem
		u.Type = OutputItemsTypeMelaraWebSearch
		return nil
	case "reasoning":
		outputReasoningItem := new(OutputReasoningItem)
		if err := utils.UnmarshalJSON(data, &outputReasoningItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == reasoning", "OutputReasoningItem", "OutputItems", err)
		}

		u.OutputReasoningItem = outputReasoningItem
		u.Type = OutputItemsTypeReasoning
		return nil
	case "shell_call":
		outputShellCallItem := new(OutputShellCallItem)
		if err := utils.UnmarshalJSON(data, &outputShellCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == shell_call", "OutputShellCallItem", "OutputItems", err)
		}

		u.OutputShellCallItem = outputShellCallItem
		u.Type = OutputItemsTypeShellCall
		return nil
	case "shell_call_output":
		outputShellCallOutputItem := new(OutputShellCallOutputItem)
		if err := utils.UnmarshalJSON(data, &outputShellCallOutputItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == shell_call_output", "OutputShellCallOutputItem", "OutputItems", err)
		}

		u.OutputShellCallOutputItem = outputShellCallOutputItem
		u.Type = OutputItemsTypeShellCallOutput
		return nil
	case "tool_search_call":
		outputToolSearchCallItem := new(OutputToolSearchCallItem)
		if err := utils.UnmarshalJSON(data, &outputToolSearchCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == tool_search_call", "OutputToolSearchCallItem", "OutputItems", err)
		}

		u.OutputToolSearchCallItem = outputToolSearchCallItem
		u.Type = OutputItemsTypeToolSearchCall
		return nil
	case "web_search_call":
		outputWebSearchCallItem := new(OutputWebSearchCallItem)
		if err := utils.UnmarshalJSON(data, &outputWebSearchCallItem, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == web_search_call", "OutputWebSearchCallItem", "OutputItems", err)
		}

		u.OutputWebSearchCallItem = outputWebSearchCallItem
		u.Type = OutputItemsTypeWebSearchCall
		return nil
	default:
		u.UnknownRaw = json.RawMessage(data)
		u.Type = OutputItemsTypeUnknown
		return nil
	}

}

func (u OutputItems) MarshalJSON() ([]byte, error) {
	if u.OutputMessageItem != nil {
		return utils.MarshalJSON(u.OutputMessageItem, "", true)
	}

	if u.OutputReasoningItem != nil {
		return utils.MarshalJSON(u.OutputReasoningItem, "", true)
	}

	if u.OutputFunctionCallItem != nil {
		return utils.MarshalJSON(u.OutputFunctionCallItem, "", true)
	}

	if u.OutputWebSearchCallItem != nil {
		return utils.MarshalJSON(u.OutputWebSearchCallItem, "", true)
	}

	if u.OutputFileSearchCallItem != nil {
		return utils.MarshalJSON(u.OutputFileSearchCallItem, "", true)
	}

	if u.OutputImageGenerationCallItem != nil {
		return utils.MarshalJSON(u.OutputImageGenerationCallItem, "", true)
	}

	if u.OutputCodeInterpreterCallItem != nil {
		return utils.MarshalJSON(u.OutputCodeInterpreterCallItem, "", true)
	}

	if u.OutputComputerCallItem != nil {
		return utils.MarshalJSON(u.OutputComputerCallItem, "", true)
	}

	if u.OutputWebSearchServerToolItem != nil {
		return utils.MarshalJSON(u.OutputWebSearchServerToolItem, "", true)
	}

	if u.OutputApplyPatchCallItem != nil {
		return utils.MarshalJSON(u.OutputApplyPatchCallItem, "", true)
	}

	if u.OutputShellCallItem != nil {
		return utils.MarshalJSON(u.OutputShellCallItem, "", true)
	}

	if u.OutputShellCallOutputItem != nil {
		return utils.MarshalJSON(u.OutputShellCallOutputItem, "", true)
	}

	if u.McpListToolsItem != nil {
		return utils.MarshalJSON(u.McpListToolsItem, "", true)
	}

	if u.McpCallItem != nil {
		return utils.MarshalJSON(u.McpCallItem, "", true)
	}

	if u.McpApprovalRequestItem != nil {
		return utils.MarshalJSON(u.McpApprovalRequestItem, "", true)
	}

	if u.OutputCustomToolCallItem != nil {
		return utils.MarshalJSON(u.OutputCustomToolCallItem, "", true)
	}

	if u.OutputToolSearchCallItem != nil {
		return utils.MarshalJSON(u.OutputToolSearchCallItem, "", true)
	}

	if u.UnknownRaw != nil {
		return json.RawMessage(u.UnknownRaw), nil
	}
	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "OutputItems")
}
