package melara

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
)

type Extractions struct{ sdk *Melara }

type ExtractionAsset struct {
	Format     string `json:"format,omitempty"`
	DataBase64 string `json:"data_base64"`
	Type       string `json:"type,omitempty"`
}

type ExtractionsRequest struct {
	Model         string
	Fields        map[string]any
	State         *string
	Assets        map[string]ExtractionAsset
	ReferenceDate *string
	Extra         map[string]any
}

var (
	isoDateRe         = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	extractionFormats = map[string]bool{"png": true, "jpg": true, "jpeg": true, "webp": true, "pdf": true}
)

func (e *Extractions) Create(ctx context.Context, req ExtractionsRequest, opts ...operations.Option) (json.RawMessage, error) {
	if req.Extra != nil {
		if _, ok := req.Extra["questions"]; ok {
			return nil, errors.New(locales.ExtractionsQuestionsForbidden)
		}
		if _, err := normalizeProviderInBody(req.Extra); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(req.Model) == "" {
		return nil, fmt.Errorf(locales.NonEmptyStringRequired, "model")
	}
	if len(req.Fields) == 0 || len(req.Fields) > 128 {
		return nil, errors.New(locales.ExtractionsFieldsInvalid)
	}
	hasState := req.State != nil && strings.TrimSpace(*req.State) != ""
	if hasState && len(*req.State) > 512000 {
		return nil, fmt.Errorf(locales.InvalidValueFor, "state", "too long")
	}
	if !hasState && len(req.Assets) == 0 {
		return nil, errors.New(locales.ExtractionsInputRequired)
	}
	if req.ReferenceDate != nil {
		if !isoDateRe.MatchString(*req.ReferenceDate) {
			return nil, errors.New(locales.ExtractionsReferenceDateInvalid)
		}
		if _, err := time.Parse("2006-01-02", *req.ReferenceDate); err != nil {
			return nil, errors.New(locales.ExtractionsReferenceDateInvalid)
		}
	}
	if len(req.Assets) > 8 {
		return nil, errors.New(locales.ExtractionsAssetsLimit)
	}
	totalBytes := 0
	for name, asset := range req.Assets {
		format := strings.ToLower(asset.Format)
		if idx := strings.LastIndex(format, "/"); idx >= 0 {
			format = format[idx+1:]
		}
		if !extractionFormats[format] || asset.DataBase64 == "" || strings.HasPrefix(strings.ToLower(asset.DataBase64), "data:") ||
			strings.IndexFunc(asset.DataBase64, unicode.IsSpace) >= 0 {
			return nil, fmt.Errorf(locales.ExtractionsAssetInvalid, name)
		}
		decoded, err := base64.StdEncoding.DecodeString(asset.DataBase64)
		if err != nil || len(decoded) == 0 {
			return nil, fmt.Errorf(locales.ExtractionsAssetInvalid, name)
		}
		if len(decoded) > 4*1024*1024 {
			return nil, errors.New(locales.ExtractionsAssetTooLarge)
		}
		totalBytes += len(decoded)
		if totalBytes > 8*1024*1024 {
			return nil, errors.New(locales.ExtractionsAssetTooLarge)
		}
	}
	body := map[string]any{}
	for k, v := range req.Extra {
		body[k] = v
	}
	body["model"] = req.Model
	body["fields"] = req.Fields
	if req.State != nil {
		body["state"] = *req.State
	}
	if len(req.Assets) > 0 {
		body["assets"] = req.Assets
	}
	if req.ReferenceDate != nil {
		body["reference_date"] = *req.ReferenceDate
	}
	return e.sdk.sendJSON(ctx, "POST", "/extractions", nil, "createExtraction", body, opts)
}
