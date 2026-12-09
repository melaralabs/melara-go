package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// PaymentRequiredResponseErrorData - Error data for PaymentRequiredResponse
type PaymentRequiredResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (p PaymentRequiredResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(p, "", false)
}

func (p *PaymentRequiredResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &p, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (p *PaymentRequiredResponseErrorData) GetCode() ErrorCode {
	if p == nil {
		return ""
	}
	return p.Code
}

func (p *PaymentRequiredResponseErrorData) GetMessage() string {
	if p == nil {
		return ""
	}
	return p.Message
}

func (p *PaymentRequiredResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if p == nil {
		return nil
	}
	return p.Metadata
}
