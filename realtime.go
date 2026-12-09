package melara

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/melaralabs/melara-go/internal/hooks"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
)

const (
	realtimeOpenTimeout = 10 * time.Second
	realtimeReadLimit   = 1 << 20
)

type Realtime struct {
	sdk           *Melara
	ClientSecrets *RealtimeClientSecrets
}

type RealtimeEvent = map[string]any

type RealtimeError struct {
	Code    int
	Reason  string
	message string
}

func (e *RealtimeError) Error() string { return e.message }

type RealtimeConnection struct{ socket *websocket.Conn }

func realtimeURL(base, model string) (string, error) {
	parsed, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	scheme := "wss"
	if parsed.Scheme == "http" || parsed.Scheme == "ws" {
		scheme = "ws"
	}
	target := url.URL{Scheme: scheme, User: parsed.User, Host: parsed.Host,
		Path: strings.TrimRight(parsed.Path, "/") + "/realtime", RawQuery: url.Values{"model": {model}}.Encode()}
	return target.String(), nil
}

func (r *Realtime) Connect(ctx context.Context, model string, opts ...operations.Option) (*RealtimeConnection, error) {
	o, base, err := r.sdk.callOptions(opts)
	if err != nil {
		return nil, err
	}
	target, err := realtimeURL(base, model)
	if err != nil {
		return nil, err
	}
	// This request is never sent: it collects the key and the hooks' headers for the socket upgrade.
	req, err := r.sdk.newRequest(ctx, "GET", base, nil, o)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer")) == "" {
		return nil, &RealtimeError{message: locales.RealtimeAPIKeyMissing}
	}
	hookCtx := r.sdk.hookContext(ctx, "createRealtimeSession", base)
	req, err = r.sdk.hooks.BeforeRequest(hooks.BeforeRequestContext{HookContext: hookCtx}, req)
	if err != nil {
		return nil, err
	}
	req.Header.Del("Accept")
	dial := &websocket.DialOptions{HTTPHeader: req.Header, Subprotocols: []string{"realtime"}}
	dial.HTTPClient = dialClient(r.sdk.sdkConfiguration.Client)
	limit := realtimeOpenTimeout
	if timeout := cmp.Or(o.Timeout, r.sdk.sdkConfiguration.Timeout); timeout != nil {
		limit = *timeout
	}
	opening, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	socket, res, err := websocket.Dial(opening, target, dial)
	if err != nil {
		var refusal *RealtimeError
		if errors.As(err, &refusal) {
			return nil, refusal
		}
		if res != nil && res.StatusCode != http.StatusSwitchingProtocols {
			return nil, &RealtimeError{Code: res.StatusCode, message: fmt.Sprintf(locales.RealtimeRefused, res.StatusCode)}
		}
		return nil, err
	}
	socket.SetReadLimit(realtimeReadLimit)
	return &RealtimeConnection{socket: socket}, nil
}

func (c *RealtimeConnection) Send(ctx context.Context, event any) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	if err := c.socket.Write(ctx, websocket.MessageText, data); err != nil {
		return closedSession(err)
	}
	return nil
}

func (c *RealtimeConnection) Receive(ctx context.Context) (RealtimeEvent, error) {
	for {
		kind, data, err := c.socket.Read(ctx)
		if err != nil {
			return nil, closedSession(err)
		}
		var event RealtimeEvent
		if kind != websocket.MessageText || json.Unmarshal(data, &event) != nil {
			continue
		}
		if _, typed := event["type"].(string); typed {
			return event, nil
		}
	}
}

func (c *RealtimeConnection) Close() error { return c.socket.Close(websocket.StatusNormalClosure, "") }

type roundTrip func(*http.Request) (*http.Response, error)

func (send roundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	res, err := send(req)
	if err != nil || res.StatusCode != http.StatusSwitchingProtocols {
		return res, err
	}
	if _, writable := res.Body.(io.ReadWriteCloser); !writable {
		_ = res.Body.Close()
		return nil, &RealtimeError{Code: res.StatusCode, message: locales.RealtimeBodyWrapped}
	}
	return res, nil
}

// The socket library wants an *http.Client; a caller's own client still carries the upgrade.
func dialClient(client HTTPClient) *http.Client {
	if plain, ok := client.(*http.Client); ok {
		return plain
	}
	return &http.Client{Transport: roundTrip(client.Do), CheckRedirect: keepKeyOnOneOrigin}
}

// A normal close is the end of the stream (io.EOF); anything else keeps its code and reason.
func closedSession(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	closed := websocket.CloseError{Code: websocket.StatusAbnormalClosure}
	errors.As(err, &closed)
	if closed.Code == websocket.StatusNormalClosure || closed.Code == websocket.StatusGoingAway {
		return io.EOF
	}
	return &RealtimeError{Code: int(closed.Code), Reason: closed.Reason,
		message: fmt.Sprintf(locales.RealtimeClosed, closed.Code, closed.Reason)}
}

type RealtimeClientSecrets struct{ sdk *Melara }

type RealtimeClientSecret struct {
	Value     string
	URL       string
	ExpiresAt *int64
}

func (s *RealtimeClientSecrets) Create(ctx context.Context, model string, expiresAfterSeconds int,
	opts ...operations.Option) (*RealtimeClientSecret, error) {
	o, base, err := s.sdk.callOptions(opts)
	if err != nil {
		return nil, err
	}
	target, err := url.JoinPath(base, "/realtime/client_secrets")
	if err != nil {
		return nil, err
	}
	body := map[string]any{"session": map[string]string{"type": "realtime", "model": model}}
	if expiresAfterSeconds != 0 {
		body["expires_after"] = map[string]any{"anchor": "created_at", "seconds": expiresAfterSeconds}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := s.sdk.newRequest(ctx, "POST", target, payload, o)
	if err != nil {
		return nil, err
	}
	hookCtx := s.sdk.hookContext(ctx, "createRealtimeClientSecret", base)
	res, answer, err := s.sdk.exchange(ctx, hookCtx, req, o, nil, nil)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		return nil, mapAPIError(res, answer)
	}
	var created struct {
		Value     string `json:"value"`
		ExpiresAt *int64 `json:"expires_at"`
	}
	if res.StatusCode >= 300 || json.Unmarshal(answer, &created) != nil || created.Value == "" {
		return nil, sdkerrors.NewAPIError(locales.APIErrorOccurred, res.StatusCode, string(answer), res)
	}
	address, err := realtimeURL(base, model)
	if err != nil {
		return nil, err
	}
	return &RealtimeClientSecret{Value: created.Value, URL: address, ExpiresAt: created.ExpiresAt}, nil
}

// RealtimeBrowserSubprotocols builds browser WebSocket subprotocols for a client secret.
func RealtimeBrowserSubprotocols(clientSecret string) ([]string, error) {
	if clientSecret == "" {
		return nil, errors.New(locales.RealtimeClientSecretInvalid)
	}
	for i := range len(clientSecret) {
		ch := clientSecret[i]
		if ch <= 0x20 || ch >= 0x7f || ch == ',' || ch == '"' || ch == ';' {
			return nil, errors.New(locales.RealtimeClientSecretInvalid)
		}
	}
	return []string{"realtime", "openai-insecure-api-key." + clientSecret}, nil
}
