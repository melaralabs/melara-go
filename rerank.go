package melara

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
)

type Rerank struct{ sdk *Melara }

type RerankRequest struct {
	Model     string
	Query     string
	Documents []any
	Extra     map[string]any
}

func (r *Rerank) Create(ctx context.Context, req RerankRequest, opts ...operations.Option) (json.RawMessage, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, fmt.Errorf(locales.NonEmptyStringRequired, "model")
	}
	if strings.TrimSpace(req.Query) == "" {
		return nil, fmt.Errorf(locales.NonEmptyStringRequired, "query")
	}
	body := map[string]any{}
	for k, v := range req.Extra {
		body[k] = v
	}
	body["model"] = req.Model
	body["query"] = req.Query
	body["documents"] = req.Documents
	return r.sdk.sendJSON(ctx, "POST", "/rerank", nil, "createRerank", body, opts)
}
