package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// InternalServerResponseError - Internal Server Error - Unexpected server error
type InternalServerResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for InternalServerResponse
	Error_ components.InternalServerResponseErrorData `json:"error"`
	UserID *string                                    `json:"user_id,omitzero"`
}

var _ error = &InternalServerResponseError{}

func (e *InternalServerResponseError) Error() string {
	return locales.APIRequestFailed
}
