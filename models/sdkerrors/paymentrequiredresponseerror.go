package sdkerrors

import (
	"github.com/melaralabs/melara-go/internal/locales"
	"net/http"

	"github.com/melaralabs/melara-go/models/components"
)

// PaymentRequiredResponseError - Payment Required - Insufficient credits or quota to complete request
type PaymentRequiredResponseError struct {
	Body        string         `json:"-"`
	RawResponse *http.Response `json:"-"`
	// Error data for PaymentRequiredResponse
	Error_ components.PaymentRequiredResponseErrorData `json:"error"`
	UserID *string                                     `json:"user_id,omitzero"`
}

var _ error = &PaymentRequiredResponseError{}

func (e *PaymentRequiredResponseError) Error() string {
	return locales.APIRequestFailed
}
