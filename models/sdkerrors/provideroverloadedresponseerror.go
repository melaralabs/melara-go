package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// ProviderOverloadedResponseError - Provider Overloaded - Provider is temporarily overloaded
type ProviderOverloadedResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for ProviderOverloadedResponse
	Error_ components.ProviderOverloadedResponseErrorData `json:"error"`
	UserID *string                                        `json:"user_id,omitzero"`
}

var _ error = &ProviderOverloadedResponseError{}

func (e *ProviderOverloadedResponseError) Error() string {
	return locales.APIRequestFailed
}
