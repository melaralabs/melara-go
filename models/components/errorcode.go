package components

import (
	"bytes"
	"encoding/json"
)

// ErrorCode is the Melara error code, such as no_credits. A numeric code is kept as its digits.
type ErrorCode string

func (c *ErrorCode) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		return nil
	}
	var text string
	if json.Unmarshal(data, &text) == nil {
		*c = ErrorCode(text)
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	*c = ErrorCode(number)
	return nil
}
