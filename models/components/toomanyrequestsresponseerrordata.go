package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// TooManyRequestsResponseErrorData - Error data for TooManyRequestsResponse
type TooManyRequestsResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (t TooManyRequestsResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(t, "", false)
}

func (t *TooManyRequestsResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &t, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (t *TooManyRequestsResponseErrorData) GetCode() ErrorCode {
	if t == nil {
		return ""
	}
	return t.Code
}

func (t *TooManyRequestsResponseErrorData) GetMessage() string {
	if t == nil {
		return ""
	}
	return t.Message
}

func (t *TooManyRequestsResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if t == nil {
		return nil
	}
	return t.Metadata
}
