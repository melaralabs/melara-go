package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// BadRequestResponseError - Bad Request - Invalid request parameters or malformed input
type BadRequestResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for BadRequestResponse
	Error_ components.BadRequestResponseErrorData `json:"error"`
	UserID *string                                `json:"user_id,omitzero"`
}

var _ error = &BadRequestResponseError{}

func (e *BadRequestResponseError) Error() string {
	return locales.APIRequestFailed
}
