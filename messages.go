package melara

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/types/stream"
)

type Messages struct{ sdk *Melara }

type MessagesRequest struct {
	Model     string
	Messages  []any
	MaxTokens int
	Extra     map[string]any
}

func (m *Messages) buildBody(req MessagesRequest, streaming bool) (map[string]any, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, fmt.Errorf(locales.NonEmptyStringRequired, "model")
	}
	body := map[string]any{}
	for k, v := range req.Extra {
		body[k] = v
	}
	body["model"] = req.Model
	body["messages"] = req.Messages
	body["max_tokens"] = req.MaxTokens
	if streaming {
		body["stream"] = true
	} else {
		delete(body, "stream")
	}
	return body, nil
}

func (m *Messages) Create(ctx context.Context, req MessagesRequest, opts ...operations.Option) (json.RawMessage, error) {
	body, err := m.buildBody(req, false)
	if err != nil {
		return nil, err
	}
	return m.sdk.sendJSON(ctx, "POST", "/messages", nil, "createMessage", body, opts)
}

func (m *Messages) Stream(ctx context.Context, req MessagesRequest, opts ...operations.Option) (*stream.EventStream[json.RawMessage], error) {
	body, err := m.buildBody(req, true)
	if err != nil {
		return nil, err
	}
	return m.sdk.sendSSE(ctx, "POST", "/messages", "createMessage", body, opts)
}
