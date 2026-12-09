package components

import (
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type SpeechInputType string

const (
	SpeechInputTypeStr               SpeechInputType = "str"
	SpeechInputTypeArrayOfSpeechTurn SpeechInputType = "arrayOfSpeechTurn"
)

// SpeechInput - Text to synthesize, or a list of turns for multi-speaker input. Each turn has its own text, voice, and instructions. Multi-speaker input is supported by Gemini TTS models, by Fish Audio models other than S1, and by Speechify dialogue models.
type SpeechInput struct {
	Str               *string      `queryParam:"inline" union:"member"`
	ArrayOfSpeechTurn []SpeechTurn `queryParam:"inline" union:"member"`

	Type SpeechInputType
}

func CreateSpeechInputStr(str string) SpeechInput {
	typ := SpeechInputTypeStr

	return SpeechInput{
		Str:  &str,
		Type: typ,
	}
}

func CreateSpeechInputArrayOfSpeechTurn(arrayOfSpeechTurn []SpeechTurn) SpeechInput {
	typ := SpeechInputTypeArrayOfSpeechTurn

	return SpeechInput{
		ArrayOfSpeechTurn: arrayOfSpeechTurn,
		Type:              typ,
	}
}

func (u *SpeechInput) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = SpeechInput{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	var candidates []utils.UnionCandidate

	// Collect all valid candidates
	var str string = ""
	if err := utils.UnmarshalJSON(data, &str, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  SpeechInputTypeStr,
			Value: &str,
		})
	}

	var arrayOfSpeechTurn []SpeechTurn = []SpeechTurn{}
	if err := utils.UnmarshalJSON(data, &arrayOfSpeechTurn, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  SpeechInputTypeArrayOfSpeechTurn,
			Value: arrayOfSpeechTurn,
		})
	}

	if len(candidates) == 0 {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "SpeechInput")
	}

	// Pick the best candidate using multi-stage filtering
	best := utils.PickBestUnionCandidate(candidates, data)
	if best == nil {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "SpeechInput")
	}

	// Set the union type and value based on the best candidate
	u.Type = best.Type.(SpeechInputType)
	switch best.Type {
	case SpeechInputTypeStr:
		u.Str = best.Value.(*string)
		return nil
	case SpeechInputTypeArrayOfSpeechTurn:
		u.ArrayOfSpeechTurn = best.Value.([]SpeechTurn)
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "SpeechInput")
}

func (u SpeechInput) MarshalJSON() ([]byte, error) {
	if u.Str != nil {
		return utils.MarshalJSON(u.Str, "", true)
	}

	if u.ArrayOfSpeechTurn != nil {
		return utils.MarshalJSON(u.ArrayOfSpeechTurn, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "SpeechInput")
}
