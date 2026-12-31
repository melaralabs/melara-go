// Package melara is the Go client for the Melara API.
package melara

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"github.com/melaralabs/melara-go/internal/locales"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/melaralabs/melara-go/internal/config"
	"github.com/melaralabs/melara-go/internal/globals"
	"github.com/melaralabs/melara-go/internal/hooks"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/retry"
)

// Version is the version of this module.
const Version = "0.2.0"

const connectTimeout = 10 * time.Second
const defaultStreamIdleTimeout = 5 * time.Minute

//go:embed endpoints.json
var endpoints []byte

const serverProduction = "production"

func defaultServerURL() string {
	var published struct {
		BaseURL string `json:"baseUrl"`
	}
	if err := json.Unmarshal(endpoints, &published); err != nil {
		panic(err)
	}
	return published.BaseURL
}

// HTTPClient provides an interface for supplying the SDK with a custom HTTP client
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// String provides a helper function to return a pointer to a string
func String(s string) *string { return &s }

// Bool provides a helper function to return a pointer to a bool
func Bool(b bool) *bool { return &b }

// Int provides a helper function to return a pointer to an int
func Int(i int) *int { return &i }

// Int64 provides a helper function to return a pointer to an int64
func Int64(i int64) *int64 { return &i }

// Float32 provides a helper function to return a pointer to a float32
func Float32(f float32) *float32 { return &f }

// Float64 provides a helper function to return a pointer to a float64
func Float64(f float64) *float64 { return &f }

// Pointer provides a helper function to return a pointer to a type
func Pointer[T any](v T) *T { return &v }

// Melara is a client for the Melara API.
type Melara struct {
	SDKVersion  string
	Chat        *Chat
	Responses   *Responses
	Embeddings  *Embeddings
	Models      *Models
	Images      *Images
	TTS         *TTS
	STT         *STT
	Realtime    *Realtime
	Guardrails  *Guardrails
	Search      *Search
	Videos      *Videos
	Batches     *Batches
	Rerank      *Rerank
	Decisions   *Decisions
	Extractions *Extractions
	Generations *Generations
	Tools       *Tools
	Messages    *Messages

	sdkConfiguration  config.SDKConfiguration
	hooks             *hooks.Hooks
	streamIdleTimeout *time.Duration
}

// SDKOption configures the client.
type SDKOption func(*Melara)

// WithServerURL allows providing an alternative server URL
func WithServerURL(serverURL string) SDKOption {
	return func(sdk *Melara) {
		sdk.sdkConfiguration.ServerURL = serverURL
	}
}

// WithClient allows the overriding of the default HTTP client used by the SDK
func WithClient(client HTTPClient) SDKOption {
	return func(sdk *Melara) {
		sdk.sdkConfiguration.Client = client
	}
}

// WithSecurity configures the SDK to use the provided security details
func WithSecurity(apiKey string) SDKOption {
	return func(sdk *Melara) {
		security := components.Security{APIKey: &apiKey}
		sdk.sdkConfiguration.Security = utils.AsSecuritySource(&security)
	}
}

// WithSecuritySource configures the SDK to invoke the Security Source function on each method call to determine authentication
func WithSecuritySource(security func(context.Context) (components.Security, error)) SDKOption {
	return func(sdk *Melara) {
		sdk.sdkConfiguration.Security = func(ctx context.Context) (interface{}, error) {
			return security(ctx)
		}
	}
}

// WithAppName names your app on every request.
func WithAppName(name string) SDKOption {
	return func(sdk *Melara) {
		sdk.sdkConfiguration.Globals.AppName = &name
	}
}

// WithAppURL gives your app's address on every request.
func WithAppURL(url string) SDKOption {
	return func(sdk *Melara) {
		sdk.sdkConfiguration.Globals.AppURL = &url
	}
}

// WithRetryConfig replaces the default retry rule; the strategy "none" turns retries off.
func WithRetryConfig(retryConfig retry.Config) SDKOption {
	return func(sdk *Melara) {
		sdk.sdkConfiguration.RetryConfig = &retryConfig
	}
}

// WithTimeout Optional request timeout applied to each operation
func WithTimeout(timeout time.Duration) SDKOption {
	return func(sdk *Melara) {
		sdk.sdkConfiguration.Timeout = &timeout
	}
}

// WithDefaultStreamIdleTimeout sets the default idle timeout between stream reads; <= 0 disables it.
func WithDefaultStreamIdleTimeout(timeout time.Duration) SDKOption {
	return func(sdk *Melara) {
		sdk.streamIdleTimeout = &timeout
	}
}

func defaultClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: connectTimeout, KeepAlive: 30 * time.Second}).DialContext
	return &http.Client{Transport: transport, CheckRedirect: keepKeyOnOneOrigin}
}

// A caller's *http.Client with no redirect rule of its own gets this one, on a copy.
func keepingKey(client HTTPClient) HTTPClient {
	own, ok := client.(*http.Client)
	if !ok || own == nil || own.CheckRedirect != nil {
		return client
	}
	copied := *own
	copied.CheckRedirect = keepKeyOnOneOrigin
	return &copied
}

// Keep the origin rule shared by credential restoration and removal.
func sameOrigin(from, to *url.URL) bool {
	asciiEqualFold := func(a, b string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range len(a) {
			ca, cb := a[i], b[i]
			if ca == cb {
				continue
			}
			if ca >= 'A' && ca <= 'Z' {
				ca += 'a' - 'A'
			}
			if cb >= 'A' && cb <= 'Z' {
				cb += 'a' - 'A'
			}
			if ca != cb {
				return false
			}
		}
		return true
	}
	sameHost := func(a, b string) bool {
		if a == "" || b == "" {
			return false
		}
		splitZone := func(host string) (string, string) {
			for i := range len(host) {
				if host[i] == '%' {
					return host[:i], host[i:]
				}
			}
			return host, ""
		}
		hostA, zoneA := splitZone(a)
		hostB, zoneB := splitZone(b)
		return asciiEqualFold(hostA, hostB) && zoneA == zoneB
	}
	port := func(address *url.URL) string {
		value := address.Port()
		if value == "" {
			if asciiEqualFold(address.Scheme, "http") {
				value = "80"
			} else if asciiEqualFold(address.Scheme, "https") {
				value = "443"
			}
		}
		if number, err := strconv.Atoi(value); err == nil {
			return strconv.Itoa(number)
		}
		return value
	}
	return sameHost(from.Hostname(), to.Hostname()) &&
		from.Scheme != "" && asciiEqualFold(from.Scheme, to.Scheme) && port(from) == port(to)
}

func keepKeyOnOneOrigin(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New(locales.StoppedAfterTooManyRedirects)
	}
	previous := via[len(via)-1]
	same := sameOrigin(previous.URL, req.URL)
	for _, name := range []string{"Authorization", "Proxy-Authorization", "Cookie", "X-API-Key"} {
		if !same || previous.Header.Get(name) == "" {
			req.Header.Del(name)
		}
	}
	if same && previous.Header.Get("Authorization") != "" && req.Header.Get("Authorization") == "" {
		req.Header.Set("Authorization", previous.Header.Get("Authorization"))
	}
	return nil
}

// New creates a client. The API key and base URL default to MELARA_API_KEY and MELARA_BASE_URL.
func New(opts ...SDKOption) *Melara {
	sdk := &Melara{
		SDKVersion: Version,
		sdkConfiguration: config.SDKConfiguration{
			UserAgent:         "melara-go/" + Version,
			SDKVersion:        Version,
			OpenAPIDocVersion: "1.0.0",
			Globals:           globals.Globals{},
			Server:            serverProduction,
			ServerList:        map[string]string{serverProduction: defaultServerURL()},
		},
		hooks: hooks.New(),
	}
	for _, opt := range opts {
		opt(sdk)
	}

	if sdk.sdkConfiguration.ServerURL == "" {
		sdk.sdkConfiguration.ServerURL = os.Getenv("MELARA_BASE_URL")
	}
	sdk.sdkConfiguration.FillGlobalsFromEnv()

	if sdk.sdkConfiguration.Security == nil {
		var envVarSecurity components.Security
		if utils.PopulateSecurityFromEnv(&envVarSecurity) {
			sdk.sdkConfiguration.Security = utils.AsSecuritySource(envVarSecurity)
		}
	}

	if sdk.sdkConfiguration.Client == nil {
		sdk.sdkConfiguration.Client = defaultClient()
	}

	sdk.sdkConfiguration.Client = keepingKey(sdk.sdkConfiguration.Client)

	sdk.sdkConfiguration = sdk.hooks.SDKInit(sdk.sdkConfiguration)

	sdk.Chat = newChat(sdk, sdk.sdkConfiguration, sdk.hooks)
	sdk.Responses = newResponses(sdk, sdk.sdkConfiguration, sdk.hooks)
	sdk.Embeddings = newEmbeddings(sdk, sdk.sdkConfiguration, sdk.hooks)
	sdk.Models = newModels(sdk, sdk.sdkConfiguration, sdk.hooks)
	sdk.Images = newImages(sdk, sdk.sdkConfiguration, sdk.hooks)
	sdk.TTS = newTTS(sdk, sdk.sdkConfiguration, sdk.hooks)
	sdk.STT = newSTT(sdk, sdk.sdkConfiguration, sdk.hooks)
	sdk.Realtime = &Realtime{sdk: sdk, ClientSecrets: &RealtimeClientSecrets{sdk}}
	sdk.Guardrails = &Guardrails{sdk}
	sdk.Search = &Search{sdk}
	sdk.Videos = &Videos{sdk}
	sdk.Batches = &Batches{sdk}
	sdk.Rerank = &Rerank{sdk}
	sdk.Decisions = &Decisions{sdk}
	sdk.Extractions = &Extractions{sdk}
	sdk.Generations = &Generations{sdk}
	sdk.Tools = &Tools{sdk}
	sdk.Messages = &Messages{sdk}

	return sdk
}
