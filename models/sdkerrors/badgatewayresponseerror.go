package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// BadGatewayResponseError - Bad Gateway - Provider/upstream API failure
type BadGatewayResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for BadGatewayResponse
	Error_ components.BadGatewayResponseErrorData `json:"error"`
	UserID *string                                `json:"user_id,omitzero"`
}

var _ error = &BadGatewayResponseError{}

func (e *BadGatewayResponseError) Error() string {
	return locales.APIRequestFailed
}
