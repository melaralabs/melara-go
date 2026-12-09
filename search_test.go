package melara_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/retry"
)

const sampleSearchJSON = `{"object":"search","id":"srch_123","results":[{"title":"Example Result","url":"https://example.com/article","snippet":"Concise summary","date":"2026-12-01","last_updated":"2026-12-02","content":"Full page text","query_index":0}],"usage":{"queries":1,"content_pages":1,"cost":0.012}}`

func TestSearchCreateSingleAndMultiQuery(t *testing.T) {
	g := newGateway(t, answer{status: 200, body: sampleSearchJSON}, answer{status: 200, body: sampleSearchJSON})
	client := melara.New(
		melara.WithServerURL(g.URL+"/v1/"),
		melara.WithSecurity("search-key"),
		melara.WithAppName("SearchApp"),
		melara.WithAppURL("https://app.example"),
	)
	ctx := context.Background()

	res, err := client.Search.Create(ctx, melara.SearchRequest{
		Query:           "  melara web search  ",
		MaxResults:      melara.Int(5),
		IncludeDomains:  []string{" example.com "},
		ExcludeDomains:  []string{"spam.example"},
		Country:         melara.String("us"),
		Recency:         melara.String("week"),
		Topic:           melara.String("news"),
		SearchDepth:     melara.String("deep"),
		IncludeContent:  melara.Bool(true),
		MaxContentChars: melara.Int(2000),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Object != "search" || res.ID != "srch_123" || len(res.Results) != 1 || res.Usage.Queries != 1 || res.Usage.ContentPages != 1 || res.Usage.Cost != 0.012 {
		t.Fatalf("unexpected response: %+v", res)
	}
	r0 := res.Results[0]
	if r0.Title != "Example Result" || r0.URL != "https://example.com/article" || r0.Date == nil || *r0.Date != "2026-12-01" || r0.LastUpdated == nil || *r0.LastUpdated != "2026-12-02" || r0.Content == nil || *r0.Content != "Full page text" || r0.QueryIndex == nil || *r0.QueryIndex != 0 {
		t.Fatalf("unexpected result item: %+v", r0)
	}

	_, err = client.Search.Create(ctx, melara.SearchRequest{
		Queries:            []string{"first", "second"},
		SearchDomainFilter: []string{"docs.example.com"},
		TimeRange:          melara.String("month"),
	}, operations.WithServerURL(g.URL+"/proxy/v1/"))
	if err != nil {
		t.Fatalf("multi-query error: %v", err)
	}

	seen := g.requests()
	if len(seen) != 2 {
		t.Fatalf("requests = %d, want 2", len(seen))
	}
	if seen[0].method != "POST" || seen[0].path != "/v1/search" {
		t.Errorf("req 0 = %s %s", seen[0].method, seen[0].path)
	}
	if seen[1].path != "/proxy/v1/search" {
		t.Errorf("req 1 path = %s, want /proxy/v1/search", seen[1].path)
	}
	if seen[0].header.Get("Authorization") != "Bearer search-key" ||
		seen[0].header.Get("X-Melara-App-Name") != "SearchApp" ||
		seen[0].header.Get("X-Melara-App-Url") != "https://app.example" {
		t.Errorf("req 0 headers = %v", seen[0].header)
	}
	want0 := `{"query":"melara web search","max_results":5,"include_domains":["example.com"],"exclude_domains":["spam.example"],"country":"US","recency":"week","topic":"news","search_depth":"deep","include_content":true,"max_content_chars":2000}`
	if !sameJSON(seen[0].body, want0) {
		t.Errorf("req 0 body = %s, want %s", seen[0].body, want0)
	}
	want1 := `{"query":["first","second"],"search_domain_filter":["docs.example.com"],"time_range":"month"}`
	if !sameJSON(seen[1].body, want1) {
		t.Errorf("req 1 body = %s, want %s", seen[1].body, want1)
	}
}

func TestSearchAcceptsEmptyZeroNullableAndCyrillicRunes(t *testing.T) {
	emptyJSON := `{"object":"search","id":"srch_zero","results":[],"usage":{"queries":1,"content_pages":0,"cost":0}}`
	nullableJSON := `{"object":"search","id":"srch_nulls","results":[{"title":"Minimal","url":"https://example.com","snippet":"S"},{"title":"Nulls","url":"https://example.com/2","snippet":"S2","date":null,"last_updated":null,"content":null,"query_index":0}],"usage":{"queries":2,"content_pages":0,"cost":0.02}}`
	g := newGateway(t, answer{status: 200, body: emptyJSON}, answer{status: 200, body: nullableJSON})
	client := melara.New(melara.WithServerURL(g.URL+"/v1"), melara.WithSecurity("k"))
	ctx := context.Background()

	cyrillic := strings.Repeat("\u043f", 2048)
	res0, err := client.Search.Create(ctx, melara.SearchRequest{
		Query:           cyrillic,
		MaxResults:      melara.Int(1),
		MaxContentChars: melara.Int(200),
		IncludeDomains:  []string{"\u043f\u0440\u0438\u043c\u0435\u0440.\u0440\u0444"},
		ExcludeDomains:  []string{},
		Country:         melara.String("ru"),
	})
	if err != nil || res0.Usage.Cost != 0 || len(res0.Results) != 0 {
		t.Fatalf("cyrillic/empty res=%+v err=%v", res0, err)
	}

	res1, err := client.Search.Create(ctx, melara.SearchRequest{
		Queries:         []string{"q1", "q2", "q3", "q4", "q5"},
		MaxResults:      melara.Int(20),
		MaxContentChars: melara.Int(16000),
	})
	if err != nil || len(res1.Results) != 2 || res1.Results[1].QueryIndex == nil || *res1.Results[1].QueryIndex != 0 {
		t.Fatalf("nullable res=%+v err=%v", res1, err)
	}

	seen := g.requests()
	if !strings.Contains(seen[0].body, `"exclude_domains":[]`) || !strings.Contains(seen[0].body, `"country":"RU"`) {
		t.Errorf("expected explicit empty exclude_domains and uppercased country, got %s", seen[0].body)
	}
}

func TestSearchRefusalAndNon2xxKeepsStatusWithoutRetry(t *testing.T) {
	short := retry.Config{
		Strategy: "backoff",
		Backoff:  &retry.BackoffStrategy{InitialInterval: 1, MaxInterval: 2, Exponent: 1, MaxElapsedTime: 10},
	}
	for _, tc := range []struct {
		status int
		code   string
	}{
		{302, "redirect"},
		{402, "no_credits"},
		{403, "domain_not_allowed"},
		{400, "invalid_request"},
	} {
		g := newGateway(t, refusal(tc.status, `"`+tc.code+`"`))
		client := melara.New(melara.WithServerURL(g.URL+"/v1"), melara.WithSecurity("k"))
		_, err := client.Search.Create(context.Background(), melara.SearchRequest{Query: "hello"}, operations.WithRetries(short))
		var failure *sdkerrors.APIError
		if !errors.As(err, &failure) || failure.StatusCode != tc.status || !strings.Contains(failure.Body, tc.code) {
			t.Fatalf("status %d err = %v", tc.status, err)
		}
		if len(g.requests()) != 1 {
			t.Errorf("status %d retried (%d calls)", tc.status, len(g.requests()))
		}
	}
}

func TestSearchRetriesTransientStatuses(t *testing.T) {
	short := retry.Config{
		Strategy: "backoff",
		Backoff:  &retry.BackoffStrategy{InitialInterval: 1, MaxInterval: 2, Exponent: 1, MaxElapsedTime: 50},
	}
	for _, status := range []int{429, 503} {
		g := newGateway(t, refusal(status, `"busy"`), answer{status: 200, body: sampleSearchJSON})
		client := melara.New(melara.WithServerURL(g.URL+"/v1"), melara.WithSecurity("k"))
		res, err := client.Search.Create(context.Background(), melara.SearchRequest{Query: "hello"}, operations.WithRetries(short))
		if err != nil || res.ID != "srch_123" {
			t.Fatalf("status %d res=%+v err=%v", status, res, err)
		}
		if len(g.requests()) != 2 {
			t.Errorf("status %d calls = %d, want 2", status, len(g.requests()))
		}
	}
}

func TestSearchRejectsMalformedResponseWithValidationError(t *testing.T) {
	badPayloads := []string{
		"not-json",
		`{"object":"other","id":"srch_1","results":[],"usage":{"queries":1,"content_pages":0,"cost":0}}`,
		`{"object":"search","id":"","results":[],"usage":{"queries":1,"content_pages":0,"cost":0}}`,
		`{"object":"search","id":"srch_1","results":[]}`,
		`{"object":"search","id":"srch_1","results":[],"usage":null}`,
		`{"object":"search","id":"srch_1","results":[],"usage":{}}`,
		`{"object":"search","id":"srch_1","results":[{}],"usage":{"queries":1,"content_pages":0,"cost":0}}`,
	}
	for _, body := range badPayloads {
		g := newGateway(t, answer{status: 200, body: body})
		client := melara.New(melara.WithServerURL(g.URL+"/v1"), melara.WithSecurity("k"))
		_, err := client.Search.Create(context.Background(), melara.SearchRequest{Query: "hello"})
		var validationErr *sdkerrors.ResponseValidationError
		if !errors.As(err, &validationErr) || validationErr.StatusCode != 200 || validationErr.Body != body {
			t.Errorf("body %q err = %T %v, want *sdkerrors.ResponseValidationError", body, err, err)
		}
	}
}

func TestSearchRespectsCancelledContextAndConcurrentCalls(t *testing.T) {
	g := newGateway(t, answer{status: 200, body: sampleSearchJSON})
	client := melara.New(melara.WithServerURL(g.URL+"/v1"), melara.WithSecurity("k"))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.Search.Create(ctx, melara.SearchRequest{Query: "hello"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := client.Search.Create(context.Background(), melara.SearchRequest{Query: "concurrent"})
			if err != nil {
				errs <- err
				return
			}
			if res.ID != "srch_123" {
				errs <- errors.New("unexpected search id")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent search failed: %v", err)
	}
}

func TestSearchRejectsInvalidInputsBeforeSending(t *testing.T) {
	tooManyDomains := make([]string, 21)
	for i := range tooManyDomains {
		tooManyDomains[i] = "example.com"
	}
	cases := []melara.SearchRequest{
		{},
		{Query: "   "},
		{Query: strings.Repeat("a", 2049)},
		{Query: strings.Repeat("\u043f", 2049)},
		{Query: "one", Queries: []string{"two"}},
		{Queries: []string{}},
		{Queries: []string{"ok", "  "}},
		{Queries: []string{"1", "2", "3", "4", "5", "6"}},
		{Query: "ok", IncludeDomains: []string{"a.com"}, SearchDomainFilter: []string{"b.com"}},
		{Query: "ok", IncludeDomains: []string{}, SearchDomainFilter: []string{"b.com"}},
		{Query: "ok", Recency: melara.String("day"), TimeRange: melara.String("week")},
		{Query: "ok", MaxResults: melara.Int(0)},
		{Query: "ok", MaxResults: melara.Int(21)},
		{Query: "ok", MaxContentChars: melara.Int(199)},
		{Query: "ok", MaxContentChars: melara.Int(16001)},
		{Query: "ok", Country: melara.String("USA")},
		{Query: "ok", Country: melara.String("12")},
		{Query: "ok", Topic: melara.String("invalid")},
		{Query: "ok", SearchDepth: melara.String("ultra")},
		{Query: "ok", IncludeDomains: tooManyDomains},
	}
	g := newGateway(t, answer{status: 200, body: sampleSearchJSON})
	client := melara.New(melara.WithServerURL(g.URL+"/v1"), melara.WithSecurity("k"))
	for i, req := range cases {
		if _, err := client.Search.Create(context.Background(), req); err == nil {
			t.Errorf("case %d accepted invalid request: %+v", i, req)
		}
	}
	if len(g.requests()) != 0 {
		t.Errorf("invalid inputs sent %d requests", len(g.requests()))
	}
}
