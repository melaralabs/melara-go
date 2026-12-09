package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// NotFoundResponseErrorData - Error data for NotFoundResponse
type NotFoundResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (n NotFoundResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(n, "", false)
}

func (n *NotFoundResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &n, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (n *NotFoundResponseErrorData) GetCode() ErrorCode {
	if n == nil {
		return ""
	}
	return n.Code
}

func (n *NotFoundResponseErrorData) GetMessage() string {
	if n == nil {
		return ""
	}
	return n.Message
}

func (n *NotFoundResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if n == nil {
		return nil
	}
	return n.Metadata
}
