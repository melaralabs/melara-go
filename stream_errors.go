package melara

import (
	"cmp"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/sdkerrors"
)

// A failure inside a 200 answer becomes the typed error its status would have given.
func streamError(frame []byte, res *http.Response) error {
	var event struct {
		Data json.RawMessage `json:"data"`
	}
	type errorHolder struct {
		Error *struct {
			Code components.ErrorCode `json:"code"`
		} `json:"error"`
	}
	var body struct {
		Error *struct {
			Code components.ErrorCode `json:"code"`
		} `json:"error"`
		Detail json.RawMessage `json:"detail"`
	}
	if json.Unmarshal(frame, &event) != nil || json.Unmarshal(event.Data, &body) != nil {
		return nil
	}
	payload := event.Data
	errObj := body.Error
	if errObj == nil && len(body.Detail) > 0 {
		var nested errorHolder
		if json.Unmarshal(body.Detail, &nested) == nil && nested.Error != nil {
			errObj = nested.Error
			payload = body.Detail
		}
	}
	if errObj == nil {
		return nil
	}
	raw := string(event.Data)
	var typed error
	switch errObj.Code {
	case "invalid_request", "400":
		typed = &sdkerrors.BadRequestResponseError{Body: raw, RawResponse: res}
	case "unauthorized", "401":
		typed = &sdkerrors.UnauthorizedResponseError{Body: raw, RawResponse: res}
	case "no_credits", "credits_exhausted", "402":
		typed = &sdkerrors.PaymentRequiredResponseError{Body: raw, RawResponse: res}
	case "files_disabled", "route_not_allowed", "guardrail_blocked", "forbidden", "403":
		typed = &sdkerrors.ForbiddenResponseError{Body: raw, RawResponse: res}
	case "not_found", "404":
		typed = &sdkerrors.NotFoundResponseError{Body: raw, RawResponse: res}
	case "request_timeout", "timeout", "408":
		typed = &sdkerrors.RequestTimeoutResponseError{Body: raw, RawResponse: res}
	case "conflict", "409":
		typed = &sdkerrors.ConflictResponseError{Body: raw, RawResponse: res}
	case "payload_too_large", "413":
		typed = &sdkerrors.PayloadTooLargeResponseError{Body: raw, RawResponse: res}
	case "unprocessable_entity", "422":
		typed = &sdkerrors.UnprocessableEntityResponseError{Body: raw, RawResponse: res}
	case "429", "rate_limit_exceeded":
		typed = &sdkerrors.TooManyRequestsResponseError{Body: raw, RawResponse: res}
	case "client_closed_request", "499":
		typed = &sdkerrors.ClientClosedRequestResponseError{Body: raw, RawResponse: res}
	case "internal_server_error", "500":
		typed = &sdkerrors.InternalServerResponseError{Body: raw, RawResponse: res}
	case "bad_gateway", "502":
		typed = &sdkerrors.BadGatewayResponseError{Body: raw, RawResponse: res}
	case "service_unavailable", "503":
		typed = &sdkerrors.ServiceUnavailableResponseError{Body: raw, RawResponse: res}
	case "gateway_timeout", "504":
		typed = &sdkerrors.GatewayTimeoutResponseError{Body: raw, RawResponse: res}
	case "edge_network_timeout", "524":
		typed = &sdkerrors.EdgeNetworkTimeoutResponseError{Body: raw, RawResponse: res}
	case "provider_overloaded", "overloaded", "529":
		typed = &sdkerrors.ProviderOverloadedResponseError{Body: raw, RawResponse: res}
	}
	if typed != nil && json.Unmarshal(payload, typed) == nil {
		return typed
	}
	code := cmp.Or(string(errObj.Code), strconv.Itoa(res.StatusCode))
	return sdkerrors.NewAPIError(code, res.StatusCode, raw, res)
}
