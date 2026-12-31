package melara

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strconv"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
)

type Batches struct{ sdk *Melara }

type BatchResultsParams struct {
	Limit  *int
	Cursor *string
}

var batchCursorRe = regexp.MustCompile(`^[A-Za-z0-9_-]{32}$`)

func (b *Batches) Create(ctx context.Context, body map[string]any, opts ...operations.Option) (json.RawMessage, error) {
	return b.sdk.sendJSON(ctx, "POST", "/batches", nil, "createBatch", body, opts)
}

func (b *Batches) List(ctx context.Context, query url.Values, opts ...operations.Option) (json.RawMessage, error) {
	return b.sdk.sendJSON(ctx, "GET", "/batches", query, "listBatches", nil, opts)
}

func (b *Batches) Get(ctx context.Context, batchID string, opts ...operations.Option) (json.RawMessage, error) {
	seg, err := encodePathSegment(batchID, "batch_id")
	if err != nil {
		return nil, err
	}
	return b.sdk.sendJSON(ctx, "GET", "/batches/"+seg, nil, "getBatch", nil, opts)
}

func (b *Batches) Results(ctx context.Context, batchID string, params BatchResultsParams, opts ...operations.Option) (json.RawMessage, error) {
	seg, err := encodePathSegment(batchID, "batch_id")
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	if params.Limit != nil {
		if *params.Limit < 1 || *params.Limit > 1000 {
			return nil, errors.New(locales.BatchLimitInvalid)
		}
		query.Set("limit", strconv.Itoa(*params.Limit))
	}
	if params.Cursor != nil {
		if !batchCursorRe.MatchString(*params.Cursor) {
			return nil, errors.New(locales.BatchCursorInvalid)
		}
		query.Set("cursor", *params.Cursor)
	}
	return b.sdk.sendJSON(ctx, "GET", "/batches/"+seg+"/results", query, "getBatchResults", nil, opts)
}

func (b *Batches) Cancel(ctx context.Context, batchID string, opts ...operations.Option) (json.RawMessage, error) {
	seg, err := encodePathSegment(batchID, "batch_id")
	if err != nil {
		return nil, err
	}
	return b.sdk.sendJSON(ctx, "POST", "/batches/"+seg+"/cancel", nil, "cancelBatch", nil, opts)
}

func (b *Batches) Delete(ctx context.Context, batchID string, opts ...operations.Option) (json.RawMessage, error) {
	seg, err := encodePathSegment(batchID, "batch_id")
	if err != nil {
		return nil, err
	}
	return b.sdk.sendJSON(ctx, "DELETE", "/batches/"+seg, nil, "deleteBatch", nil, opts)
}
