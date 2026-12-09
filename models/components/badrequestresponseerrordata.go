package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// BadRequestResponseErrorData - Error data for BadRequestResponse
type BadRequestResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (b BadRequestResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(b, "", false)
}

func (b *BadRequestResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &b, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (b *BadRequestResponseErrorData) GetCode() ErrorCode {
	if b == nil {
		return ""
	}
	return b.Code
}

func (b *BadRequestResponseErrorData) GetMessage() string {
	if b == nil {
		return ""
	}
	return b.Message
}

func (b *BadRequestResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if b == nil {
		return nil
	}
	return b.Metadata
}
