package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type FusionCallAnalysisInProgressEventType string

const (
	FusionCallAnalysisInProgressEventTypeResponseFusionCallAnalysisInProgress FusionCallAnalysisInProgressEventType = "response.fusion_call.analysis.in_progress"
)

func (e FusionCallAnalysisInProgressEventType) ToPointer() *FusionCallAnalysisInProgressEventType {
	return &e
}
func (e *FusionCallAnalysisInProgressEventType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "response.fusion_call.analysis.in_progress":
		*e = FusionCallAnalysisInProgressEventType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "FusionCallAnalysisInProgressEventType", v)
	}
}

// FusionCallAnalysisInProgressEvent - Emitted when the fusion analyst starts producing the structured analysis.
type FusionCallAnalysisInProgressEvent struct {
	// Slug of the model producing the structured analysis.
	AnalystModel string `json:"analyst_model"`
	ItemID       string `json:"item_id"`
	// Deprecated: Use analyst_model, which always carries the same value.
	// This alias is kept for existing consumers and will be removed.
	JudgeModel     string                                `json:"judge_model"`
	OutputIndex    int64                                 `json:"output_index"`
	SequenceNumber int64                                 `json:"sequence_number"`
	Type           FusionCallAnalysisInProgressEventType `json:"type"`
}

func (f FusionCallAnalysisInProgressEvent) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(f, "", false)
}

func (f *FusionCallAnalysisInProgressEvent) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &f, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (f *FusionCallAnalysisInProgressEvent) GetAnalystModel() string {
	if f == nil {
		return ""
	}
	return f.AnalystModel
}

func (f *FusionCallAnalysisInProgressEvent) GetItemID() string {
	if f == nil {
		return ""
	}
	return f.ItemID
}

func (f *FusionCallAnalysisInProgressEvent) GetJudgeModel() string {
	if f == nil {
		return ""
	}
	return f.JudgeModel
}

func (f *FusionCallAnalysisInProgressEvent) GetOutputIndex() int64 {
	if f == nil {
		return 0
	}
	return f.OutputIndex
}

func (f *FusionCallAnalysisInProgressEvent) GetSequenceNumber() int64 {
	if f == nil {
		return 0
	}
	return f.SequenceNumber
}

func (f *FusionCallAnalysisInProgressEvent) GetType() FusionCallAnalysisInProgressEventType {
	if f == nil {
		return FusionCallAnalysisInProgressEventType("")
	}
	return f.Type
}
