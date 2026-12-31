package melara

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/models/operations"
)

type Videos struct{ sdk *Melara }

type VideoCreateRequest struct {
	Model           string
	Prompt          *string
	InputReference  *MultipartFile
	InputReferences []any
	FrameImages     []any
	Extra           map[string]any
}

func (v *Videos) Create(ctx context.Context, req VideoCreateRequest, opts ...operations.Option) (json.RawMessage, error) {
	if req.Extra != nil {
		if _, ok := req.Extra["promptText"]; ok {
			return nil, errors.New(locales.VideoPromptAliasForbidden)
		}
		if _, ok := req.Extra["prompt_text"]; ok {
			return nil, errors.New(locales.VideoPromptAliasForbidden)
		}
	}
	if strings.TrimSpace(req.Model) == "" {
		return nil, fmt.Errorf(locales.NonEmptyStringRequired, "model")
	}
	hasMedia := req.InputReference != nil || len(req.InputReferences) > 0 || len(req.FrameImages) > 0
	if (req.Prompt == nil || strings.TrimSpace(*req.Prompt) == "") && !hasMedia {
		return nil, errors.New(locales.VideoPromptRequired)
	}
	payload := map[string]any{}
	for k, val := range req.Extra {
		if val != nil {
			payload[k] = val
		}
	}
	payload["model"] = req.Model
	if req.Prompt != nil {
		payload["prompt"] = *req.Prompt
	}
	if len(req.InputReferences) > 0 {
		payload["input_references"] = req.InputReferences
	}
	if len(req.FrameImages) > 0 {
		payload["frame_images"] = req.FrameImages
	}
	if req.InputReference == nil {
		return v.sdk.sendJSON(ctx, "POST", "/videos", nil, "createVideo", payload, opts)
	}
	fields := make(map[string]string, len(payload))
	for k, val := range payload {
		if s, ok := val.(string); ok {
			fields[k] = s
			continue
		}
		raw, err := json.Marshal(val)
		if err != nil {
			return nil, err
		}
		fields[k] = string(raw)
	}
	file := *req.InputReference
	if file.Field == "" {
		file.Field = "input_reference"
	}
	_, answer, err := v.sdk.sendMultipart(ctx, "POST", "/videos", "createVideo", fields, []MultipartFile{file}, opts)
	if err != nil {
		return nil, err
	}
	return answer, nil
}

func (v *Videos) List(ctx context.Context, query url.Values, opts ...operations.Option) (json.RawMessage, error) {
	return v.sdk.sendJSON(ctx, "GET", "/videos", query, "listVideos", nil, opts)
}

func (v *Videos) Get(ctx context.Context, videoID string, opts ...operations.Option) (json.RawMessage, error) {
	seg, err := encodePathSegment(videoID, "video_id")
	if err != nil {
		return nil, err
	}
	return v.sdk.sendJSON(ctx, "GET", "/videos/"+seg, nil, "getVideo", nil, opts)
}

func (v *Videos) Content(ctx context.Context, videoID string, opts ...operations.Option) ([]byte, error) {
	seg, err := encodePathSegment(videoID, "video_id")
	if err != nil {
		return nil, err
	}
	return v.sdk.sendBytes(ctx, "GET", "/videos/"+seg+"/content", nil, "getVideoContent", opts)
}

func (v *Videos) ListModels(ctx context.Context, opts ...operations.Option) (json.RawMessage, error) {
	return v.sdk.sendJSON(ctx, "GET", "/videos/models", nil, "listVideoModels", nil, opts)
}
