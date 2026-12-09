package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type StreamEventsResponseOutputItemAddedType string

const (
	StreamEventsResponseOutputItemAddedTypeResponseOutputItemAdded StreamEventsResponseOutputItemAddedType = "response.output_item.added"
)

func (e StreamEventsResponseOutputItemAddedType) ToPointer() *StreamEventsResponseOutputItemAddedType {
	return &e
}
func (e *StreamEventsResponseOutputItemAddedType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "response.output_item.added":
		*e = StreamEventsResponseOutputItemAddedType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "StreamEventsResponseOutputItemAddedType", v)
	}
}

// StreamEventsResponseOutputItemAdded - Event emitted when a new output item is added to the response
type StreamEventsResponseOutputItemAdded struct {
	// An output item from the response
	Item           OutputItems                             `json:"item"`
	OutputIndex    int64                                   `json:"output_index"`
	SequenceNumber int64                                   `json:"sequence_number"`
	Type           StreamEventsResponseOutputItemAddedType `json:"type"`
}

func (s StreamEventsResponseOutputItemAdded) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(s, "", false)
}

func (s *StreamEventsResponseOutputItemAdded) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &s, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (s *StreamEventsResponseOutputItemAdded) GetItem() OutputItems {
	if s == nil {
		return OutputItems{}
	}
	return s.Item
}

func (s *StreamEventsResponseOutputItemAdded) GetItemApplyPatchCall() *OutputApplyPatchCallItem {
	return s.GetItem().OutputApplyPatchCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemCodeInterpreterCall() *OutputCodeInterpreterCallItem {
	return s.GetItem().OutputCodeInterpreterCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemComputerCall() *OutputComputerCallItem {
	return s.GetItem().OutputComputerCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemCustomToolCall() *OutputCustomToolCallItem {
	return s.GetItem().OutputCustomToolCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemFileSearchCall() *OutputFileSearchCallItem {
	return s.GetItem().OutputFileSearchCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemFunctionCall() *OutputFunctionCallItem {
	return s.GetItem().OutputFunctionCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemImageGenerationCall() *OutputImageGenerationCallItem {
	return s.GetItem().OutputImageGenerationCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemMcpApprovalRequest() *McpApprovalRequestItem {
	return s.GetItem().McpApprovalRequestItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemMcpCall() *McpCallItem {
	return s.GetItem().McpCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemMcpListTools() *McpListToolsItem {
	return s.GetItem().McpListToolsItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemMessage() *OutputMessageItem {
	return s.GetItem().OutputMessageItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemMelaraWebSearch() *OutputWebSearchServerToolItem {
	return s.GetItem().OutputWebSearchServerToolItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemReasoning() *OutputReasoningItem {
	return s.GetItem().OutputReasoningItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemShellCall() *OutputShellCallItem {
	return s.GetItem().OutputShellCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemShellCallOutput() *OutputShellCallOutputItem {
	return s.GetItem().OutputShellCallOutputItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemToolSearchCall() *OutputToolSearchCallItem {
	return s.GetItem().OutputToolSearchCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetItemWebSearchCall() *OutputWebSearchCallItem {
	return s.GetItem().OutputWebSearchCallItem
}

func (s *StreamEventsResponseOutputItemAdded) GetOutputIndex() int64 {
	if s == nil {
		return 0
	}
	return s.OutputIndex
}

func (s *StreamEventsResponseOutputItemAdded) GetSequenceNumber() int64 {
	if s == nil {
		return 0
	}
	return s.SequenceNumber
}

func (s *StreamEventsResponseOutputItemAdded) GetType() StreamEventsResponseOutputItemAddedType {
	if s == nil {
		return StreamEventsResponseOutputItemAddedType("")
	}
	return s.Type
}
