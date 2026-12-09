package melara_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/operations"
)

type passOn struct{ client *http.Client }

func (p passOn) Do(req *http.Request) (*http.Response, error) { return p.client.Do(req) }

type direct struct{}

func (direct) Do(req *http.Request) (*http.Response, error) {
	return http.DefaultTransport.RoundTrip(req)
}

func TestADayLongRetryAfterIsNotResent(t *testing.T) {
	for header, value := range map[string]string{"Retry-After": "604800", "Retry-After-Ms": "86400000", "retry-after": "1e400"} {
		first := refusal(429, `"rate_limit_exceeded"`)
		first.headers = map[string]string{header: value}
		g := newGateway(t, first)
		_ = listModels(g.client())
		if got := len(g.requests()); got != 1 {
			t.Errorf("%s %s: attempts = %d", header, value, got)
		}
	}
	first := refusal(429, `"rate_limit_exceeded"`)
	first.headers = map[string]string{"Retry-After": "86400"}
	g := newGateway(t, first)
	_ = listModels(g.client())
	if got := len(g.requests()); got != 1 {
		t.Errorf("86400: attempts = %d", got)
	}
}

func TestAClientThatWrapsTheUpgradeBodyGetsAClearError(t *testing.T) {
	s := newSession(t, chatTurn)
	client := melara.New(melara.WithServerURL(s.URL), melara.WithSecurity("k"),
		melara.WithClient(passOn{&http.Client{Timeout: 5 * time.Second}}))
	_, err := client.Realtime.Connect(deadline(t), "m")
	var failure *melara.RealtimeError
	if !errors.As(err, &failure) || failure.Code != http.StatusSwitchingProtocols {
		t.Fatalf("error = %v", err)
	}
}

func redirecting(t *testing.T, to func(self string) string, hits *atomic.Int32) *httptest.Server {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Redirect(w, r, to(server.URL), http.StatusTemporaryRedirect)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestACallersClientKeepsTheKeyOnOneOrigin(t *testing.T) {
	own := &http.Client{}
	for name, option := range map[string]melara.HTTPClient{"http client": own, "other client": direct{}} {
		elsewhere := newGateway(t, answer{status: 200, body: emptyList})
		var hits atomic.Int32
		server := redirecting(t, func(string) string { return elsewhere.URL + "/realtime" }, &hits)
		client := melara.New(melara.WithServerURL(server.URL), melara.WithSecurity("k"), melara.WithClient(option))
		_, _ = client.Realtime.Connect(deadline(t), "m")
		if name == "http client" {
			_ = listModels(client)
		}
		seen := elsewhere.requests()
		if len(seen) == 0 {
			t.Errorf("%s: the redirect was not followed", name)
		}
		for _, request := range seen {
			if request.header.Get("Authorization") != "" {
				t.Errorf("%s: the key reached another origin on %s", name, request.path)
			}
		}
	}
	if own.CheckRedirect != nil {
		t.Error("the caller's own client was changed")
	}
}

func TestACallersRedirectRuleIsKept(t *testing.T) {
	var hits atomic.Int32
	server := redirecting(t, func(self string) string { return self + "/again" }, &hits)
	own := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	_ = listModels(melara.New(melara.WithServerURL(server.URL), melara.WithSecurity("k"), melara.WithClient(own)))
	if got := hits.Load(); got != 1 {
		t.Errorf("requests = %d", got)
	}
}

func TestRealtimeRedirectsStopForACallersClient(t *testing.T) {
	for name, option := range map[string]melara.HTTPClient{"http client": &http.Client{}, "other client": direct{}} {
		var hits atomic.Int32
		server := redirecting(t, func(self string) string { return self + "/realtime" }, &hits)
		client := melara.New(melara.WithServerURL(server.URL), melara.WithSecurity("k"), melara.WithClient(option))
		_, err := client.Realtime.Connect(deadline(t), "m", operations.WithOperationTimeout(500*time.Millisecond))
		if got := hits.Load(); err == nil || got > 10 {
			t.Errorf("%s: requests = %d, error = %v", name, got, err)
		}
	}
}

func TestARedirectBackToTheFirstOriginDoesNotRestoreTheKey(t *testing.T) {
	for name, option := range map[string]melara.HTTPClient{"default client": nil, "http client": &http.Client{}} {
		initial := make(chan http.Header, 1)
		elsewhere := make(chan http.Header, 1)
		landed := make(chan http.Header, 1)
		record := func(ch chan<- http.Header, headers http.Header) {
			select {
			case ch <- headers:
			default:
			}
		}
		var first, other *httptest.Server
		other = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			record(elsewhere, r.Header.Clone())
			http.Redirect(w, r, first.URL+"/back", http.StatusTemporaryRedirect)
		}))
		first = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/back" {
				record(initial, r.Header.Clone())
				http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
				return
			}
			record(landed, r.Header.Clone())
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(emptyList))
		}))
		opts := []melara.SDKOption{melara.WithServerURL(first.URL), melara.WithSecurity("k")}
		if option != nil {
			opts = append(opts, melara.WithClient(option))
		}
		_, err := melara.New(opts...).Models.List(deadline(t), operations.WithSetHeaders(map[string]string{
			"X-API-Key": "custom", "Proxy-Authorization": "Basic custom", "Cookie": "session=custom",
		}))
		first.Close()
		other.Close()
		if err != nil {
			t.Errorf("%s: error = %v", name, err)
			continue
		}
		for _, stage := range []struct {
			name    string
			headers <-chan http.Header
			present bool
		}{
			{"initial", initial, true}, {"another origin", elsewhere, false}, {"back to origin", landed, false},
		} {
			select {
			case headers := <-stage.headers:
				for header, want := range map[string]string{
					"Authorization": "Bearer k", "X-API-Key": "custom", "Proxy-Authorization": "Basic custom", "Cookie": "session=custom",
				} {
					got := headers.Get(header)
					if (stage.present && got != want) || (!stage.present && got != "") {
						t.Errorf("%s %s: %s = %q", name, stage.name, header, got)
					}
				}
			case <-time.After(time.Second):
				t.Errorf("%s: %s was not reached", name, stage.name)
			}
		}
	}
}

func TestARedirectChainStopsAtTenRequests(t *testing.T) {
	for name, option := range map[string]melara.HTTPClient{"default client": nil, "http client": &http.Client{}} {
		var hits atomic.Int32
		server := redirecting(t, func(self string) string { return self + "/again" }, &hits)
		opts := []melara.SDKOption{melara.WithServerURL(server.URL), melara.WithSecurity("k")}
		if option != nil {
			opts = append(opts, melara.WithClient(option))
		}
		if _, err := melara.New(opts...).Models.List(deadline(t)); err == nil || hits.Load() != 10 {
			t.Errorf("%s: requests = %d, error = %v", name, hits.Load(), err)
		}
	}
}
