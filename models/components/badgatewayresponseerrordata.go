package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// BadGatewayResponseErrorData - Error data for BadGatewayResponse
type BadGatewayResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (b BadGatewayResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(b, "", false)
}

func (b *BadGatewayResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &b, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (b *BadGatewayResponseErrorData) GetCode() ErrorCode {
	if b == nil {
		return ""
	}
	return b.Code
}

func (b *BadGatewayResponseErrorData) GetMessage() string {
	if b == nil {
		return ""
	}
	return b.Message
}

func (b *BadGatewayResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if b == nil {
		return nil
	}
	return b.Metadata
}
