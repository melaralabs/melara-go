package melara

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/melaralabs/melara-go/internal/config"
	"github.com/melaralabs/melara-go/internal/hooks"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/retry"
	"github.com/melaralabs/melara-go/types/stream"
	"net/http"
	"net/url"
	"strings"
)

// Images endpoints
type Images struct {
	rootSDK          *Melara
	sdkConfiguration config.SDKConfiguration
	hooks            *hooks.Hooks
}

func newImages(rootSDK *Melara, sdkConfig config.SDKConfiguration, hooks *hooks.Hooks) *Images {
	return &Images{
		rootSDK:          rootSDK,
		sdkConfiguration: sdkConfig,
		hooks:            hooks,
	}
}

// Generate an image
// Generates an image from a text prompt via the image generation router
func (s *Images) Generate(ctx context.Context, request components.ImageGenerationRequest, opts ...operations.Option) (*operations.CreateImagesResponse, error) {
	o := operations.Options{}
	supportedOptions := []string{
		operations.SupportedOptionRetries,
		operations.SupportedOptionTimeout,
		operations.SupportedOptionStreamIdleTimeout,
		operations.SupportedOptionAcceptHeaderOverride,
	}

	for _, opt := range opts {
		if err := opt(&o, supportedOptions...); err != nil {
			return nil, fmt.Errorf(locales.ErrorApplyingOption, err)
		}
	}

	var baseURL string
	if o.ServerURL == nil {
		baseURL = utils.ReplaceParameters(s.sdkConfiguration.GetServerDetails())
	} else {
		baseURL = *o.ServerURL
	}
	opURL, err := url.JoinPath(baseURL, "/images/generations")
	if err != nil {
		return nil, fmt.Errorf(locales.ErrorGeneratingURL, err)
	}

	hookCtx := hooks.HookContext{
		SDK:              s.rootSDK,
		SDKConfiguration: s.sdkConfiguration,
		BaseURL:          baseURL,
		Context:          ctx,
		OperationID:      "createImages",
		OAuth2Scopes:     nil,
		SecuritySource:   s.sdkConfiguration.Security,
	}
	bodyReader, reqContentType, err := utils.SerializeRequestBody(ctx, request, false, false, "Request", "json", `request:"mediaType=application/json"`)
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

	req, err := http.NewRequestWithContext(ctx, "POST", opURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf(locales.ErrorCreatingRequest, err)
	}
	if o.AcceptHeaderOverride != nil {
		req.Header.Set("Accept", string(*o.AcceptHeaderOverride))
	} else {
		req.Header.Set("Accept", "application/json;q=1, text/event-stream;q=0")
	}

	req.Header.Set("User-Agent", s.sdkConfiguration.UserAgent)
	if reqContentType != "" {
		req.Header.Set("Content-Type", reqContentType)
	}

	if err := utils.PopulateSecurity(ctx, req, s.sdkConfiguration.Security); err != nil {
		return nil, err
	}

	for k, v := range o.SetHeaders {
		req.Header.Set(k, v)
	}

	globalRetryConfig := s.sdkConfiguration.RetryConfig
	retryConfig := o.Retries
	if retryConfig == nil {
		if globalRetryConfig != nil {
			retryConfig = globalRetryConfig
		} else {
			retryConfig = retry.DefaultConfig()
		}
	}

	var httpRes *http.Response
	if retryConfig != nil {
		httpRes, err = utils.Retry(ctx, utils.Retries{
			Config:      retryConfig,
			StatusCodes: retry.StatusCodes(),
		}, func() (*http.Response, error) {
			if req.Body != nil && req.Body != http.NoBody && req.GetBody != nil {
				copyBody, err := req.GetBody()

				if err != nil {
					return nil, err
				}

				req.Body = copyBody
			}

			req, err = s.hooks.BeforeRequest(hooks.BeforeRequestContext{HookContext: hookCtx}, req)
			if err != nil {
				if retry.IsPermanentError(err) || retry.IsTemporaryError(err) {
					return nil, err
				}

				return nil, retry.Permanent(err)
			}

			httpRes, err := s.sdkConfiguration.Client.Do(req)
			if err != nil || httpRes == nil {
				if err != nil {
					err = fmt.Errorf(locales.ErrorSendingRequest, err)
				} else {
					err = fmt.Errorf(locales.ErrorSendingRequestNoResponse)
				}

				_, err = s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, nil, err)
			}
			return httpRes, err
		})

		if err != nil {
			return nil, err
		} else if utils.MatchStatusCodes([]string{"4XX", "5XX"}, httpRes.StatusCode) {
			_httpRes, err := s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, httpRes, nil)
			if err != nil {
				return nil, err
			} else if _httpRes != nil {
				httpRes = _httpRes
			}
		} else {
			httpRes, err = s.hooks.AfterSuccess(hooks.AfterSuccessContext{HookContext: hookCtx}, httpRes)
			if err != nil {
				return nil, err
			}
		}
	} else {
		req, err = s.hooks.BeforeRequest(hooks.BeforeRequestContext{HookContext: hookCtx}, req)
		if err != nil {
			return nil, err
		}

		httpRes, err = s.sdkConfiguration.Client.Do(req)
		if err != nil || httpRes == nil {
			if err != nil {
				err = fmt.Errorf(locales.ErrorSendingRequest, err)
			} else {
				err = fmt.Errorf(locales.ErrorSendingRequestNoResponse)
			}

			_, err = s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, nil, err)
			return nil, err
		} else if utils.MatchStatusCodes([]string{"4XX", "5XX"}, httpRes.StatusCode) {
			_httpRes, err := s.hooks.AfterError(hooks.AfterErrorContext{HookContext: hookCtx}, httpRes, nil)
			if err != nil {
				return nil, err
			} else if _httpRes != nil {
				httpRes = _httpRes
			}
		} else {
			httpRes, err = s.hooks.AfterSuccess(hooks.AfterSuccessContext{HookContext: hookCtx}, httpRes)
			if err != nil {
				return nil, err
			}
		}
	}

	switch {
	case httpRes.StatusCode == 200:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, err := utils.ConsumeRawBody(httpRes)
			if err != nil {
				return nil, err
			}

			var out components.ImageGenerationResponse
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, err
			}

			result := operations.CreateCreateImagesResponseImageGenerationResponse(out)
			return &result, nil
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `text/event-stream`):
			bodyReader := s.rootSDK.wrapIdleTimeout(httpRes.Body, s.rootSDK.resolveStreamIdleTimeout(o))
			out := stream.NewEventStream(ctx, bodyReader, func(se []byte) (components.ImageStreamingResponse, error) {
				var e components.ImageStreamingResponse
				if failure := streamError(se, httpRes); failure != nil {
					return e, failure
				}
				if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(se), &e, ""); err != nil {
					return components.ImageStreamingResponse{}, err
				}
				return e, nil
			}, "[DONE]", stream.WithCancel[components.ImageStreamingResponse](streamCancel))
			streamCancel = nil
			result := operations.CreateCreateImagesResponseEventStream(out)
			return &result, nil
		default:
			rawBody, err := utils.ConsumeRawBody(httpRes)
			if err != nil {
				return nil, err
			}
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 400:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.BadRequestResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 401:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.UnauthorizedResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 402:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.PaymentRequiredResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 403:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.ForbiddenResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 404:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.NotFoundResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 413:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.PayloadTooLargeResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 429:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.TooManyRequestsResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 500:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.InternalServerResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 502:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.BadGatewayResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 524:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.EdgeNetworkTimeoutResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode == 529:
		switch {
		case utils.MatchContentType(httpRes.Header.Get("Content-Type"), `application/json`):
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)

			var out sdkerrors.ProviderOverloadedResponseError
			if err := utils.UnmarshalJsonFromResponseBody(bytes.NewBuffer(rawBody), &out, ""); err != nil {
				return nil, sdkerrors.NewResponseValidationError(locales.ResponseDidNotMatchTheDeclaredErrorSchema, httpRes.StatusCode, string(rawBody), httpRes, err)
			}

			out.Body, out.RawResponse = string(rawBody), httpRes
			return nil, &out
		default:
			rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
			return nil, sdkerrors.NewAPIError(fmt.Sprintf(locales.UnknownContentTypeReceived, httpRes.Header.Get("Content-Type")), httpRes.StatusCode, string(rawBody), httpRes)
		}
	case httpRes.StatusCode >= 400 && httpRes.StatusCode < 500:
		rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
		return nil, sdkerrors.NewAPIError(locales.APIErrorOccurred, httpRes.StatusCode, string(rawBody), httpRes)
	case httpRes.StatusCode >= 500 && httpRes.StatusCode < 600:
		rawBody, _ := utils.ConsumeRawBodyPartial(httpRes)
		return nil, sdkerrors.NewAPIError(locales.APIErrorOccurred, httpRes.StatusCode, string(rawBody), httpRes)
	default:
		rawBody, err := utils.ConsumeRawBody(httpRes)
		if err != nil {
			return nil, err
		}
		return nil, sdkerrors.NewAPIError(locales.UnknownStatusCodeReturned, httpRes.StatusCode, string(rawBody), httpRes)
	}

}

type ImageEditRequest struct {
	Model          string
	Prompt         *string
	Images         []MultipartFile
	ImageArray     []MultipartFile
	Masks          []MultipartFile
	MaskArray      []MultipartFile
	InlineImages   []map[string]any
	ResponseFormat *string
	Stream         bool
	Extra          map[string]any
}

func prepareImageEdit(req ImageEditRequest, forceStream bool) (map[string]any, map[string]string, []MultipartFile, bool, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, nil, nil, false, fmt.Errorf(locales.NonEmptyStringRequired, "model")
	}
	hasMultipart := len(req.Images) > 0 || len(req.ImageArray) > 0
	hasMasks := len(req.Masks) > 0 || len(req.MaskArray) > 0
	if (len(req.Images) > 0 && len(req.ImageArray) > 0) || (hasMultipart && len(req.InlineImages) > 0) {
		return nil, nil, nil, false, errors.New(locales.ImageEditInputConflict)
	}
	if (len(req.Masks) > 0 && len(req.MaskArray) > 0) || (hasMasks && len(req.InlineImages) > 0) {
		return nil, nil, nil, false, errors.New(locales.ImageEditMaskConflict)
	}
	payload := map[string]any{}
	for k, v := range req.Extra {
		if v != nil {
			payload[k] = v
		}
	}
	payload["model"] = req.Model
	if req.Prompt != nil {
		payload["prompt"] = *req.Prompt
	}
	if req.ResponseFormat != nil {
		payload["response_format"] = *req.ResponseFormat
	}
	if forceStream {
		payload["stream"] = true
	} else if req.Stream {
		payload["stream"] = true
	}
	isStream, _ := payload["stream"].(bool)
	if rf, _ := payload["response_format"].(string); rf == "b64_json" && isStream {
		return nil, nil, nil, false, errors.New(locales.ImageEditStreamFormatConflict)
	}
	if len(req.InlineImages) > 0 {
		if isStream {
			return nil, nil, nil, false, errors.New(locales.ImageEditInlineStreamConflict)
		}
		if len(req.InlineImages) > 16 {
			return nil, nil, nil, false, errors.New(locales.ImageEditLimit)
		}
		payload["images"] = req.InlineImages
		return payload, nil, nil, false, nil
	}
	rawImages := req.Images
	imageField := "image"
	if len(req.ImageArray) > 0 {
		rawImages = req.ImageArray
		imageField = "image[]"
	} else if len(rawImages) > 1 {
		imageField = "image[]"
	}
	if len(rawImages) == 0 || len(rawImages) > 16 {
		return nil, nil, nil, false, errors.New(locales.ImageEditLimit)
	}
	totalBytes := 0
	files := make([]MultipartFile, 0, len(rawImages)+len(req.Masks)+len(req.MaskArray))
	for _, f := range rawImages {
		totalBytes += len(f.Content)
		if f.Field == "" {
			f.Field = imageField
		}
		files = append(files, f)
	}
	rawMasks := req.Masks
	maskField := "mask"
	if len(req.MaskArray) > 0 {
		rawMasks = req.MaskArray
		maskField = "mask[]"
	} else if len(rawMasks) > 1 {
		maskField = "mask[]"
	}
	for _, f := range rawMasks {
		totalBytes += len(f.Content)
		if f.Field == "" {
			f.Field = maskField
		}
		files = append(files, f)
	}
	if totalBytes > 32*1024*1024 {
		return nil, nil, nil, false, errors.New(locales.ImageEditLimit)
	}
	fields := make(map[string]string, len(payload))
	for k, v := range payload {
		if str, ok := v.(string); ok {
			fields[k] = str
			continue
		}
		raw, err := json.Marshal(v)
		if err != nil {
			return nil, nil, nil, false, err
		}
		fields[k] = string(raw)
	}
	return nil, fields, files, isStream, nil
}

func (s *Images) Edit(ctx context.Context, req ImageEditRequest, opts ...operations.Option) (json.RawMessage, error) {
	payload, fields, files, isStream, err := prepareImageEdit(req, false)
	if err != nil {
		return nil, err
	}
	if isStream {
		return nil, errors.New(locales.ImageEditUseStream)
	}
	if payload != nil {
		return s.rootSDK.sendJSON(ctx, "POST", "/images/edits", nil, "editImages", payload, opts)
	}
	_, answer, err := s.rootSDK.sendMultipart(ctx, "POST", "/images/edits", "editImages", fields, files, opts)
	if err != nil {
		return nil, err
	}
	return answer, nil
}

func (s *Images) EditStream(ctx context.Context, req ImageEditRequest, opts ...operations.Option) (*stream.EventStream[json.RawMessage], error) {
	payload, fields, files, _, err := prepareImageEdit(req, true)
	if err != nil {
		return nil, err
	}
	if payload != nil {
		return s.rootSDK.sendSSE(ctx, "POST", "/images/edits", "editImages", payload, opts)
	}
	return s.rootSDK.sendMultipartSSE(ctx, "POST", "/images/edits", "editImages", fields, files, opts)
}

func (s *Images) ListModels(ctx context.Context, opts ...operations.Option) (json.RawMessage, error) {
	return s.rootSDK.sendJSON(ctx, "GET", "/images/models", nil, "listImageModels", nil, opts)
}
