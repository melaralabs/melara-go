package melara

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
)

type Tools struct{ sdk *Melara }

type ToolsListParams struct {
	Offset    *int
	Limit     *int
	APIFormat *string
}

func (t *Tools) List(ctx context.Context, params ToolsListParams, opts ...operations.Option) (json.RawMessage, error) {
	offset := 0
	if params.Offset != nil {
		offset = *params.Offset
	}
	if offset < 0 {
		return nil, errors.New(locales.ToolsOffsetInvalid)
	}
	limit := 50
	if params.Limit != nil {
		limit = *params.Limit
	}
	if limit < 1 || limit > 100 {
		return nil, errors.New(locales.ToolsLimitInvalid)
	}
	query := url.Values{}
	query.Set("offset", strconv.Itoa(offset))
	query.Set("limit", strconv.Itoa(limit))
	if params.APIFormat != nil {
		query.Set("api_format", *params.APIFormat)
	}
	return t.sdk.sendJSON(ctx, "GET", "/tools", query, "listTools", nil, opts)
}

func (t *Tools) Get(ctx context.Context, name string, opts ...operations.Option) (json.RawMessage, error) {
	seg, err := encodePathSegment(name, "name")
	if err != nil {
		return nil, err
	}
	return t.sdk.sendJSON(ctx, "GET", "/tools/"+seg, nil, "getTool", nil, opts)
}
