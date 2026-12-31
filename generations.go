package melara

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
)

type Generations struct{ sdk *Melara }

func (g *Generations) Get(ctx context.Context, id string, opts ...operations.Option) (json.RawMessage, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return nil, errors.New(locales.GenerationIDRequired)
	}
	query := url.Values{}
	query.Set("id", trimmed)
	return g.sdk.sendJSON(ctx, "GET", "/generation", query, "getGeneration", nil, opts)
}
