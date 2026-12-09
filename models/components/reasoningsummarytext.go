package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type ReasoningSummaryTextType string

const (
	ReasoningSummaryTextTypeSummaryText ReasoningSummaryTextType = "summary_text"
)

func (e ReasoningSummaryTextType) ToPointer() *ReasoningSummaryTextType {
	return &e
}
func (e *ReasoningSummaryTextType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "summary_text":
		*e = ReasoningSummaryTextType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "ReasoningSummaryTextType", v)
	}
}

type ReasoningSummaryText struct {
	Text string                   `json:"text"`
	Type ReasoningSummaryTextType `json:"type"`
}

func (r ReasoningSummaryText) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(r, "", false)
}

func (r *ReasoningSummaryText) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &r, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (r *ReasoningSummaryText) GetText() string {
	if r == nil {
		return ""
	}
	return r.Text
}

func (r *ReasoningSummaryText) GetType() ReasoningSummaryTextType {
	if r == nil {
		return ReasoningSummaryTextType("")
	}
	return r.Type
}
