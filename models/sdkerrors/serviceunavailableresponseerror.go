package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// ServiceUnavailableResponseError - Service Unavailable - Service temporarily unavailable
type ServiceUnavailableResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for ServiceUnavailableResponse
	Error_ components.ServiceUnavailableResponseErrorData `json:"error"`
	UserID *string                                        `json:"user_id,omitzero"`
}

var _ error = &ServiceUnavailableResponseError{}

func (e *ServiceUnavailableResponseError) Error() string {
	return locales.APIRequestFailed
}
