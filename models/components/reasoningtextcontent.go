package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type ReasoningTextContentType string

const (
	ReasoningTextContentTypeReasoningText ReasoningTextContentType = "reasoning_text"
)

func (e ReasoningTextContentType) ToPointer() *ReasoningTextContentType {
	return &e
}
func (e *ReasoningTextContentType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "reasoning_text":
		*e = ReasoningTextContentType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "ReasoningTextContentType", v)
	}
}

type ReasoningTextContent struct {
	Text string                   `json:"text"`
	Type ReasoningTextContentType `json:"type"`
}

func (r ReasoningTextContent) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(r, "", false)
}

func (r *ReasoningTextContent) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &r, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (r *ReasoningTextContent) GetText() string {
	if r == nil {
		return ""
	}
	return r.Text
}

func (r *ReasoningTextContent) GetType() ReasoningTextContentType {
	if r == nil {
		return ReasoningTextContentType("")
	}
	return r.Type
}
