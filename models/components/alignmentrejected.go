package components

import (
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type AlignmentRejectedType string

const (
	AlignmentRejectedTypeAlignmentChatRejected             AlignmentRejectedType = "AlignmentChatRejected"
	AlignmentRejectedTypeArrayOfAlignmentResponsesRejected AlignmentRejectedType = "arrayOfAlignmentResponsesRejected"
)

type AlignmentRejected struct {
	AlignmentChatRejected             *AlignmentChatRejected       `queryParam:"inline" union:"member"`
	ArrayOfAlignmentResponsesRejected []AlignmentResponsesRejected `queryParam:"inline" union:"member"`

	Type AlignmentRejectedType
}

func CreateAlignmentRejectedAlignmentChatRejected(alignmentChatRejected AlignmentChatRejected) AlignmentRejected {
	typ := AlignmentRejectedTypeAlignmentChatRejected

	return AlignmentRejected{
		AlignmentChatRejected: &alignmentChatRejected,
		Type:                  typ,
	}
}

func CreateAlignmentRejectedArrayOfAlignmentResponsesRejected(arrayOfAlignmentResponsesRejected []AlignmentResponsesRejected) AlignmentRejected {
	typ := AlignmentRejectedTypeArrayOfAlignmentResponsesRejected

	return AlignmentRejected{
		ArrayOfAlignmentResponsesRejected: arrayOfAlignmentResponsesRejected,
		Type:                              typ,
	}
}

func (u *AlignmentRejected) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = AlignmentRejected{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	var candidates []utils.UnionCandidate

	// Collect all valid candidates
	var alignmentChatRejected AlignmentChatRejected = AlignmentChatRejected{}
	if err := utils.UnmarshalJSON(data, &alignmentChatRejected, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AlignmentRejectedTypeAlignmentChatRejected,
			Value: &alignmentChatRejected,
		})
	}

	var arrayOfAlignmentResponsesRejected []AlignmentResponsesRejected = []AlignmentResponsesRejected{}
	if err := utils.UnmarshalJSON(data, &arrayOfAlignmentResponsesRejected, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  AlignmentRejectedTypeArrayOfAlignmentResponsesRejected,
			Value: arrayOfAlignmentResponsesRejected,
		})
	}

	if len(candidates) == 0 {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "AlignmentRejected")
	}

	// Pick the best candidate using multi-stage filtering
	best := utils.PickBestUnionCandidate(candidates, data)
	if best == nil {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "AlignmentRejected")
	}

	// Set the union type and value based on the best candidate
	u.Type = best.Type.(AlignmentRejectedType)
	switch best.Type {
	case AlignmentRejectedTypeAlignmentChatRejected:
		u.AlignmentChatRejected = best.Value.(*AlignmentChatRejected)
		return nil
	case AlignmentRejectedTypeArrayOfAlignmentResponsesRejected:
		u.ArrayOfAlignmentResponsesRejected = best.Value.([]AlignmentResponsesRejected)
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "AlignmentRejected")
}

func (u AlignmentRejected) MarshalJSON() ([]byte, error) {
	if u.AlignmentChatRejected != nil {
		return utils.MarshalJSON(u.AlignmentChatRejected, "", true)
	}

	if u.ArrayOfAlignmentResponsesRejected != nil {
		return utils.MarshalJSON(u.ArrayOfAlignmentResponsesRejected, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "AlignmentRejected")
}
