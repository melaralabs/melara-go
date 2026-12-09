package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type LegacyChatContentVideoType string

const (
	LegacyChatContentVideoTypeInputVideo LegacyChatContentVideoType = "input_video"
)

func (e LegacyChatContentVideoType) ToPointer() *LegacyChatContentVideoType {
	return &e
}
func (e *LegacyChatContentVideoType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "input_video":
		*e = LegacyChatContentVideoType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "LegacyChatContentVideoType", v)
	}
}

// Deprecated: LegacyChatContentVideo is the legacy video input content part.
// It will be removed in a future release.
type LegacyChatContentVideo struct {
	Type LegacyChatContentVideoType `json:"type"`
	// Video input object
	VideoURL LegacyChatContentVideoInput `json:"video_url"`
}

func (l LegacyChatContentVideo) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(l, "", false)
}

func (l *LegacyChatContentVideo) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &l, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (l *LegacyChatContentVideo) GetType() LegacyChatContentVideoType {
	if l == nil {
		return LegacyChatContentVideoType("")
	}
	return l.Type
}

func (l *LegacyChatContentVideo) GetVideoURL() LegacyChatContentVideoInput {
	if l == nil {
		return LegacyChatContentVideoInput{}
	}
	return l.VideoURL
}
