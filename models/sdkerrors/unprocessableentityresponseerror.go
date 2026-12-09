package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// UnprocessableEntityResponseError - Unprocessable Entity - Semantic validation failure
type UnprocessableEntityResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for UnprocessableEntityResponse
	Error_ components.UnprocessableEntityResponseErrorData `json:"error"`
	UserID *string                                         `json:"user_id,omitzero"`
}

var _ error = &UnprocessableEntityResponseError{}

func (e *UnprocessableEntityResponseError) Error() string {
	return locales.APIRequestFailed
}
