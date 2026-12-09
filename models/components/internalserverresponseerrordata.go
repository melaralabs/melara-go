package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// InternalServerResponseErrorData - Error data for InternalServerResponse
type InternalServerResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (i InternalServerResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(i, "", false)
}

func (i *InternalServerResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &i, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (i *InternalServerResponseErrorData) GetCode() ErrorCode {
	if i == nil {
		return ""
	}
	return i.Code
}

func (i *InternalServerResponseErrorData) GetMessage() string {
	if i == nil {
		return ""
	}
	return i.Message
}

func (i *InternalServerResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if i == nil {
		return nil
	}
	return i.Metadata
}
