package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// UnprocessableEntityResponseErrorData - Error data for UnprocessableEntityResponse
type UnprocessableEntityResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (u UnprocessableEntityResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(u, "", false)
}

func (u *UnprocessableEntityResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &u, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (u *UnprocessableEntityResponseErrorData) GetCode() ErrorCode {
	if u == nil {
		return ""
	}
	return u.Code
}

func (u *UnprocessableEntityResponseErrorData) GetMessage() string {
	if u == nil {
		return ""
	}
	return u.Message
}

func (u *UnprocessableEntityResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if u == nil {
		return nil
	}
	return u.Metadata
}
