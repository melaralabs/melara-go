package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// UnauthorizedResponseErrorData - Error data for UnauthorizedResponse
type UnauthorizedResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (u UnauthorizedResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(u, "", false)
}

func (u *UnauthorizedResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &u, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (u *UnauthorizedResponseErrorData) GetCode() ErrorCode {
	if u == nil {
		return ""
	}
	return u.Code
}

func (u *UnauthorizedResponseErrorData) GetMessage() string {
	if u == nil {
		return ""
	}
	return u.Message
}

func (u *UnauthorizedResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if u == nil {
		return nil
	}
	return u.Metadata
}
