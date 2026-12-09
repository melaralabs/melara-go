package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// ForbiddenResponseErrorData - Error data for ForbiddenResponse
type ForbiddenResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (f ForbiddenResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(f, "", false)
}

func (f *ForbiddenResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &f, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (f *ForbiddenResponseErrorData) GetCode() ErrorCode {
	if f == nil {
		return ""
	}
	return f.Code
}

func (f *ForbiddenResponseErrorData) GetMessage() string {
	if f == nil {
		return ""
	}
	return f.Message
}

func (f *ForbiddenResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if f == nil {
		return nil
	}
	return f.Metadata
}
