package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// RequestTimeoutResponseError - Request Timeout - Operation exceeded time limit
type RequestTimeoutResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for RequestTimeoutResponse
	Error_ components.RequestTimeoutResponseErrorData `json:"error"`
	UserID *string                                    `json:"user_id,omitzero"`
}

var _ error = &RequestTimeoutResponseError{}

func (e *RequestTimeoutResponseError) Error() string {
	return locales.APIRequestFailed
}
