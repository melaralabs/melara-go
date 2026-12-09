package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// ClientClosedRequestResponseErrorData - Error data for ClientClosedRequestResponse
type ClientClosedRequestResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (c ClientClosedRequestResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(c, "", false)
}

func (c *ClientClosedRequestResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &c, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (c *ClientClosedRequestResponseErrorData) GetCode() ErrorCode {
	if c == nil {
		return ""
	}
	return c.Code
}

func (c *ClientClosedRequestResponseErrorData) GetMessage() string {
	if c == nil {
		return ""
	}
	return c.Message
}

func (c *ClientClosedRequestResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if c == nil {
		return nil
	}
	return c.Metadata
}
