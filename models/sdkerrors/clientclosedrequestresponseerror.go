package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// ClientClosedRequestResponseError - Client Closed Request - The caller cancelled the request
type ClientClosedRequestResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for ClientClosedRequestResponse
	Error_ components.ClientClosedRequestResponseErrorData `json:"error"`
	UserID *string                                         `json:"user_id,omitzero"`
}

var _ error = &ClientClosedRequestResponseError{}

func (e *ClientClosedRequestResponseError) Error() string {
	return locales.APIRequestFailed
}
