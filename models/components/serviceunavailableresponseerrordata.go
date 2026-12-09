package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// ServiceUnavailableResponseErrorData - Error data for ServiceUnavailableResponse
type ServiceUnavailableResponseErrorData struct {
	Code     ErrorCode                                         `json:"code"`
	Message  string                                            `json:"message"`
	Metadata optionalnullable.OptionalNullable[map[string]any] `json:"metadata,omitzero"`
}

func (s ServiceUnavailableResponseErrorData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(s, "", false)
}

func (s *ServiceUnavailableResponseErrorData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &s, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (s *ServiceUnavailableResponseErrorData) GetCode() ErrorCode {
	if s == nil {
		return ""
	}
	return s.Code
}

func (s *ServiceUnavailableResponseErrorData) GetMessage() string {
	if s == nil {
		return ""
	}
	return s.Message
}

func (s *ServiceUnavailableResponseErrorData) GetMetadata() optionalnullable.OptionalNullable[map[string]any] {
	if s == nil {
		return nil
	}
	return s.Metadata
}
