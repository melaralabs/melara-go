package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// RequestTimeoutResponseErrorData - Error data for RequestTimeoutResponse
type RequestTimeoutResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (r RequestTimeoutResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(r, "", false)
}

func (r *RequestTimeoutResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &r, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (r *RequestTimeoutResponseErrorData) GetCode() ErrorCode {
	if r == nil {
		return ""
	}
	return r.Code
}

func (r *RequestTimeoutResponseErrorData) GetMessage() string {
	if r == nil {
		return ""
	}
	return r.Message
}

func (r *RequestTimeoutResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if r == nil {
		return nil
	}
	return r.Metadata
}
