package melara

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/retry"
)

// Search calls Melara's paid web search endpoint (POST /v1/search).
type Search struct{ sdk *Melara }

type SearchRequest struct {
	// Query sends a single search query. Set either Query or Queries, not both.
	Query string
	// Queries sends 1 to 5 search queries in one request. Set either Query or Queries, not both.
	Queries            []string
	MaxResults         *int
	IncludeDomains     []string
	SearchDomainFilter []string
	ExcludeDomains     []string
	Country            *string
	Recency            *string
	TimeRange          *string
	Topic              *string
	SearchDepth        *string
	IncludeContent     *bool
	MaxContentChars    *int
}

type SearchResult struct {
	Title       string  `json:"title"`
	URL         string  `json:"url"`
	Snippet     string  `json:"snippet"`
	Date        *string `json:"date,omitempty"`
	LastUpdated *string `json:"last_updated,omitempty"`
	Content     *string `json:"content,omitempty"`
	QueryIndex  *int    `json:"query_index,omitempty"`
}

type SearchUsage struct {
	Queries      int     `json:"queries"`
	ContentPages int     `json:"content_pages"`
	Cost         float64 `json:"cost"`
}

type SearchResponse struct {
	Object  string         `json:"object"`
	ID      string         `json:"id"`
	Results []SearchResult `json:"results"`
	Usage   SearchUsage    `json:"usage"`
}

type wireSearchResult struct {
	Title       *string `json:"title"`
	URL         *string `json:"url"`
	Snippet     *string `json:"snippet"`
	Date        *string `json:"date"`
	LastUpdated *string `json:"last_updated"`
	Content     *string `json:"content"`
	QueryIndex  *int    `json:"query_index"`
}

type wireSearchUsage struct {
	Queries      *int     `json:"queries"`
	ContentPages *int     `json:"content_pages"`
	Cost         *float64 `json:"cost"`
}

type wireSearchResponse struct {
	Object  *string            `json:"object"`
	ID      *string            `json:"id"`
	Results []wireSearchResult `json:"results"`
	Usage   *wireSearchUsage   `json:"usage"`
}

func isValidSearchTimeRange(v string) bool {
	return v == "day" || v == "week" || v == "month" || v == "year"
}

func isValidSearchTopic(v string) bool {
	return v == "general" || v == "news" || v == "finance"
}

func isValidSearchDepth(v string) bool {
	return v == "basic" || v == "deep"
}

func isASCIIAlpha2(v string) bool {
	if len(v) != 2 {
		return false
	}
	for i := range 2 {
		c := v[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')) {
			return false
		}
	}
	return true
}

func validateDomainList(name string, domains []string) ([]string, error) {
	if len(domains) > 20 {
		return nil, fmt.Errorf(locales.InvalidValueFor, name, domains)
	}
	cleaned := make([]string, 0, len(domains))
	for _, d := range domains {
		trimmed := strings.TrimSpace(d)
		if trimmed == "" {
			return nil, fmt.Errorf(locales.InvalidValueFor, name, domains)
		}
		cleaned = append(cleaned, trimmed)
	}
	return cleaned, nil
}

func (r SearchRequest) toWireBody() (map[string]any, error) {
	hasSingle := r.Query != ""
	hasMulti := r.Queries != nil
	if hasSingle == hasMulti {
		return nil, fmt.Errorf(locales.InvalidValueFor, "query", locales.SearchQueryExclusive)
	}
	body := make(map[string]any, 11)
	if hasSingle {
		trimmed := strings.TrimSpace(r.Query)
		if trimmed == "" || utf8.RuneCountInString(trimmed) > 2048 {
			return nil, fmt.Errorf(locales.InvalidValueFor, "query", r.Query)
		}
		body["query"] = trimmed
	} else {
		if len(r.Queries) == 0 || len(r.Queries) > 5 {
			return nil, fmt.Errorf(locales.InvalidValueFor, "queries", len(r.Queries))
		}
		cleaned := make([]string, 0, len(r.Queries))
		for _, q := range r.Queries {
			trimmed := strings.TrimSpace(q)
			if trimmed == "" || utf8.RuneCountInString(trimmed) > 2048 {
				return nil, fmt.Errorf(locales.InvalidValueFor, "queries", q)
			}
			cleaned = append(cleaned, trimmed)
		}
		body["query"] = cleaned
	}

	if r.IncludeDomains != nil && r.SearchDomainFilter != nil {
		return nil, fmt.Errorf(locales.InvalidValueFor, "include_domains", locales.SearchIncludeDomainsConflict)
	}
	if r.Recency != nil && r.TimeRange != nil {
		return nil, fmt.Errorf(locales.InvalidValueFor, "recency", locales.SearchRecencyConflict)
	}

	if r.MaxResults != nil {
		if *r.MaxResults < 1 || *r.MaxResults > 20 {
			return nil, fmt.Errorf(locales.InvalidValueFor, "max_results", *r.MaxResults)
		}
		body["max_results"] = *r.MaxResults
	}
	if r.IncludeDomains != nil {
		domains, err := validateDomainList("include_domains", r.IncludeDomains)
		if err != nil {
			return nil, err
		}
		body["include_domains"] = domains
	}
	if r.SearchDomainFilter != nil {
		domains, err := validateDomainList("search_domain_filter", r.SearchDomainFilter)
		if err != nil {
			return nil, err
		}
		body["search_domain_filter"] = domains
	}
	if r.ExcludeDomains != nil {
		domains, err := validateDomainList("exclude_domains", r.ExcludeDomains)
		if err != nil {
			return nil, err
		}
		body["exclude_domains"] = domains
	}
	if r.Country != nil {
		if !isASCIIAlpha2(*r.Country) {
			return nil, fmt.Errorf(locales.InvalidValueFor, "country", *r.Country)
		}
		body["country"] = strings.ToUpper(*r.Country)
	}
	if r.Recency != nil {
		if !isValidSearchTimeRange(*r.Recency) {
			return nil, fmt.Errorf(locales.InvalidValueFor, "recency", *r.Recency)
		}
		body["recency"] = *r.Recency
	}
	if r.TimeRange != nil {
		if !isValidSearchTimeRange(*r.TimeRange) {
			return nil, fmt.Errorf(locales.InvalidValueFor, "time_range", *r.TimeRange)
		}
		body["time_range"] = *r.TimeRange
	}
	if r.Topic != nil {
		if !isValidSearchTopic(*r.Topic) {
			return nil, fmt.Errorf(locales.InvalidValueFor, "topic", *r.Topic)
		}
		body["topic"] = *r.Topic
	}
	if r.SearchDepth != nil {
		if !isValidSearchDepth(*r.SearchDepth) {
			return nil, fmt.Errorf(locales.InvalidValueFor, "search_depth", *r.SearchDepth)
		}
		body["search_depth"] = *r.SearchDepth
	}
	if r.IncludeContent != nil {
		body["include_content"] = *r.IncludeContent
	}
	if r.MaxContentChars != nil {
		if *r.MaxContentChars < 200 || *r.MaxContentChars > 16000 {
			return nil, fmt.Errorf(locales.InvalidValueFor, "max_content_chars", *r.MaxContentChars)
		}
		body["max_content_chars"] = *r.MaxContentChars
	}
	return body, nil
}

func decodeSearchResponse(answer []byte) (*SearchResponse, error) {
	var wire wireSearchResponse
	if err := json.Unmarshal(answer, &wire); err != nil {
		return nil, err
	}
	if wire.Object == nil || *wire.Object != "search" || wire.ID == nil || *wire.ID == "" || wire.Results == nil {
		return nil, errors.New(locales.ResponseValidationFailed)
	}
	if wire.Usage == nil || wire.Usage.Queries == nil || wire.Usage.ContentPages == nil || wire.Usage.Cost == nil {
		return nil, errors.New(locales.ResponseValidationFailed)
	}
	if math.IsNaN(*wire.Usage.Cost) || math.IsInf(*wire.Usage.Cost, 0) {
		return nil, errors.New(locales.ResponseValidationFailed)
	}
	results := make([]SearchResult, len(wire.Results))
	for i, item := range wire.Results {
		if item.Title == nil || item.URL == nil || item.Snippet == nil {
			return nil, errors.New(locales.ResponseValidationFailed)
		}
		results[i] = SearchResult{
			Title:       *item.Title,
			URL:         *item.URL,
			Snippet:     *item.Snippet,
			Date:        item.Date,
			LastUpdated: item.LastUpdated,
			Content:     item.Content,
			QueryIndex:  item.QueryIndex,
		}
	}
	return &SearchResponse{
		Object:  *wire.Object,
		ID:      *wire.ID,
		Results: results,
		Usage: SearchUsage{
			Queries:      *wire.Usage.Queries,
			ContentPages: *wire.Usage.ContentPages,
			Cost:         *wire.Usage.Cost,
		},
	}, nil
}

func (s *Search) Create(ctx context.Context, request SearchRequest, opts ...operations.Option) (*SearchResponse, error) {
	wireBody, err := request.toWireBody()
	if err != nil {
		return nil, err
	}
	o, base, err := s.sdk.callOptions(opts)
	if err != nil {
		return nil, err
	}
	target, err := url.JoinPath(base, "/search")
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(wireBody)
	if err != nil {
		return nil, err
	}
	req, err := s.sdk.newRequest(ctx, "POST", target, payload, o)
	if err != nil {
		return nil, err
	}
	retries := o.Retries
	if retries == nil {
		retries = s.sdk.sdkConfiguration.RetryConfig
	}
	if retries == nil {
		retries = retry.DefaultConfig()
	}
	res, answer, err := s.sdk.exchange(ctx, s.sdk.hookContext(ctx, "createSearch", base), req, o, retries, retry.StatusCodes())
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, mapAPIError(res, answer)
	}
	out, err := decodeSearchResponse(answer)
	if err != nil {
		return nil, sdkerrors.NewResponseValidationError(locales.ResponseValidationFailed, res.StatusCode, string(answer), res, err)
	}
	return out, nil
}
