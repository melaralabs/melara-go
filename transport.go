package melara

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/melaralabs/melara-go/internal/hooks"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/retry"
)

// The hand-written resources share the generated calls' key, hooks and retry path.
func (s *Melara) callOptions(opts []operations.Option) (operations.Options, string, error) {
	o := operations.Options{}
	for _, opt := range opts {
		if err := opt(&o, operations.SupportedOptionRetries, operations.SupportedOptionTimeout); err != nil {
			return o, "", err
		}
	}
	if o.ServerURL != nil {
		return o, *o.ServerURL, nil
	}
	return o, utils.ReplaceParameters(s.sdkConfiguration.GetServerDetails()), nil
}

func (s *Melara) newRequest(ctx context.Context, method, url string, body []byte, o operations.Options) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", s.sdkConfiguration.UserAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if err := utils.PopulateSecurity(ctx, req, s.sdkConfiguration.Security); err != nil {
		return nil, err
	}
	for name, value := range o.SetHeaders {
		req.Header.Set(name, value)
	}
	return req, nil
}

func (s *Melara) hookContext(ctx context.Context, operationID, base string) hooks.HookContext {
	return hooks.HookContext{
		SDK: s, SDKConfiguration: s.sdkConfiguration, BaseURL: base, Context: ctx,
		OperationID: operationID, SecuritySource: s.sdkConfiguration.Security,
	}
}

// exchange sends one request and returns the whole answer; a nil retry config sends it once.
func (s *Melara) exchange(ctx context.Context, hookCtx hooks.HookContext, req *http.Request, o operations.Options,
	retries *retry.Config, codes []string) (*http.Response, []byte, error) {
	timeout := o.Timeout
	if timeout == nil {
		timeout = s.sdkConfiguration.Timeout
	}
	if timeout != nil {
		bounded, cancel := context.WithTimeout(ctx, *timeout)
		defer cancel()
		req = req.WithContext(bounded)
		ctx = bounded
	}
	once := func() (*http.Response, error) {
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = body
		}
		prepared, err := s.hooks.BeforeRequest(hooks.BeforeRequestContext{HookContext: hookCtx}, req)
		if err != nil {
			return nil, retry.Permanent(err)
		}
		res, err := s.sdkConfiguration.Client.Do(prepared)
		if err != nil {
			_, err = s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, nil, err)
		}
		return res, err
	}
	var res *http.Response
	var err error
	if retries != nil {
		res, err = utils.Retry(ctx, utils.Retries{Config: retries, StatusCodes: codes}, once)
	} else {
		res, err = once()
	}
	if err != nil {
		return nil, nil, err
	}
	if utils.MatchStatusCodes([]string{"4XX", "5XX"}, res.StatusCode) {
		afterRes, afterErr := s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, res, nil)
		if afterErr != nil {
			return nil, nil, afterErr
		}
		if afterRes != nil {
			res = afterRes
		}
	} else {
		res, err = s.hooks.AfterSuccess(hooks.AfterSuccessContext{HookContext: hookCtx}, res)
		if err != nil {
			return nil, nil, err
		}
	}
	body, err := utils.ConsumeRawBody(res)
	return res, body, err
}

func unwrapErrorPayload(rawBody []byte) []byte {
	var envelope struct {
		Error  json.RawMessage `json:"error"`
		Detail json.RawMessage `json:"detail"`
	}
	if json.Unmarshal(rawBody, &envelope) != nil {
		return rawBody
	}
	if len(envelope.Error) == 0 && len(envelope.Detail) > 0 {
		var nested struct {
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal(envelope.Detail, &nested) == nil && len(nested.Error) > 0 {
			return envelope.Detail
		}
	}
	return rawBody
}

type statusAPIError struct {
	typed error
	api   *sdkerrors.APIError
}

func (e *statusAPIError) Error() string   { return e.typed.Error() }
func (e *statusAPIError) Unwrap() []error { return []error{e.typed, e.api} }

func mapAPIError(res *http.Response, rawBody []byte) error {
	raw := string(rawBody)
	apiErr := sdkerrors.NewAPIError(locales.APIErrorOccurred, res.StatusCode, raw, res)
	payload := unwrapErrorPayload(rawBody)
	var typed error
	switch res.StatusCode {
	case 400:
		typed = &sdkerrors.BadRequestResponseError{Body: raw, RawResponse: res}
	case 401:
		typed = &sdkerrors.UnauthorizedResponseError{Body: raw, RawResponse: res}
	case 402:
		typed = &sdkerrors.PaymentRequiredResponseError{Body: raw, RawResponse: res}
	case 403:
		typed = &sdkerrors.ForbiddenResponseError{Body: raw, RawResponse: res}
	case 404:
		typed = &sdkerrors.NotFoundResponseError{Body: raw, RawResponse: res}
	case 408:
		typed = &sdkerrors.RequestTimeoutResponseError{Body: raw, RawResponse: res}
	case 409:
		typed = &sdkerrors.ConflictResponseError{Body: raw, RawResponse: res}
	case 413:
		typed = &sdkerrors.PayloadTooLargeResponseError{Body: raw, RawResponse: res}
	case 422:
		typed = &sdkerrors.UnprocessableEntityResponseError{Body: raw, RawResponse: res}
	case 429:
		typed = &sdkerrors.TooManyRequestsResponseError{Body: raw, RawResponse: res}
	case 499:
		typed = &sdkerrors.ClientClosedRequestResponseError{Body: raw, RawResponse: res}
	case 500:
		typed = &sdkerrors.InternalServerResponseError{Body: raw, RawResponse: res}
	case 502:
		typed = &sdkerrors.BadGatewayResponseError{Body: raw, RawResponse: res}
	case 503:
		typed = &sdkerrors.ServiceUnavailableResponseError{Body: raw, RawResponse: res}
	case 504:
		typed = &sdkerrors.GatewayTimeoutResponseError{Body: raw, RawResponse: res}
	case 524:
		typed = &sdkerrors.EdgeNetworkTimeoutResponseError{Body: raw, RawResponse: res}
	case 529:
		typed = &sdkerrors.ProviderOverloadedResponseError{Body: raw, RawResponse: res}
	}
	var errCheck struct {
		Error map[string]json.RawMessage `json:"error"`
	}
	if typed != nil && json.Unmarshal(payload, &errCheck) == nil && errCheck.Error != nil && json.Unmarshal(payload, typed) == nil {
		return &statusAPIError{typed: typed, api: apiErr}
	}
	return apiErr
}
