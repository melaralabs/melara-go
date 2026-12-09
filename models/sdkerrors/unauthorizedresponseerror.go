package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// UnauthorizedResponseError - Unauthorized - Authentication required or invalid credentials
type UnauthorizedResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for UnauthorizedResponse
	Error_ components.UnauthorizedResponseErrorData `json:"error"`
	UserID *string                                  `json:"user_id,omitzero"`
}

var _ error = &UnauthorizedResponseError{}

func (e *UnauthorizedResponseError) Error() string {
	return locales.APIRequestFailed
}
