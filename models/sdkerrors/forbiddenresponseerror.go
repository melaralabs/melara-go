package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// ForbiddenResponseError - Forbidden - Authentication successful but insufficient permissions
type ForbiddenResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for ForbiddenResponse
	Error_ components.ForbiddenResponseErrorData `json:"error"`
	UserID *string                               `json:"user_id,omitzero"`
}

var _ error = &ForbiddenResponseError{}

func (e *ForbiddenResponseError) Error() string {
	return locales.APIRequestFailed
}
