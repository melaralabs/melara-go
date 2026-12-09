package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// PayloadTooLargeResponseError - Payload Too Large - Request payload exceeds size limits
type PayloadTooLargeResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for PayloadTooLargeResponse
	Error_ components.PayloadTooLargeResponseErrorData `json:"error"`
	UserID *string                                     `json:"user_id,omitzero"`
}

var _ error = &PayloadTooLargeResponseError{}

func (e *PayloadTooLargeResponseError) Error() string {
	return locales.APIRequestFailed
}
