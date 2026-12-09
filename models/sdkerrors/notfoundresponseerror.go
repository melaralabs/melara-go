package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// NotFoundResponseError - Not Found - Resource does not exist
type NotFoundResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for NotFoundResponse
	Error_ components.NotFoundResponseErrorData `json:"error"`
	UserID *string                              `json:"user_id,omitzero"`
}

var _ error = &NotFoundResponseError{}

func (e *NotFoundResponseError) Error() string {
	return locales.APIRequestFailed
}
