package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type StreamEventsResponseOutputItemDoneType string

const (
	StreamEventsResponseOutputItemDoneTypeResponseOutputItemDone StreamEventsResponseOutputItemDoneType = "response.output_item.done"
)

func (e StreamEventsResponseOutputItemDoneType) ToPointer() *StreamEventsResponseOutputItemDoneType {
	return &e
}
func (e *StreamEventsResponseOutputItemDoneType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "response.output_item.done":
		*e = StreamEventsResponseOutputItemDoneType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "StreamEventsResponseOutputItemDoneType", v)
	}
}

// StreamEventsResponseOutputItemDone - Event emitted when an output item is complete
type StreamEventsResponseOutputItemDone struct {
	// An output item from the response
	Item           OutputItems                            `json:"item"`
	OutputIndex    int64                                  `json:"output_index"`
	SequenceNumber int64                                  `json:"sequence_number"`
	Type           StreamEventsResponseOutputItemDoneType `json:"type"`
}

func (s StreamEventsResponseOutputItemDone) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(s, "", false)
}

func (s *StreamEventsResponseOutputItemDone) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &s, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (s *StreamEventsResponseOutputItemDone) GetItem() OutputItems {
	if s == nil {
		return OutputItems{}
	}
	return s.Item
}

func (s *StreamEventsResponseOutputItemDone) GetItemApplyPatchCall() *OutputApplyPatchCallItem {
	return s.GetItem().OutputApplyPatchCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemCodeInterpreterCall() *OutputCodeInterpreterCallItem {
	return s.GetItem().OutputCodeInterpreterCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemComputerCall() *OutputComputerCallItem {
	return s.GetItem().OutputComputerCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemCustomToolCall() *OutputCustomToolCallItem {
	return s.GetItem().OutputCustomToolCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemFileSearchCall() *OutputFileSearchCallItem {
	return s.GetItem().OutputFileSearchCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemFunctionCall() *OutputFunctionCallItem {
	return s.GetItem().OutputFunctionCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemImageGenerationCall() *OutputImageGenerationCallItem {
	return s.GetItem().OutputImageGenerationCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemMcpApprovalRequest() *McpApprovalRequestItem {
	return s.GetItem().McpApprovalRequestItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemMcpCall() *McpCallItem {
	return s.GetItem().McpCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemMcpListTools() *McpListToolsItem {
	return s.GetItem().McpListToolsItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemMessage() *OutputMessageItem {
	return s.GetItem().OutputMessageItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemMelaraWebSearch() *OutputWebSearchServerToolItem {
	return s.GetItem().OutputWebSearchServerToolItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemReasoning() *OutputReasoningItem {
	return s.GetItem().OutputReasoningItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemShellCall() *OutputShellCallItem {
	return s.GetItem().OutputShellCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemShellCallOutput() *OutputShellCallOutputItem {
	return s.GetItem().OutputShellCallOutputItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemToolSearchCall() *OutputToolSearchCallItem {
	return s.GetItem().OutputToolSearchCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetItemWebSearchCall() *OutputWebSearchCallItem {
	return s.GetItem().OutputWebSearchCallItem
}

func (s *StreamEventsResponseOutputItemDone) GetOutputIndex() int64 {
	if s == nil {
		return 0
	}
	return s.OutputIndex
}

func (s *StreamEventsResponseOutputItemDone) GetSequenceNumber() int64 {
	if s == nil {
		return 0
	}
	return s.SequenceNumber
}

func (s *StreamEventsResponseOutputItemDone) GetType() StreamEventsResponseOutputItemDoneType {
	if s == nil {
		return StreamEventsResponseOutputItemDoneType("")
	}
	return s.Type
}
