package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// ConflictResponseError - Conflict - Resource conflict or concurrent modification
type ConflictResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for ConflictResponse
	Error_ components.ConflictResponseErrorData `json:"error"`
	UserID *string                              `json:"user_id,omitzero"`
}

var _ error = &ConflictResponseError{}

func (e *ConflictResponseError) Error() string {
	return locales.APIRequestFailed
}
