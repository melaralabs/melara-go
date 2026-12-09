package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type SpeechInputReferenceTextType string

const (
	SpeechInputReferenceTextTypeText SpeechInputReferenceTextType = "text"
)

func (e SpeechInputReferenceTextType) ToPointer() *SpeechInputReferenceTextType {
	return &e
}
func (e *SpeechInputReferenceTextType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "text":
		*e = SpeechInputReferenceTextType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "SpeechInputReferenceTextType", v)
	}
}

// SpeechInputReferenceText - Transcript of an `input_audio` part
type SpeechInputReferenceText struct {
	// Transcript of an `input_audio` part. With a single clip it may appear before or after the clip; with multiple clips it must immediately follow the clip it transcribes.
	Text string                       `json:"text"`
	Type SpeechInputReferenceTextType `json:"type"`
}

func (s SpeechInputReferenceText) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(s, "", false)
}

func (s *SpeechInputReferenceText) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &s, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (s *SpeechInputReferenceText) GetText() string {
	if s == nil {
		return ""
	}
	return s.Text
}

func (s *SpeechInputReferenceText) GetType() SpeechInputReferenceTextType {
	if s == nil {
		return SpeechInputReferenceTextType("")
	}
	return s.Type
}
