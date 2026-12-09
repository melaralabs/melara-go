package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// GatewayTimeoutResponseError - Gateway Timeout - Provider did not respond before the upstream deadline
type GatewayTimeoutResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for GatewayTimeoutResponse
	Error_ components.GatewayTimeoutResponseErrorData `json:"error"`
	UserID *string                                    `json:"user_id,omitzero"`
}

var _ error = &GatewayTimeoutResponseError{}

func (e *GatewayTimeoutResponseError) Error() string {
	return locales.APIRequestFailed
}
