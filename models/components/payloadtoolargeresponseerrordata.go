package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// PayloadTooLargeResponseErrorData - Error data for PayloadTooLargeResponse
type PayloadTooLargeResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (p PayloadTooLargeResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(p, "", false)
}

func (p *PayloadTooLargeResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &p, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (p *PayloadTooLargeResponseErrorData) GetCode() ErrorCode {
	if p == nil {
		return ""
	}
	return p.Code
}

func (p *PayloadTooLargeResponseErrorData) GetMessage() string {
	if p == nil {
		return ""
	}
	return p.Message
}

func (p *PayloadTooLargeResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if p == nil {
		return nil
	}
	return p.Metadata
}
