package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type ReasoningDeltaEventType string

const (
	ReasoningDeltaEventTypeResponseReasoningTextDelta ReasoningDeltaEventType = "response.reasoning_text.delta"
)

func (e ReasoningDeltaEventType) ToPointer() *ReasoningDeltaEventType {
	return &e
}
func (e *ReasoningDeltaEventType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "response.reasoning_text.delta":
		*e = ReasoningDeltaEventType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "ReasoningDeltaEventType", v)
	}
}

// ReasoningDeltaEvent - Event emitted when reasoning text delta is streamed
type ReasoningDeltaEvent struct {
	ContentIndex   int64                   `json:"content_index"`
	Delta          string                  `json:"delta"`
	ItemID         string                  `json:"item_id"`
	OutputIndex    int64                   `json:"output_index"`
	SequenceNumber int64                   `json:"sequence_number"`
	Type           ReasoningDeltaEventType `json:"type"`
}

func (r ReasoningDeltaEvent) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(r, "", false)
}

func (r *ReasoningDeltaEvent) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &r, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (r *ReasoningDeltaEvent) GetContentIndex() int64 {
	if r == nil {
		return 0
	}
	return r.ContentIndex
}

func (r *ReasoningDeltaEvent) GetDelta() string {
	if r == nil {
		return ""
	}
	return r.Delta
}

func (r *ReasoningDeltaEvent) GetItemID() string {
	if r == nil {
		return ""
	}
	return r.ItemID
}

func (r *ReasoningDeltaEvent) GetOutputIndex() int64 {
	if r == nil {
		return 0
	}
	return r.OutputIndex
}

func (r *ReasoningDeltaEvent) GetSequenceNumber() int64 {
	if r == nil {
		return 0
	}
	return r.SequenceNumber
}

func (r *ReasoningDeltaEvent) GetType() ReasoningDeltaEventType {
	if r == nil {
		return ReasoningDeltaEventType("")
	}
	return r.Type
}
