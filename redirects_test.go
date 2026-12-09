package melara

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func keysAlong(t *testing.T, addresses ...string) (kept []bool, err error) {
	t.Helper()
	var via []*http.Request
	for _, address := range addresses {
		req, newErr := http.NewRequest(http.MethodGet, address, nil)
		if newErr != nil {
			t.Fatal(newErr)
		}
		if len(via) == 0 {
			req.Header.Set("Authorization", "Bearer k")
		} else {
			req.Header = via[len(via)-1].Header.Clone()
			if err = keepKeyOnOneOrigin(req, via); err != nil {
				return kept, err
			}
			kept = append(kept, req.Header.Get("Authorization") != "")
		}
		via = append(via, req)
	}
	return kept, nil
}

func TestTheKeyFollowsARedirectOnlyOnOneOrigin(t *testing.T) {
	for name, test := range map[string]struct {
		chain []string
		kept  []bool
	}{
		"same origin":               {[]string{"https://h/a", "https://h/b"}, []bool{true}},
		"ascii case only host":      {[]string{"https://example.com/a", "https://EXAMPLE.COM/b"}, []bool{true}},
		"default port written out":  {[]string{"https://h/a", "https://h:443/b"}, []bool{true}},
		"zero-padded default port":  {[]string{"https://h:443/a", "https://h:0443/b"}, []bool{true}},
		"unicode sigma host":        {[]string{"https://\u03c3.example/a", "https://\u03c2.example/b"}, []bool{false}},
		"unicode kelvin host":       {[]string{"https://k.example/a", "https://\u212a.example/b"}, []bool{false}},
		"unicode long s host":       {[]string{"https://s.example/a", "https://\u017f.example/b"}, []bool{false}},
		"ipv6 same zone host case":  {[]string{"https://[fe80::1%25eth0]/a", "https://[FE80::1%25eth0]/b"}, []bool{true}},
		"ipv6 zone case mismatch":   {[]string{"https://[fe80::1%25eth0]/a", "https://[fe80::1%25ETH0]/b"}, []bool{false}},
		"http to https":             {[]string{"http://h/a", "https://h/b"}, []bool{false}},
		"https to http":             {[]string{"https://h/a", "http://h/b"}, []bool{false}},
		"another host":              {[]string{"https://h/a", "https://other/b"}, []bool{false}},
		"another port":              {[]string{"http://h:1/a", "http://h:2/b"}, []bool{false}},
		"a subdomain":               {[]string{"https://h/a", "https://sub.h/b"}, []bool{false}},
		"back to the first origin":  {[]string{"https://h/a", "https://other/b", "https://h/c"}, []bool{false, false}},
		"upgrade, then downgrade":   {[]string{"http://h/a", "https://h/b", "http://h/c"}, []bool{false, false}},
		"upgrade, then the same":    {[]string{"http://h/a", "https://h/b", "https://h/c"}, []bool{false, false}},
		"downgrade, then the first": {[]string{"https://h/a", "http://h/b", "https://h/c"}, []bool{false, false}},
	} {
		kept, err := keysAlong(t, test.chain...)
		if err != nil || len(kept) != len(test.kept) {
			t.Errorf("%s: kept = %v, error = %v", name, kept, err)
			continue
		}
		for i := range kept {
			if kept[i] != test.kept[i] {
				t.Errorf("%s: kept = %v, want %v", name, kept, test.kept)
				break
			}
		}
	}
}

func TestTheKeySurvivesACaseOnlyHostnameRedirect(t *testing.T) {
	from, err := http.NewRequest(http.MethodGet, "https://example.com/start", nil)
	if err != nil {
		t.Fatal(err)
	}
	from.Header.Set("Authorization", "Bearer k")
	to, err := http.NewRequest(http.MethodGet, "https://EXAMPLE.COM/next", nil)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate net/http stripping Authorization before CheckRedirect on a case-only host hop.
	if err := keepKeyOnOneOrigin(to, []*http.Request{from}); err != nil {
		t.Fatal(err)
	}
	if got := to.Header.Get("Authorization"); got != "Bearer k" {
		t.Fatalf("restored key = %q, want %q", got, "Bearer k")
	}

	landed := make(chan string, 1)
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/next" {
			select {
			case landed <- r.Header.Get("Authorization"):
			default:
			}
			return
		}
		port := strings.TrimPrefix(server.URL, "http://127.0.0.1")
		http.Redirect(w, r, "http://LOCALHOST"+port+"/next", http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	port := strings.TrimPrefix(server.URL, "http://127.0.0.1")
	req, err := http.NewRequest(http.MethodGet, "http://localhost"+port+"/start", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer k")
	client := defaultClient()
	client.Timeout = 3 * time.Second
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	select {
	case key := <-landed:
		if key != "Bearer k" {
			t.Errorf("key = %q", key)
		}
	case <-time.After(time.Second):
		t.Fatal("the uppercase-host redirect did not reach the server")
	}
}

func TestARedirectChainEndsAtTenRequests(t *testing.T) {
	chain := make([]string, 11)
	for i := range chain {
		chain[i] = "https://h/a"
	}
	kept, err := keysAlong(t, chain...)
	if err == nil || len(kept) != 9 {
		t.Errorf("kept = %d hops, error = %v", len(kept), err)
	}
}
