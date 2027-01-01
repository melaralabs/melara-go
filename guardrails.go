package melara

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/optionalnullable"
	"github.com/melaralabs/melara-go/retry"
)

type Guardrails struct{ sdk *Melara }

type GuardrailPattern struct {
	ID      string `json:"id,omitzero"`
	Name    string `json:"name"`
	Pattern string `json:"pattern"`
	Action  string `json:"action"`
}

type DeleteGuard struct {
	Action        string   `json:"action,omitzero"`
	RemoteFolders []string `json:"remote_folders,omitzero"`
	ShellTools    []string `json:"shell_tools,omitzero"`
}

type CommentGuard struct {
	Action        string   `json:"action,omitzero"`
	MaxLines      *int     `json:"max_lines,omitzero"`
	MaxLineChars  *int     `json:"max_line_chars,omitzero"`
	MinComplexity *int     `json:"min_complexity,omitzero"`
	WriteTools    []string `json:"write_tools,omitzero"`
	EditTools     []string `json:"edit_tools,omitzero"`
	PatchTools    []string `json:"patch_tools,omitzero"`
}

type GuardrailFields struct {
	Name                     *string                                                `json:"name,omitzero"`
	Description              optionalnullable.OptionalNullable[string]              `json:"description,omitzero"`
	Status                   *string                                                `json:"status,omitzero"`
	Budget                   optionalnullable.OptionalNullable[map[string]string]   `json:"budget,omitzero"`
	AllowedModels            optionalnullable.OptionalNullable[[]string]            `json:"allowed_models,omitzero"`
	BlockedModels            optionalnullable.OptionalNullable[[]string]            `json:"blocked_models,omitzero"`
	RequireZDR               *bool                                                  `json:"require_zdr,omitzero"`
	RequireVerifiedZDR       *bool                                                  `json:"require_verified_zdr,omitzero"`
	AllowSafetyRetention     *bool                                                  `json:"allow_safety_retention,omitzero"`
	AllowTraining            *bool                                                  `json:"allow_training,omitzero"`
	ApplyToAll               *bool                                                  `json:"apply_to_all,omitzero"`
	ContentFilterBuiltins    optionalnullable.OptionalNullable[[]map[string]string] `json:"content_filter_builtins,omitzero"`
	ContentFilters           optionalnullable.OptionalNullable[[]GuardrailPattern]  `json:"content_filters,omitzero"`
	ContentFilterCategories  optionalnullable.OptionalNullable[[]map[string]string] `json:"content_filter_categories,omitzero"`
	ContentFilterCompetitors optionalnullable.OptionalNullable[map[string]any]      `json:"content_filter_competitors,omitzero"`
	ContentFilterLanguages   optionalnullable.OptionalNullable[[]string]            `json:"content_filter_languages,omitzero"`
	DeleteGuard              optionalnullable.OptionalNullable[DeleteGuard]         `json:"delete_guard,omitzero"`
	CommentGuard             optionalnullable.OptionalNullable[CommentGuard]        `json:"comment_guard,omitzero"`
	ShellTools               []string                                               `json:"shell_tools,omitzero"`
}

type GuardrailUpdate struct {
	GuardrailFields
	ExpectedRevision *int64 `json:"expected_revision,omitzero"`
}

type GuardrailAssignments struct {
	KeyIDs    []string `json:"key_ids,omitzero"`
	MemberIDs []string `json:"member_ids,omitzero"`
}

func (g *Guardrails) List(ctx context.Context, workspaceID string, opts ...operations.Option) (json.RawMessage, error) {
	return g.send(ctx, "GET", workspaceID, nil, nil, opts)
}

func (g *Guardrails) Create(ctx context.Context, workspaceID string, fields GuardrailFields,
	opts ...operations.Option) (json.RawMessage, error) {
	return g.send(ctx, "POST", workspaceID, nil, fields, opts)
}

func (g *Guardrails) Catalog(ctx context.Context, workspaceID string, opts ...operations.Option) (json.RawMessage, error) {
	return g.send(ctx, "GET", workspaceID, []string{"catalog"}, nil, opts)
}

func (g *Guardrails) Get(ctx context.Context, workspaceID, guardrailID string,
	opts ...operations.Option) (json.RawMessage, error) {
	return g.send(ctx, "GET", workspaceID, []string{guardrailID}, nil, opts)
}

func (g *Guardrails) Update(ctx context.Context, workspaceID, guardrailID string, update GuardrailUpdate,
	opts ...operations.Option) (json.RawMessage, error) {
	return g.send(ctx, "PATCH", workspaceID, []string{guardrailID}, update, opts)
}

func (g *Guardrails) Delete(ctx context.Context, workspaceID, guardrailID string,
	opts ...operations.Option) (json.RawMessage, error) {
	return g.send(ctx, "DELETE", workspaceID, []string{guardrailID}, nil, opts)
}

func (g *Guardrails) SetAssignments(ctx context.Context, workspaceID, guardrailID string,
	assignments GuardrailAssignments, opts ...operations.Option) (json.RawMessage, error) {
	return g.send(ctx, "PATCH", workspaceID, []string{guardrailID, "assignments"}, assignments, opts)
}

func (g *Guardrails) AddPattern(ctx context.Context, workspaceID, guardrailID string, pattern GuardrailPattern,
	opts ...operations.Option) (json.RawMessage, error) {
	return g.send(ctx, "POST", workspaceID, []string{guardrailID, "patterns"}, pattern, opts)
}

func (g *Guardrails) RemovePattern(ctx context.Context, workspaceID, guardrailID, patternID string,
	opts ...operations.Option) (json.RawMessage, error) {
	return g.send(ctx, "DELETE", workspaceID, []string{guardrailID, "patterns", patternID}, nil, opts)
}

func (g *Guardrails) Test(ctx context.Context, workspaceID, guardrailID, text string,
	opts ...operations.Option) (json.RawMessage, error) {
	body := map[string]string{"text": text}
	return g.send(ctx, "POST", workspaceID, []string{guardrailID, "test"}, body, opts)
}

var (
	identifier = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
	modelRoot  = regexp.MustCompile(`/v1/?$`)
)

func (g *Guardrails) send(ctx context.Context, method, workspaceID string, rest []string, body any,
	opts []operations.Option) (json.RawMessage, error) {
	for _, part := range append([]string{workspaceID}, rest...) {
		if !identifier.MatchString(part) {
			return nil, errors.New(locales.InvalidIdentifier)
		}
	}
	o, base, err := g.sdk.callOptions(opts)
	if err != nil {
		return nil, err
	}
	// The account routes sit beside the model routes, not under their /v1.
	base = modelRoot.ReplaceAllString(base, "")
	path := strings.Join(append([]string{"/account/workspaces", workspaceID, "guardrails"}, rest...), "/")
	target, err := url.JoinPath(base, path)
	if err != nil {
		return nil, err
	}
	var payload []byte
	if body != nil {
		if payload, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}
	req, err := g.sdk.newRequest(ctx, method, target, payload, o)
	if err != nil {
		return nil, err
	}
	retries := o.Retries
	if retries == nil {
		retries = g.sdk.sdkConfiguration.RetryConfig
	}
	if retries == nil {
		retries = retry.DefaultConfig()
	}
	// A replayed write could save twice; only a rate limit means it did not run.
	codes := retry.StatusCodes()
	if method == "POST" {
		codes = []string{"429"}
	}
	res, answer, err := g.sdk.exchange(ctx, g.sdk.hookContext(ctx, "guardrails", base), req, o, retries, codes)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		return nil, mapAPIError(res, answer)
	}
	return answer, nil
}
