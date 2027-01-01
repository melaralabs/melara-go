package melara_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/optionalnullable"
	"github.com/melaralabs/melara-go/retry"
)

func accountClient(g *gateway) *melara.Melara {
	return melara.New(melara.WithServerURL(g.URL+"/v1"), melara.WithSecurity("k"))
}

func TestGuardrailManagementCalls(t *testing.T) {
	const base = "/account/workspaces/w1/guardrails"
	ctx := context.Background()
	calls := []struct {
		call               func(*melara.Guardrails) (json.RawMessage, error)
		method, path, body string
	}{
		{func(g *melara.Guardrails) (json.RawMessage, error) { return g.List(ctx, "w1") }, "GET", base, ""},
		{func(g *melara.Guardrails) (json.RawMessage, error) {
			return g.Create(ctx, "w1", melara.GuardrailFields{Name: melara.String("strict-pii"), RequireZDR: melara.Bool(true)})
		}, "POST", base, `{"name":"strict-pii","require_zdr":true}`},
		{func(g *melara.Guardrails) (json.RawMessage, error) {
			return g.Create(ctx, "w1", melara.GuardrailFields{
				Name:                 melara.String("verified-zdr"),
				RequireVerifiedZDR:   melara.Bool(true),
				AllowSafetyRetention: melara.Bool(false),
			})
		}, "POST", base, `{"name":"verified-zdr","require_verified_zdr":true,"allow_safety_retention":false}`},
		{func(g *melara.Guardrails) (json.RawMessage, error) { return g.Catalog(ctx, "w1") }, "GET", base + "/catalog", ""},
		{func(g *melara.Guardrails) (json.RawMessage, error) { return g.Get(ctx, "w1", "g1") }, "GET", base + "/g1", ""},
		{func(g *melara.Guardrails) (json.RawMessage, error) {
			return g.Update(ctx, "w1", "g1", melara.GuardrailUpdate{
				GuardrailFields:  melara.GuardrailFields{AllowedModels: optionalnullable.From[[]string](nil)},
				ExpectedRevision: melara.Int64(3),
			})
		}, "PATCH", base + "/g1", `{"allowed_models":null,"expected_revision":3}`},
		{func(g *melara.Guardrails) (json.RawMessage, error) { return g.Delete(ctx, "w1", "g1") }, "DELETE", base + "/g1", ""},
		{func(g *melara.Guardrails) (json.RawMessage, error) {
			return g.SetAssignments(ctx, "w1", "g1", melara.GuardrailAssignments{KeyIDs: []string{"k"}})
		}, "PATCH", base + "/g1/assignments", `{"key_ids":["k"]}`},
		{func(g *melara.Guardrails) (json.RawMessage, error) {
			return g.AddPattern(ctx, "w1", "g1", melara.GuardrailPattern{Name: "n", Pattern: "p", Action: "block"})
		}, "POST", base + "/g1/patterns", `{"name":"n","pattern":"p","action":"block"}`},
		{func(g *melara.Guardrails) (json.RawMessage, error) { return g.RemovePattern(ctx, "w1", "g1", "p1") },
			"DELETE", base + "/g1/patterns/p1", ""},
		{func(g *melara.Guardrails) (json.RawMessage, error) { return g.Test(ctx, "w1", "g1", "hi") },
			"POST", base + "/g1/test", `{"text":"hi"}`},
	}
	g := newGateway(t, answer{status: 200, body: `{"ok":true}`})
	client := accountClient(g)
	for index, item := range calls {
		got, err := item.call(client.Guardrails)
		if err != nil || string(got) != `{"ok":true}` {
			t.Fatalf("call %d = %s, %v", index, got, err)
		}
		seen := g.requests()[index]
		if seen.method != item.method || seen.path != item.path || !sameJSON(seen.body, item.body) {
			t.Errorf("call %d sent %s %s %s", index, seen.method, seen.path, seen.body)
		}
		if seen.header.Get("Authorization") != "Bearer k" {
			t.Errorf("call %d sent no key", index)
		}
	}
}

func sameJSON(got, want string) bool {
	if got == "" || want == "" {
		return got == want
	}
	var a, b any
	return json.Unmarshal([]byte(got), &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}

func TestToolGuardSettingsAreSentAndCanBeCleared(t *testing.T) {
	g := newGateway(t, answer{status: 200, body: `{}`})
	client, ctx := accountClient(g), context.Background()
	_, _ = client.Guardrails.Create(ctx, "w1", melara.GuardrailFields{
		DeleteGuard: optionalnullable.From(&melara.DeleteGuard{Action: "block", RemoteFolders: []string{"~/ci"},
			ShellTools: []string{"run_script"}}),
		CommentGuard: optionalnullable.From(&melara.CommentGuard{Action: "refuse", MaxLines: melara.Int(2),
			MaxLineChars: melara.Int(100), MinComplexity: melara.Int(3), WriteTools: []string{"save_source"},
			EditTools: []string{"change_lines"}, PatchTools: []string{"apply_diff"}}),
	})
	_, _ = client.Guardrails.Create(ctx, "w1", melara.GuardrailFields{Name: melara.String("off"),
		DeleteGuard:  optionalnullable.From[melara.DeleteGuard](nil),
		CommentGuard: optionalnullable.From[melara.CommentGuard](nil), ShellTools: []string{}})
	seen := g.requests()
	for index, want := range []string{
		`{"delete_guard":{"action":"block","remote_folders":["~/ci"],"shell_tools":["run_script"]},
		"comment_guard":{"action":"refuse","max_lines":2,"max_line_chars":100,"min_complexity":3,
		"write_tools":["save_source"],"edit_tools":["change_lines"],"patch_tools":["apply_diff"]}}`,
		`{"name":"off","delete_guard":null,"comment_guard":null,"shell_tools":[]}`,
	} {
		if !sameJSON(seen[index].body, want) {
			t.Errorf("call %d sent %s", index, seen[index].body)
		}
	}
}

func TestARefusedGuardrailCallKeepsStatusAndBody(t *testing.T) {
	g := newGateway(t, refusal(403, `"management_key_not_allowed"`))
	_, err := accountClient(g).Guardrails.Get(context.Background(), "w1", "g1")
	var failure *sdkerrors.APIError
	if !errors.As(err, &failure) || failure.StatusCode != 403 || !strings.Contains(failure.Body, "management_key_not_allowed") {
		t.Fatalf("error = %v", err)
	}
}

func TestABadIdentifierIsRefusedBeforeSending(t *testing.T) {
	g := newGateway(t, answer{status: 200, body: `{}`})
	client, ctx := accountClient(g), context.Background()
	for _, id := range []string{"", ".", "..", "../x", "g1/patterns/p1", "a%2Fb", "a?b", "a b"} {
		if _, err := client.Guardrails.Get(ctx, id, "g1"); err == nil {
			t.Errorf("workspace %q was accepted", id)
		}
		if _, err := client.Guardrails.RemovePattern(ctx, "w1", "g1", id); err == nil {
			t.Errorf("pattern %q was accepted", id)
		}
	}
	if sent := len(g.requests()); sent != 0 {
		t.Errorf("requests sent: %d", sent)
	}
}

type canned struct{}

func (canned) Do(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(emptyList))}, nil
}

func TestConcurrentFirstCallsShareOneClientSafely(t *testing.T) {
	clearEnvironment(t)
	client := melara.New(melara.WithSecurity("k"), melara.WithClient(canned{}))
	var group sync.WaitGroup
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			_, _ = client.Models.List(context.Background())
			_, _ = client.Guardrails.List(context.Background(), "w1")
		}()
	}
	group.Wait()
}

func TestAGuardrailWriteIsNotReplayedAfterA502(t *testing.T) {
	short := operations.WithRetries(retry.Config{Strategy: "backoff", RetryConnectionErrors: true,
		Backoff: &retry.BackoffStrategy{InitialInterval: 1, MaxInterval: 2, Exponent: 1, MaxElapsedTime: 2000}})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	write := newGateway(t, refusal(502, `"upstream"`))
	_, _ = accountClient(write).Guardrails.Create(ctx, "w1", melara.GuardrailFields{Name: melara.String("n")}, short)
	if got := len(write.requests()); got != 1 {
		t.Errorf("write attempts = %d", got)
	}
	read := newGateway(t, refusal(502, `"upstream"`), answer{status: 200, body: `{}`})
	_, err := accountClient(read).Guardrails.Get(ctx, "w1", "g1", short)
	if got := len(read.requests()); got != 2 || err != nil {
		t.Errorf("read attempts = %d, error = %v", got, err)
	}
}
