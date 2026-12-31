package melara

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
)

type Decisions struct{ sdk *Melara }

type DecisionsRequest struct {
	Model     string
	Input     any
	Questions []map[string]any
	Extra     map[string]any
}

type SystemOneRequest struct {
	Model     string
	State     any
	Questions map[string]any
	Extra     map[string]any
}

func (d *Decisions) Create(ctx context.Context, req DecisionsRequest, opts ...operations.Option) (json.RawMessage, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, fmt.Errorf(locales.NonEmptyStringRequired, "model")
	}
	if len(req.Questions) == 0 {
		return nil, errors.New(locales.DecisionsQuestionsRequired)
	}
	body := map[string]any{}
	for k, v := range req.Extra {
		body[k] = v
	}
	body["model"] = req.Model
	body["input"] = req.Input
	body["questions"] = req.Questions
	return d.sdk.sendJSON(ctx, "POST", "/decisions", nil, "createDecision", body, opts)
}

func (d *Decisions) SystemOne(ctx context.Context, req SystemOneRequest, opts ...operations.Option) (json.RawMessage, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, fmt.Errorf(locales.NonEmptyStringRequired, "model")
	}
	if len(req.Questions) == 0 {
		return nil, errors.New(locales.DecisionsQuestionsRequired)
	}
	if req.Extra != nil {
		if streamVal, ok := req.Extra["stream"].(bool); ok && streamVal {
			return nil, fmt.Errorf(locales.InvalidValueFor, "stream", streamVal)
		}
	}
	body := map[string]any{}
	for k, v := range req.Extra {
		body[k] = v
	}
	body["model"] = req.Model
	body["state"] = req.State
	body["questions"] = req.Questions
	return d.sdk.sendJSON(ctx, "POST", "/systemone", nil, "createSystemOneDecision", body, opts)
}
