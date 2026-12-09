package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type SpeechInputReferenceType string

const (
	SpeechInputReferenceTypeImageURL   SpeechInputReferenceType = "image_url"
	SpeechInputReferenceTypeInputAudio SpeechInputReferenceType = "input_audio"
	SpeechInputReferenceTypeText       SpeechInputReferenceType = "text"
)

// SpeechInputReference - Reference content part for stateless voice cloning or voice design
type SpeechInputReference struct {
	SpeechInputReferenceAudio *SpeechInputReferenceAudio `queryParam:"inline" union:"member"`
	SpeechInputReferenceText  *SpeechInputReferenceText  `queryParam:"inline" union:"member"`
	SpeechInputReferenceImage *SpeechInputReferenceImage `queryParam:"inline" union:"member"`

	Type SpeechInputReferenceType
}

func CreateSpeechInputReferenceImageURL(imageURL SpeechInputReferenceImage) SpeechInputReference {
	typ := SpeechInputReferenceTypeImageURL

	typStr := SpeechInputReferenceImageType(typ)
	imageURL.Type = typStr

	return SpeechInputReference{
		SpeechInputReferenceImage: &imageURL,
		Type:                      typ,
	}
}

func CreateSpeechInputReferenceInputAudio(inputAudio SpeechInputReferenceAudio) SpeechInputReference {
	typ := SpeechInputReferenceTypeInputAudio

	typStr := SpeechInputReferenceAudioType(typ)
	inputAudio.Type = typStr

	return SpeechInputReference{
		SpeechInputReferenceAudio: &inputAudio,
		Type:                      typ,
	}
}

func CreateSpeechInputReferenceText(text SpeechInputReferenceText) SpeechInputReference {
	typ := SpeechInputReferenceTypeText

	typStr := SpeechInputReferenceTextType(typ)
	text.Type = typStr

	return SpeechInputReference{
		SpeechInputReferenceText: &text,
		Type:                     typ,
	}
}

func (u *SpeechInputReference) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = SpeechInputReference{}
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
		return fmt.Errorf(locales.CouldNotUnmarshalDiscriminator, err)
	}

	switch dis.Type {
	case "image_url":
		speechInputReferenceImage := new(SpeechInputReferenceImage)
		if err := utils.UnmarshalJSON(data, &speechInputReferenceImage, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == image_url", "SpeechInputReferenceImage", "SpeechInputReference", err)
		}

		u.SpeechInputReferenceImage = speechInputReferenceImage
		u.Type = SpeechInputReferenceTypeImageURL
		return nil
	case "input_audio":
		speechInputReferenceAudio := new(SpeechInputReferenceAudio)
		if err := utils.UnmarshalJSON(data, &speechInputReferenceAudio, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == input_audio", "SpeechInputReferenceAudio", "SpeechInputReference", err)
		}

		u.SpeechInputReferenceAudio = speechInputReferenceAudio
		u.Type = SpeechInputReferenceTypeInputAudio
		return nil
	case "text":
		speechInputReferenceText := new(SpeechInputReferenceText)
		if err := utils.UnmarshalJSON(data, &speechInputReferenceText, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == text", "SpeechInputReferenceText", "SpeechInputReference", err)
		}

		u.SpeechInputReferenceText = speechInputReferenceText
		u.Type = SpeechInputReferenceTypeText
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "SpeechInputReference")
}

func (u SpeechInputReference) MarshalJSON() ([]byte, error) {
	if u.SpeechInputReferenceAudio != nil {
		return utils.MarshalJSON(u.SpeechInputReferenceAudio, "", true)
	}

	if u.SpeechInputReferenceText != nil {
		return utils.MarshalJSON(u.SpeechInputReferenceText, "", true)
	}

	if u.SpeechInputReferenceImage != nil {
		return utils.MarshalJSON(u.SpeechInputReferenceImage, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "SpeechInputReference")
}
