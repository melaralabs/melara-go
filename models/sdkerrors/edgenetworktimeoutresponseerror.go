package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// EdgeNetworkTimeoutResponseError - Infrastructure Timeout - Provider request timed out at edge network
type EdgeNetworkTimeoutResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for EdgeNetworkTimeoutResponse
	Error_ components.EdgeNetworkTimeoutResponseErrorData `json:"error"`
	UserID *string                                        `json:"user_id,omitzero"`
}

var _ error = &EdgeNetworkTimeoutResponseError{}

func (e *EdgeNetworkTimeoutResponseError) Error() string {
	return locales.APIRequestFailed
}
