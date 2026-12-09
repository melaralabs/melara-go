package melara

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/melaralabs/melara-go/internal/hooks"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/retry"
)

type spyHook struct {
	afterSuccessCalls int
	afterErrorCalls   int
	lastErrorStatus   int
}

func (h *spyHook) AfterSuccess(_ hooks.AfterSuccessContext, res *http.Response) (*http.Response, error) {
	h.afterSuccessCalls++
	return res, nil
}

func (h *spyHook) AfterError(_ hooks.AfterErrorContext, res *http.Response, err error) (*http.Response, error) {
	h.afterErrorCalls++
	if res != nil {
		h.lastErrorStatus = res.StatusCode
	}
	return res, err
}

func TestAfterErrorCalledOn4xx5xxWithRetriesEnabled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"code":403,"message":"route blocked"}}`))
	}))
	defer srv.Close()

	noRetry := retry.Config{Strategy: "none"}
	client := New(
		WithServerURL(srv.URL+"/v1"),
		WithSecurity("test-key"),
		WithRetryConfig(noRetry),
	)
	spy := &spyHook{}
	client.hooks.RegisterAfterSuccessHook(spy)
	client.hooks.RegisterAfterErrorHook(spy)

	_, err := client.Models.List(context.Background())
	var forbidden *sdkerrors.ForbiddenResponseError
	if !errors.As(err, &forbidden) {
		t.Fatalf("expected ForbiddenResponseError from Models.List, got %T: %v", err, err)
	}
	if spy.afterSuccessCalls != 0 {
		t.Fatalf("AfterSuccess must not run on 403 with retry config, got %d calls", spy.afterSuccessCalls)
	}
	if spy.afterErrorCalls != 1 || spy.lastErrorStatus != http.StatusForbidden {
		t.Fatalf("expected 1 AfterError(403), got calls=%d status=%d", spy.afterErrorCalls, spy.lastErrorStatus)
	}

	_, err = client.Search.Create(context.Background(), SearchRequest{Query: "melara"})
	if !errors.As(err, &forbidden) {
		t.Fatalf("expected ForbiddenResponseError from Search.Create, got %T: %v", err, err)
	}
	if spy.afterSuccessCalls != 0 {
		t.Fatalf("AfterSuccess must not run on Search 403, got %d calls", spy.afterSuccessCalls)
	}
	if spy.afterErrorCalls != 2 {
		t.Fatalf("expected 2 AfterError calls after Search 403, got %d", spy.afterErrorCalls)
	}

	_, err = client.Guardrails.List(context.Background(), "ws_123")
	if !errors.As(err, &forbidden) {
		t.Fatalf("expected ForbiddenResponseError from Guardrails.List, got %T: %v", err, err)
	}
	if spy.afterSuccessCalls != 0 {
		t.Fatalf("AfterSuccess must not run on Guardrails 403, got %d calls", spy.afterSuccessCalls)
	}
	if spy.afterErrorCalls != 3 {
		t.Fatalf("expected 3 AfterError calls after Guardrails 403, got %d", spy.afterErrorCalls)
	}
}

func TestModelsListIncludeMetadataQueryParam(t *testing.T) {
	var seenQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()

	client := New(WithServerURL(srv.URL+"/v1"), WithSecurity("test-key"))
	if _, err := client.Models.List(context.Background(), operations.WithIncludeMetadata(true)); err != nil {
		t.Fatalf("Models.List failed: %v", err)
	}
	if seenQuery != "include_metadata=true" {
		t.Fatalf("expected include_metadata=true query, got %q", seenQuery)
	}
}

func TestStreamErrorExpandedStatusMapping(t *testing.T) {
	res := &http.Response{StatusCode: http.StatusOK}
	cases := []struct {
		code   string
		assert func(error) bool
	}{
		{"404", func(err error) bool { var target *sdkerrors.NotFoundResponseError; return errors.As(err, &target) }},
		{"422", func(err error) bool {
			var target *sdkerrors.UnprocessableEntityResponseError
			return errors.As(err, &target)
		}},
		{"502", func(err error) bool { var target *sdkerrors.BadGatewayResponseError; return errors.As(err, &target) }},
		{"529", func(err error) bool {
			var target *sdkerrors.ProviderOverloadedResponseError
			return errors.As(err, &target)
		}},
	}
	for _, tc := range cases {
		frame := []byte(`{"data":{"error":{"code":` + tc.code + `,"message":"boom"}}}`)
		err := streamError(frame, res)
		if err == nil || !tc.assert(err) {
			t.Fatalf("code %s: unexpected mapped error %T (%v)", tc.code, err, err)
		}
	}
}

func TestRealtimeBrowserSubprotocolsValidation(t *testing.T) {
	protos, err := RealtimeBrowserSubprotocols("ek_live_secret_123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(protos) != 2 || protos[0] != "realtime" || protos[1] != "openai-insecure-api-key.ek_live_secret_123" {
		t.Fatalf("unexpected subprotocols: %#v", protos)
	}
	for _, bad := range []string{"", "has space", "has,comma", "line\nbreak", "semi;colon"} {
		if _, err := RealtimeBrowserSubprotocols(bad); err == nil {
			t.Fatalf("expected error for invalid secret %q", bad)
		}
	}
}

func TestRealtimeURLPreservesWSSchemeAndMapAPIErrorRejectsNonEnvelopeJSON(t *testing.T) {
	got, err := realtimeURL("ws://127.0.0.1:8080/v1", "voice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "ws://127.0.0.1:8080/v1/realtime?model=voice" {
		t.Fatalf("expected ws:// to stay ws://, got %q", got)
	}

	res := &http.Response{StatusCode: http.StatusBadGateway}
	mapped := mapAPIError(res, []byte(`{"message":"gateway timeout"}`))
	var badGw *sdkerrors.BadGatewayResponseError
	if errors.As(mapped, &badGw) {
		t.Fatalf("non-envelope JSON must not unmarshal into empty typed error: %#v", badGw)
	}
	var apiErr *sdkerrors.APIError
	if !errors.As(mapped, &apiErr) {
		t.Fatalf("expected fallback *sdkerrors.APIError, got %T", mapped)
	}

	frame := []byte(`{"data":{"error":{"code":"guardrail_blocked","message":"blocked"}}}`)
	streamMapped := streamError(frame, &http.Response{StatusCode: http.StatusOK})
	var forbidden *sdkerrors.ForbiddenResponseError
	if !errors.As(streamMapped, &forbidden) {
		t.Fatalf("expected ForbiddenResponseError for guardrail_blocked, got %T", streamMapped)
	}
}
