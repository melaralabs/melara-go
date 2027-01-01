package melara

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/melaralabs/melara-go/internal/hooks"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/retry"
	"github.com/melaralabs/melara-go/types/stream"
)

// The hand-written resources share the generated calls' key, hooks and retry path.
func (s *Melara) callOptions(opts []operations.Option) (operations.Options, string, error) {
	o := operations.Options{}
	for _, opt := range opts {
		if err := opt(&o, operations.SupportedOptionRetries, operations.SupportedOptionTimeout, operations.SupportedOptionStreamIdleTimeout); err != nil {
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
		// Keep HTTP status and partial body when a 4XX/5XX body truncates mid-read.
		body, _ := utils.ConsumeRawBodyPartial(res)
		return res, body, nil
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

type MultipartFile struct {
	Field    string
	Filename string
	Content  []byte
}

func encodePathSegment(value, name string) (string, error) {
	if value == "" || strings.TrimSpace(value) != value {
		return "", fmt.Errorf(locales.NonEmptyStringRequired, name)
	}
	if value == "." || value == ".." {
		return "", errors.New(locales.InvalidPathParam)
	}
	return url.PathEscape(value), nil
}

func (s *Melara) buildURL(base, path string, query url.Values) (string, error) {
	if _, err := url.Parse(base); err != nil {
		return "", err
	}
	target := strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(path, "/")
	if len(query) > 0 {
		return target + "?" + query.Encode(), nil
	}
	return target, nil
}

func (s *Melara) retryConfig(method string, o operations.Options) (*retry.Config, []string) {
	retries := o.Retries
	if retries == nil {
		retries = s.sdkConfiguration.RetryConfig
	}
	if retries == nil {
		retries = retry.DefaultConfig()
	}
	// Only 429 is safe to replay for POST; other errors may follow billed execution.
	codes := retry.StatusCodes()
	if method == "POST" {
		codes = []string{"429"}
	}
	return retries, codes
}

func normalizeProviderInBody(body map[string]any) (map[string]any, error) {
	if body == nil {
		return nil, nil
	}
	rawProvider, hasProvider := body["provider"]
	if !hasProvider || rawProvider == nil {
		return body, nil
	}
	rawBytes, err := json.Marshal(rawProvider)
	if err != nil {
		return nil, err
	}
	if bytes.Equal(bytes.TrimSpace(rawBytes), []byte("null")) {
		return body, nil
	}
	var obj map[string]any
	if err := json.Unmarshal(rawBytes, &obj); err != nil || obj == nil {
		return nil, fmt.Errorf(locales.InvalidValueFor, "provider", rawProvider)
	}
	if rawVerified, exists := obj["verified_zdr"]; exists {
		if rawVerified == nil {
			delete(obj, "verified_zdr")
		} else if _, isBool := rawVerified.(bool); !isBool {
			return nil, fmt.Errorf(locales.InvalidValueFor, "provider.verified_zdr", rawVerified)
		}
	}
	if rawZdr, exists := obj["zdr"]; exists {
		if rawZdr == nil {
			delete(obj, "zdr")
		} else if _, isBool := rawZdr.(bool); !isBool {
			if s, isStr := rawZdr.(string); !isStr || s != "verified" {
				return nil, fmt.Errorf(locales.InvalidValueFor, "provider.zdr", rawZdr)
			}
		}
	}
	cleaned := make(map[string]any, len(body))
	for k, v := range body {
		cleaned[k] = v
	}
	cleaned["provider"] = obj
	return cleaned, nil
}

func (s *Melara) sendJSON(ctx context.Context, method, path string, query url.Values, opID string, body any, opts []operations.Option) (json.RawMessage, error) {
	if m, ok := body.(map[string]any); ok {
		cleaned, err := normalizeProviderInBody(m)
		if err != nil {
			return nil, err
		}
		body = cleaned
	}
	o, base, err := s.callOptions(opts)
	if err != nil {
		return nil, err
	}
	target, err := s.buildURL(base, path, query)
	if err != nil {
		return nil, err
	}
	var payload []byte
	if body != nil {
		if payload, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}
	req, err := s.newRequest(ctx, method, target, payload, o)
	if err != nil {
		return nil, err
	}
	retries, codes := s.retryConfig(method, o)
	res, answer, err := s.exchange(ctx, s.hookContext(ctx, opID, base), req, o, retries, codes)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		return nil, mapAPIError(res, answer)
	}
	return answer, nil
}

func (s *Melara) sendBytes(ctx context.Context, method, path string, query url.Values, opID string, opts []operations.Option) ([]byte, error) {
	o, base, err := s.callOptions(opts)
	if err != nil {
		return nil, err
	}
	target, err := s.buildURL(base, path, query)
	if err != nil {
		return nil, err
	}
	req, err := s.newRequest(ctx, method, target, nil, o)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/octet-stream")
	retries, codes := s.retryConfig(method, o)
	res, answer, err := s.exchange(ctx, s.hookContext(ctx, opID, base), req, o, retries, codes)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		return nil, mapAPIError(res, answer)
	}
	return answer, nil
}

func (s *Melara) sendMultipart(ctx context.Context, method, path, opID string, fields map[string]string, files []MultipartFile, opts []operations.Option) (*http.Response, []byte, error) {
	o, base, err := s.callOptions(opts)
	if err != nil {
		return nil, nil, err
	}
	target, err := s.buildURL(base, path, nil)
	if err != nil {
		return nil, nil, err
	}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			return nil, nil, err
		}
	}
	for _, f := range files {
		part, err := writer.CreateFormFile(f.Field, f.Filename)
		if err != nil {
			return nil, nil, err
		}
		if _, err := part.Write(f.Content); err != nil {
			return nil, nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, nil, err
	}
	req, err := s.newRequest(ctx, method, target, buf.Bytes(), o)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	retries, codes := s.retryConfig(method, o)
	res, answer, err := s.exchange(ctx, s.hookContext(ctx, opID, base), req, o, retries, codes)
	if err != nil {
		return nil, nil, err
	}
	if res.StatusCode >= 400 {
		return nil, nil, mapAPIError(res, answer)
	}
	return res, answer, nil
}

func (s *Melara) sendSSE(ctx context.Context, method, path, opID string, body any, opts []operations.Option) (*stream.EventStream[json.RawMessage], error) {
	if m, ok := body.(map[string]any); ok {
		cleaned, err := normalizeProviderInBody(m)
		if err != nil {
			return nil, err
		}
		body = cleaned
	}
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}
	return s.sendSSERaw(ctx, method, path, opID, payload, "application/json", opts)
}

func (s *Melara) sendMultipartSSE(ctx context.Context, method, path, opID string, fields map[string]string, files []MultipartFile, opts []operations.Option) (*stream.EventStream[json.RawMessage], error) {
	payload, contentType, err := encodeMultipart(fields, files)
	if err != nil {
		return nil, err
	}
	return s.sendSSERaw(ctx, method, path, opID, payload, contentType, opts)
}

func encodeMultipart(fields map[string]string, files []MultipartFile) ([]byte, string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			return nil, "", err
		}
	}
	for _, f := range files {
		part, err := writer.CreateFormFile(f.Field, f.Filename)
		if err != nil {
			return nil, "", err
		}
		if _, err := part.Write(f.Content); err != nil {
			return nil, "", err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

func (s *Melara) sendSSERaw(ctx context.Context, method, path, opID string, payload []byte, contentType string, opts []operations.Option) (*stream.EventStream[json.RawMessage], error) {
	o, base, err := s.callOptions(opts)
	if err != nil {
		return nil, err
	}
	target, err := s.buildURL(base, path, nil)
	if err != nil {
		return nil, err
	}
	timeout := o.Timeout
	if timeout == nil {
		timeout = s.sdkConfiguration.Timeout
	}
	var streamCancel context.CancelFunc
	if timeout != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		streamCancel = cancel
		defer func() {
			if streamCancel != nil {
				streamCancel()
			}
		}()
	}
	req, err := s.newRequest(ctx, method, target, payload, o)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", "text/event-stream")
	hookCtx := s.hookContext(ctx, opID, base)
	retries, codes := s.retryConfig(method, o)
	once := func() (*http.Response, error) {
		if req.GetBody != nil {
			copyBody, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = copyBody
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
	if retries != nil {
		res, err = utils.Retry(ctx, utils.Retries{Config: retries, StatusCodes: codes}, once)
	} else {
		res, err = once()
	}
	if err != nil {
		return nil, err
	}
	if utils.MatchStatusCodes([]string{"4XX", "5XX"}, res.StatusCode) {
		afterRes, afterErr := s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, res, nil)
		if afterErr != nil {
			return nil, afterErr
		}
		if afterRes != nil {
			res = afterRes
		}
		raw, _ := utils.ConsumeRawBodyPartial(res)
		return nil, mapAPIError(res, raw)
	}
	res, err = s.hooks.AfterSuccess(hooks.AfterSuccessContext{HookContext: hookCtx}, res)
	if err != nil {
		return nil, err
	}
	bodyReader := s.wrapIdleTimeout(res.Body, s.resolveStreamIdleTimeout(o))
	es := stream.NewEventStream(ctx, bodyReader, func(se []byte) (json.RawMessage, error) {
		if failure := streamError(se, res); failure != nil {
			return nil, failure
		}
		var env struct {
			Data json.RawMessage `json:"data"`
		}
		if json.Unmarshal(se, &env) == nil && len(env.Data) > 0 {
			out := make(json.RawMessage, len(env.Data))
			copy(out, env.Data)
			return out, nil
		}
		out := make(json.RawMessage, len(se))
		copy(out, se)
		return out, nil
	}, "[DONE]", stream.WithCancel[json.RawMessage](streamCancel))
	streamCancel = nil
	return es, nil
}

func (s *Melara) resolveStreamIdleTimeout(o operations.Options) time.Duration {
	if o.StreamIdleTimeout != nil {
		return *o.StreamIdleTimeout
	}
	if s.streamIdleTimeout != nil {
		return *s.streamIdleTimeout
	}
	return defaultStreamIdleTimeout
}

type idleTimeoutReader struct {
	body      io.ReadCloser
	timeout   time.Duration
	mu        sync.Mutex
	timer     *time.Timer
	gen       uint64
	timedOut  bool
	closed    bool
	closeOnce sync.Once
	closeErr  error
}

func (s *Melara) wrapIdleTimeout(body io.ReadCloser, timeout time.Duration) io.ReadCloser {
	if body == nil || timeout <= 0 {
		return body
	}
	return &idleTimeoutReader{body: body, timeout: timeout}
}

func (r *idleTimeoutReader) closeBody() error {
	r.closeOnce.Do(func() {
		r.closeErr = r.body.Close()
	})
	return r.closeErr
}

func (r *idleTimeoutReader) Read(p []byte) (int, error) {
	// Arm the idle timer only while Read is blocked so slow consumers never trip it.
	r.mu.Lock()
	if r.closed {
		timedOut := r.timedOut
		r.mu.Unlock()
		if timedOut {
			return 0, fmt.Errorf(locales.StreamIdleTimeout, r.timeout, context.DeadlineExceeded)
		}
		return 0, io.EOF
	}
	r.gen++
	gen := r.gen
	r.timer = time.AfterFunc(r.timeout, func() {
		r.mu.Lock()
		if r.closed || r.gen != gen {
			r.mu.Unlock()
			return
		}
		r.timedOut = true
		r.closed = true
		r.mu.Unlock()
		_ = r.closeBody()
	})
	r.mu.Unlock()

	n, err := r.body.Read(p)

	r.mu.Lock()
	r.gen++
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
	timedOut := r.timedOut
	r.mu.Unlock()

	if err != nil && timedOut {
		return n, fmt.Errorf(locales.StreamIdleTimeout, r.timeout, context.DeadlineExceeded)
	}
	return n, err
}

func (r *idleTimeoutReader) Close() error {
	r.mu.Lock()
	r.closed = true
	r.gen++
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
	r.mu.Unlock()
	return r.closeBody()
}
