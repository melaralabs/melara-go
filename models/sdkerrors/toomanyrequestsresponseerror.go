package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// TooManyRequestsResponseError - Too Many Requests - Rate limit exceeded
type TooManyRequestsResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for TooManyRequestsResponse
	Error_ components.TooManyRequestsResponseErrorData `json:"error"`
	UserID *string                                     `json:"user_id,omitzero"`
}

var _ error = &TooManyRequestsResponseError{}

func (e *TooManyRequestsResponseError) Error() string {
	return locales.APIRequestFailed
}
