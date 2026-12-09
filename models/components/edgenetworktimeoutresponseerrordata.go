package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// EdgeNetworkTimeoutResponseErrorData - Error data for EdgeNetworkTimeoutResponse
type EdgeNetworkTimeoutResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (e EdgeNetworkTimeoutResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(e, "", false)
}

func (e *EdgeNetworkTimeoutResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &e, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (e *EdgeNetworkTimeoutResponseErrorData) GetCode() ErrorCode {
	if e == nil {
		return ""
	}
	return e.Code
}

func (e *EdgeNetworkTimeoutResponseErrorData) GetMessage() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func (e *EdgeNetworkTimeoutResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if e == nil {
		return nil
	}
	return e.Metadata
}
