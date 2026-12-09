package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// ProviderOverloadedResponseErrorData - Error data for ProviderOverloadedResponse
type ProviderOverloadedResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (p ProviderOverloadedResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(p, "", false)
}

func (p *ProviderOverloadedResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &p, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (p *ProviderOverloadedResponseErrorData) GetCode() ErrorCode {
	if p == nil {
		return ""
	}
	return p.Code
}

func (p *ProviderOverloadedResponseErrorData) GetMessage() string {
	if p == nil {
		return ""
	}
	return p.Message
}

func (p *ProviderOverloadedResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if p == nil {
		return nil
	}
	return p.Metadata
}
