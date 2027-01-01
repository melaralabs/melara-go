package melara

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/sdkerrors"
)

func newWave2TestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON := func(status int, v any) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(v)
		}
		path := r.URL.EscapedPath()
		switch {
		case path == "/v1/videos" && r.Method == http.MethodPost:
			writeJSON(200, map[string]any{"id": "video_123", "status": "queued"})
		case path == "/v1/videos" && r.Method == http.MethodGet:
			writeJSON(200, map[string]any{"data": []map[string]any{{"id": "video_123"}}})
		case path == "/v1/videos/video_123" && r.Method == http.MethodGet:
			writeJSON(200, map[string]any{"id": "video_123", "status": "completed"})
		case path == "/v1/videos/video_123/content" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = w.Write([]byte{0x00, 0x01, 'M', 'P', '4'})
		case path == "/v1/videos/video_409/content":
			writeJSON(409, map[string]any{"error": map[string]any{"code": "conflict", "message": "not ready"}})
		case path == "/v1/videos/video_410/content":
			writeJSON(410, map[string]any{"error": map[string]any{"code": "video_expired", "message": "expired"}})
		case path == "/v1/videos/models":
			writeJSON(200, map[string]any{"data": []map[string]any{{"id": "vid-1"}}})
		case path == "/v1/images/edits" && r.Method == http.MethodPost:
			if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
				var req map[string]any
				_ = json.NewDecoder(r.Body).Decode(&req)
				if req["stream"] == true {
					writeJSON(400, map[string]any{"error": map[string]any{"code": "invalid_request", "message": "inline stream forbidden"}})
					return
				}
			}
			if r.Header.Get("Accept") == "text/event-stream" {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: {\"type\":\"image_edit.completed\"}\n\ndata: [DONE]\n\n"))
				return
			}
			writeJSON(200, map[string]any{"created": 1, "expires_at": 99, "data": []map[string]any{{"url": "https://cdn.example/i.png", "media_type": "image/png"}}})
		case path == "/v1/images/models":
			writeJSON(200, map[string]any{"data": []map[string]any{{"id": "img-1"}}})
		case path == "/v1/audio/speech/models":
			writeJSON(200, map[string]any{"data": []map[string]any{{"id": "tts-1"}}})
		case path == "/v1/audio/speech" && r.Method == http.MethodPost:
			writeJSON(200, map[string]any{"url": "https://cdn.example/a.mp3", "expires_at": 99, "media_type": "audio/mpeg"})
		case path == "/v1/batches" && (r.Method == http.MethodPost || r.Method == http.MethodGet):
			writeJSON(200, map[string]any{"id": "batch-123"})
		case path == "/v1/batches/batch-123" && r.Method == http.MethodGet:
			writeJSON(200, map[string]any{"id": "batch-123", "status": "completed"})
		case path == "/v1/batches/batch-123/results":
			writeJSON(200, map[string]any{"object": "list", "data": []any{}, "has_more": false})
		case path == "/v1/batches/batch-409/results":
			writeJSON(409, map[string]any{"error": map[string]any{"code": "conflict", "message": "not ready"}})
		case path == "/v1/batches/batch-410/results":
			writeJSON(410, map[string]any{"error": map[string]any{"code": "batch_results_expired", "message": "expired"}})
		case path == "/v1/batches/batch-123/cancel" && r.Method == http.MethodPost:
			writeJSON(200, map[string]any{"id": "batch-123", "status": "cancelling"})
		case path == "/v1/batches/batch-123" && r.Method == http.MethodDelete:
			writeJSON(200, map[string]any{"id": "batch-123", "object": "batch", "deleted": true})
		case path == "/v1/rerank" && r.Method == http.MethodPost:
			writeJSON(200, map[string]any{"results": []map[string]any{{"index": 0}}})
		case path == "/v1/decisions" && r.Method == http.MethodPost:
			writeJSON(200, map[string]any{"model": "dec-1", "answers": []map[string]any{{"type": "predicate", "value": true}}})
		case path == "/v1/systemone" && r.Method == http.MethodPost:
			writeJSON(200, map[string]any{"model": "sys-1", "answers": map[string]any{"ok": map[string]any{"type": "noul", "noul": 0.9}}})
		case path == "/v1/extractions" && r.Method == http.MethodPost:
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			if _, hasQ := req["questions"]; hasQ {
				writeJSON(400, map[string]any{"error": map[string]any{"code": "invalid_request", "message": "questions forbidden"}})
				return
			}
			if assets, ok := req["assets"].(map[string]any); ok {
				for _, rawAsset := range assets {
					asset, _ := rawAsset.(map[string]any)
					if _, hasB64 := asset["data_base64"]; !hasB64 {
						writeJSON(400, map[string]any{"error": map[string]any{"code": "invalid_request", "message": "missing data_base64"}})
						return
					}
					if _, hasLegacy := asset["data"]; hasLegacy {
						writeJSON(400, map[string]any{"error": map[string]any{"code": "invalid_request", "message": "legacy data forbidden"}})
						return
					}
				}
			}
			writeJSON(200, map[string]any{"id": "ext-1", "model": "ext-m", "answers": map[string]any{}})
		case path == "/v1/responses/compact" && r.Method == http.MethodPost:
			writeJSON(200, map[string]any{"output": []map[string]any{{"type": "compaction"}}})
		case path == "/v1/messages" && r.Method == http.MethodPost:
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req["stream"] == true {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: {\"type\":\"message_start\"}\n\ndata: {\"type\":\"message_stop\"}\n\ndata: [DONE]\n\n"))
				return
			}
			writeJSON(200, map[string]any{"id": "msg_1", "usage": map[string]any{"input_tokens": 2, "output_tokens": 1}})
		case path == "/v1/generation" && r.Method == http.MethodGet:
			writeJSON(200, map[string]any{"id": "req_1", "cacheWriteTokens": 2, "currency": "USD"})
		case path == "/v1/tools" && r.Method == http.MethodGet:
			writeJSON(200, map[string]any{"data": []map[string]any{{"id": "web_search"}}, "total_count": 1})
		case path == "/v1/tools/old_alias" && r.Method == http.MethodGet:
			if r.Header.Get("Authorization") != "Bearer test-key" {
				writeJSON(401, map[string]any{"error": map[string]any{"code": "unauthorized", "message": "missing"}})
				return
			}
			w.Header().Set("Location", "/v1/tools/web_search")
			w.WriteHeader(http.StatusPermanentRedirect)
		case path == "/v1/tools/web_search" && r.Method == http.MethodGet:
			if r.Header.Get("Authorization") != "Bearer test-key" {
				writeJSON(401, map[string]any{"error": map[string]any{"code": "unauthorized", "message": "missing"}})
				return
			}
			writeJSON(200, map[string]any{"data": map[string]any{"id": "web_search"}})
		case path == "/v1/videos/a%2Fb" || path == "/v1/tools/a%2Fb":
			writeJSON(200, map[string]any{"encoded": true})
		default:
			writeJSON(404, map[string]any{"error": map[string]any{"code": "not_found", "message": path}})
		}
	}))
}

func TestWave2GatewayParityRoutes(t *testing.T) {
	srv := newWave2TestServer(t)
	defer srv.Close()
	client := New(WithSecurity("test-key"), WithServerURL(srv.URL+"/v1"))
	ctx := context.Background()

	if _, err := client.Videos.Create(ctx, VideoCreateRequest{Model: "v1", Prompt: String("waves")}); err != nil {
		t.Fatalf("videos.create json: %v", err)
	}
	if _, err := client.Videos.Create(ctx, VideoCreateRequest{
		Model:          "v1",
		InputReference: &MultipartFile{Filename: "f.png", Content: []byte("png")},
	}); err != nil {
		t.Fatalf("videos.create multipart: %v", err)
	}
	if _, err := client.Videos.List(ctx, nil); err != nil {
		t.Fatalf("videos.list: %v", err)
	}
	if raw, err := client.Videos.Get(ctx, "a/b"); err != nil || !bytes.Contains(raw, []byte("true")) {
		t.Fatalf("videos.get encoded: %v %s", err, raw)
	}
	if blob, err := client.Videos.Content(ctx, "video_123"); err != nil || string(blob) != "\x00\x01MP4" {
		t.Fatalf("videos.content: %v %q", err, blob)
	}
	if _, err := client.Videos.ListModels(ctx); err != nil {
		t.Fatalf("videos.list_models: %v", err)
	}
	if _, err := client.Videos.Content(ctx, "video_409"); err == nil {
		t.Fatal("expected 409 error")
	} else {
		var conflict *sdkerrors.ConflictResponseError
		if !errors.As(err, &conflict) {
			t.Fatalf("expected ConflictResponseError, got %T: %v", err, err)
		}
	}
	if _, err := client.Videos.Content(ctx, "video_410"); err == nil {
		t.Fatal("expected 410 error")
	} else {
		var apiErr *sdkerrors.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 410 {
			t.Fatalf("expected 410 APIError, got %T: %v", err, err)
		}
	}

	if _, err := client.Images.Edit(ctx, ImageEditRequest{
		Model:  "img",
		Prompt: String("cat"),
		Images: []MultipartFile{{Filename: "a.png", Content: []byte("abc")}},
	}); err != nil {
		t.Fatalf("images.edit multipart: %v", err)
	}
	if _, err := client.Images.Edit(ctx, ImageEditRequest{
		Model:        "img",
		InlineImages: []map[string]any{{"image_url": "data:image/png;base64,AA=="}},
	}); err != nil {
		t.Fatalf("images.edit inline: %v", err)
	}
	imgStream, err := client.Images.EditStream(ctx, ImageEditRequest{
		Model:  "img",
		Prompt: String("cat"),
		Images: []MultipartFile{{Filename: "a.png", Content: []byte("abc")}},
	})
	if err != nil {
		t.Fatalf("images.edit_stream: %v", err)
	}
	defer func() { _ = imgStream.Close() }()
	if !imgStream.Next() {
		t.Fatalf("expected image edit stream event, err=%v", imgStream.Err())
	}
	if _, err := client.Images.ListModels(ctx); err != nil {
		t.Fatalf("images.list_models: %v", err)
	}

	if _, err := client.TTS.ListModels(ctx); err != nil {
		t.Fatalf("tts.list_models: %v", err)
	}
	outDelivery := components.SpeechRequestOutputDeliveryURL
	body, err := client.TTS.CreateSpeech(ctx, components.SpeechRequest{
		Model:          "tts-1",
		Input:          components.CreateSpeechInputStr("hi"),
		OutputDelivery: &outDelivery,
	})
	if err != nil {
		t.Fatalf("tts.create_speech url: %v", err)
	}
	rawSpeech, _ := io.ReadAll(body)
	_ = body.Close()
	if !strings.Contains(string(rawSpeech), "audio/mpeg") {
		t.Fatalf("unexpected speech url payload: %s", rawSpeech)
	}

	cursor := strings.Repeat("a", 32)
	if _, err := client.Batches.Create(ctx, map[string]any{"endpoint": "/v1/chat/completions"}); err != nil {
		t.Fatalf("batches.create: %v", err)
	}
	if _, err := client.Batches.Get(ctx, "batch-123"); err != nil {
		t.Fatalf("batches.get: %v", err)
	}
	if _, err := client.Batches.Results(ctx, "batch-123", BatchResultsParams{Limit: Int(50), Cursor: &cursor}); err != nil {
		t.Fatalf("batches.results: %v", err)
	}
	if _, err := client.Batches.Cancel(ctx, "batch-123"); err != nil {
		t.Fatalf("batches.cancel: %v", err)
	}
	if _, err := client.Batches.Delete(ctx, "batch-123"); err != nil {
		t.Fatalf("batches.delete: %v", err)
	}

	if _, err := client.Rerank.Create(ctx, RerankRequest{Model: "rr-1", Query: "q", Documents: []any{"d"}}); err != nil {
		t.Fatalf("rerank.create: %v", err)
	}
	if _, err := client.Decisions.Create(ctx, DecisionsRequest{Model: "dec-1", Input: "x", Questions: []map[string]any{{"type": "predicate"}}}); err != nil {
		t.Fatalf("decisions.create: %v", err)
	}
	if _, err := client.Decisions.SystemOne(ctx, SystemOneRequest{Model: "sys-1", State: "ok", Questions: map[string]any{"ok": map[string]any{}}}); err != nil {
		t.Fatalf("decisions.systemone: %v", err)
	}
	rawB64 := base64.StdEncoding.EncodeToString([]byte("hello"))
	if _, err := client.Extractions.Create(ctx, ExtractionsRequest{
		Model:         "ext-m",
		Fields:        map[string]any{"total": map[string]any{"type": "number"}},
		State:         String("see doc"),
		Assets:        map[string]ExtractionAsset{"doc": {Format: "png", DataBase64: rawB64}},
		ReferenceDate: String("2026-12-31"),
	}); err != nil {
		t.Fatalf("extractions.create: %v", err)
	}
	if _, err := client.Responses.Compact(ctx, map[string]any{"model": "m1", "input": "hi"}); err != nil {
		t.Fatalf("responses.compact: %v", err)
	}
	if _, err := client.Messages.Create(ctx, MessagesRequest{Model: "m1", Messages: []any{map[string]any{"role": "user", "content": "hi"}}, MaxTokens: 8}); err != nil {
		t.Fatalf("messages.create: %v", err)
	}
	es, err := client.Messages.Stream(ctx, MessagesRequest{Model: "m1", Messages: []any{map[string]any{"role": "user", "content": "hi"}}, MaxTokens: 8})
	if err != nil {
		t.Fatalf("messages.stream: %v", err)
	}
	defer func() { _ = es.Close() }()
	var eventTypes []string
	for es.Next() {
		var ev struct {
			Type string `json:"type"`
		}
		val := es.Value()
		if val == nil {
			t.Fatal("nil stream event")
		}
		if err := json.Unmarshal(*val, &ev); err != nil {
			t.Fatalf("unmarshal stream event %s: %v", *val, err)
		}
		eventTypes = append(eventTypes, ev.Type)
	}
	if es.Err() != nil || len(eventTypes) != 2 || eventTypes[0] != "message_start" || eventTypes[1] != "message_stop" {
		t.Fatalf("messages.stream events=%v err=%v", eventTypes, es.Err())
	}
	if raw, err := client.Generations.Get(ctx, "req_1"); err != nil || !strings.Contains(string(raw), "cacheWriteTokens") {
		t.Fatalf("generations.get: %v %s", err, raw)
	}
	if _, err := client.Tools.List(ctx, ToolsListParams{Offset: Int(0), Limit: Int(10)}); err != nil {
		t.Fatalf("tools.list: %v", err)
	}
	if raw, err := client.Tools.Get(ctx, "old_alias"); err != nil || !strings.Contains(string(raw), "web_search") {
		t.Fatalf("tools.get redirect: %v %s", err, raw)
	}
	if raw, err := client.Tools.Get(ctx, "a/b"); err != nil || !strings.Contains(string(raw), "true") {
		t.Fatalf("tools.get encoded: %v %s", err, raw)
	}
}

func TestWave2Validation(t *testing.T) {
	client := New(WithSecurity("k"), WithServerURL("http://127.0.0.1:1/v1"))
	ctx := context.Background()

	for _, bad := range []string{".", ".."} {
		if _, err := client.Videos.Get(ctx, bad); err == nil {
			t.Fatalf("videos.get accepted %q", bad)
		}
		if _, err := client.Batches.Get(ctx, bad); err == nil {
			t.Fatalf("batches.get accepted %q", bad)
		}
		if _, err := client.Tools.Get(ctx, bad); err == nil {
			t.Fatalf("tools.get accepted %q", bad)
		}
	}
	if _, err := client.Videos.Create(ctx, VideoCreateRequest{Model: "v1", Prompt: String("x"), Extra: map[string]any{"promptText": "bad"}}); err == nil {
		t.Fatal("expected promptText error")
	}
	if _, err := client.Videos.Create(ctx, VideoCreateRequest{Model: "v1"}); err == nil {
		t.Fatal("expected prompt required error")
	}
	if _, err := client.Images.Edit(ctx, ImageEditRequest{Model: "m", Images: []MultipartFile{{Content: []byte("x")}}, InlineImages: []map[string]any{{"image_url": "u"}}}); err == nil {
		t.Fatal("expected image conflict error")
	}
	if _, err := client.Images.Edit(ctx, ImageEditRequest{Model: "m", Images: []MultipartFile{{Content: []byte("x")}}, ResponseFormat: String("b64_json"), Stream: true}); err == nil {
		t.Fatal("expected b64_json+stream error")
	}
	if _, err := client.Images.Edit(ctx, ImageEditRequest{Model: "m", Images: []MultipartFile{{Content: []byte("x")}}, Stream: true}); err == nil {
		t.Fatal("expected Edit to reject Stream: true")
	}
	if _, err := client.Images.Edit(ctx, ImageEditRequest{Model: "m", InlineImages: []map[string]any{{"image_url": "data:image/png;base64,AA=="}}, Masks: []MultipartFile{{Content: []byte("m")}}}); err == nil {
		t.Fatal("expected mask with inline images rejected")
	}
	if _, err := client.Images.Edit(ctx, ImageEditRequest{
		Model:  "m",
		Images: []MultipartFile{{Content: make([]byte, 30*1024*1024)}},
		Masks:  []MultipartFile{{Content: make([]byte, 3*1024*1024)}},
	}); err == nil {
		t.Fatal("expected combined image+mask size limit rejected")
	}
	if _, err := client.Images.Edit(ctx, ImageEditRequest{
		Model:  "m",
		Images: []MultipartFile{{Content: []byte("x")}},
		Extra:  map[string]any{"response_format": "b64_json", "stream": true},
	}); err == nil {
		t.Fatal("expected Extra b64_json+stream conflict rejected")
	}
	if _, err := client.Images.EditStream(ctx, ImageEditRequest{
		Model:        "m",
		InlineImages: []map[string]any{{"image_url": "data:image/png;base64,AA=="}},
	}); err == nil {
		t.Fatal("expected EditStream to reject inline images")
	}
	if _, err := client.Images.Edit(ctx, ImageEditRequest{
		Model:        "m",
		InlineImages: []map[string]any{{"image_url": "data:image/png;base64,AA=="}},
		Stream:       true,
	}); err == nil {
		t.Fatal("expected Edit to reject inline images with Stream: true")
	}
	if _, err := client.Batches.Results(ctx, "b", BatchResultsParams{Limit: Int(0)}); err == nil {
		t.Fatal("expected batch limit error")
	}
	if _, err := client.Batches.Results(ctx, "b", BatchResultsParams{Cursor: String("bad")}); err == nil {
		t.Fatal("expected batch cursor error")
	}
	if _, err := client.Extractions.Create(ctx, ExtractionsRequest{Model: "e", Fields: map[string]any{"a": 1}, State: String("x"), Extra: map[string]any{"questions": []any{}}}); err == nil {
		t.Fatal("expected questions forbidden error")
	}
	if _, err := client.Extractions.Create(ctx, ExtractionsRequest{Model: "e", Fields: map[string]any{"a": 1}, Assets: map[string]ExtractionAsset{"d": {Format: "png", DataBase64: "data:image/png;base64,AA=="}}}); err == nil {
		t.Fatal("expected data url rejected")
	}
	if _, err := client.Extractions.Create(ctx, ExtractionsRequest{Model: "e", Fields: map[string]any{"a": 1}, Assets: map[string]ExtractionAsset{"d": {Format: "png", DataBase64: ""}}}); err == nil {
		t.Fatal("expected empty base64 rejected")
	}
	if _, err := client.Extractions.Create(ctx, ExtractionsRequest{Model: "e", Fields: map[string]any{"a": 1}, State: String("x"), ReferenceDate: String("2026-99-99")}); err == nil {
		t.Fatal("expected invalid reference_date error")
	}
	if _, err := client.Generations.Get(ctx, " "); err == nil {
		t.Fatal("expected generation id error")
	}
	if _, err := client.Tools.List(ctx, ToolsListParams{Limit: Int(101)}); err == nil {
		t.Fatal("expected tools limit error")
	}
	var badHits atomic.Int32
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		badHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer badSrv.Close()
	badClient := New(WithSecurity("k"), WithServerURL(badSrv.URL+"/v1"))
	for _, bad := range []any{
		"yes",
		123,
		[]any{},
		map[string]any{"verified_zdr": "true"},
		map[string]any{"verified_zdr": 1},
		map[string]any{"zdr": "true"},
		map[string]any{"zdr": "other"},
		map[string]any{"zdr": 1},
		json.RawMessage(`"yes"`),
		json.RawMessage(`{"zdr":"true"}`),
	} {
		if _, err := badClient.Extractions.Create(ctx, ExtractionsRequest{
			Model: "e", Fields: map[string]any{"a": 1}, State: String("x"),
			Extra: map[string]any{"provider": bad},
		}); err == nil {
			t.Fatalf("expected invalid provider %#v rejected", bad)
		}
	}
	badStr := "other"
	if _, err := badClient.Extractions.Create(ctx, ExtractionsRequest{
		Model: "e", Fields: map[string]any{"a": 1}, State: String("x"),
		Extra: map[string]any{"provider": components.ProviderPreferences{
			Zdr: Pointer(components.ZdrPreference{String: &badStr, Type: components.ZdrPreferenceTypeVerified}),
		}},
	}); err == nil {
		t.Fatal("expected invalid ZdrPreference string rejected")
	}
	if badHits.Load() != 0 {
		t.Fatalf("expected zero HTTP requests for invalid providers, got %d", badHits.Load())
	}
}

func TestVerifiedZdrPreferenceJSON(t *testing.T) {
	bTrue := components.CreateZdrBool(true)
	bFalse := components.CreateZdrBool(false)
	verified := components.CreateZdrVerified()
	prefs := components.ProviderPreferences{
		Zdr:         &verified,
		VerifiedZdr: Bool(true),
	}
	encoded, err := json.Marshal(prefs)
	if err != nil {
		t.Fatalf("marshal verified prefs: %v", err)
	}
	if string(encoded) != `{"verified_zdr":true,"zdr":"verified"}` {
		t.Fatalf("unexpected encoded prefs: %s", encoded)
	}
	var decoded components.ProviderPreferences
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal verified prefs: %v", err)
	}
	z := decoded.GetZdr()
	if z == nil || z.Type != components.ZdrPreferenceTypeVerified || z.String == nil || *z.String != "verified" {
		t.Fatalf("unexpected decoded zdr: %#v", z)
	}
	vz := decoded.GetVerifiedZdr()
	if vz == nil || !*vz {
		t.Fatalf("unexpected decoded verified_zdr: %v", vz)
	}

	var nullPrefs components.ProviderPreferences
	if err := json.Unmarshal([]byte(`{"zdr":null,"verified_zdr":null}`), &nullPrefs); err != nil {
		t.Fatalf("unmarshal null prefs: %v", err)
	}
	if nullPrefs.Zdr != nil || nullPrefs.VerifiedZdr != nil {
		t.Fatalf("expected nil pointers for null prefs, got %#v", nullPrefs)
	}
	emptyEncoded, err := json.Marshal(nullPrefs)
	if err != nil || string(emptyEncoded) != `{}` {
		t.Fatalf("expected empty JSON object omitting nil fields, got %s err=%v", emptyEncoded, err)
	}

	for _, tc := range []struct {
		pref components.ZdrPreference
		want string
	}{
		{bTrue, "true"},
		{bFalse, "false"},
		{verified, `"verified"`},
	} {
		got, err := json.Marshal(tc.pref)
		if err != nil || string(got) != tc.want {
			t.Fatalf("marshal %#v = %s, %v (want %s)", tc.pref, got, err, tc.want)
		}
		var round components.ZdrPreference
		if err := json.Unmarshal(got, &round); err != nil {
			t.Fatalf("unmarshal %s: %v", got, err)
		}
	}

	badStr := "other"
	if _, err := json.Marshal(components.ZdrPreference{String: &badStr}); err == nil {
		t.Fatal("expected unknown zdr string marshal error")
	}
	if _, err := json.Marshal(components.ZdrPreference{}); err == nil {
		t.Fatal("expected empty ZdrPreference marshal error")
	}
	if _, err := json.Marshal(components.ZdrPreference{Bool: Bool(true), String: String("verified")}); err == nil {
		t.Fatal("expected ambiguous ZdrPreference marshal error")
	}
	if _, err := json.Marshal(components.ZdrPreference{Bool: Bool(true), Type: components.ZdrPreferenceTypeVerified}); err == nil {
		t.Fatal("expected mismatched bool ZdrPreference type marshal error")
	}
	if _, err := json.Marshal(components.ZdrPreference{String: String("verified"), Type: components.ZdrPreferenceTypeBool}); err == nil {
		t.Fatal("expected mismatched string ZdrPreference type marshal error")
	}
	for _, bad := range []string{`null`, `"true"`, `"other"`, `1`, `[]`, `{}`} {
		var target components.ZdrPreference
		if err := json.Unmarshal([]byte(bad), &target); err == nil {
			t.Fatalf("expected unmarshal error for %s", bad)
		}
	}
	for _, bad := range []string{`{"verified_zdr":"true"}`, `{"verified_zdr":1}`} {
		var target components.ProviderPreferences
		if err := json.Unmarshal([]byte(bad), &target); err == nil {
			t.Fatalf("expected provider unmarshal error for %s", bad)
		}
	}

	var recordedProviders []string
	recSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Provider json.RawMessage `json:"provider"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		recordedProviders = append(recordedProviders, string(body.Provider))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"ext-1"}`))
	}))
	defer recSrv.Close()
	client := New(WithSecurity("k"), WithServerURL(recSrv.URL+"/v1"))
	cases := []struct {
		provider any
		want     string
	}{
		{map[string]any{"zdr": "verified", "verified_zdr": true}, `{"verified_zdr":true,"zdr":"verified"}`},
		{components.ProviderPreferences{Zdr: &verified, VerifiedZdr: Bool(true)}, `{"verified_zdr":true,"zdr":"verified"}`},
		{map[string]bool{"zdr": true}, `{"zdr":true}`},
		{json.RawMessage(`{"zdr":"verified","verified_zdr":false}`), `{"verified_zdr":false,"zdr":"verified"}`},
		{map[string]any{"verified_zdr": Bool(true), "zdr": components.CreateZdrVerified()}, `{"verified_zdr":true,"zdr":"verified"}`},
		{map[string]any{"zdr": nil, "verified_zdr": nil, "data_collection": "deny"}, `{"data_collection":"deny"}`},
		{json.RawMessage(`{"zdr":null,"verified_zdr":true}`), `{"verified_zdr":true}`},
	}
	for idx, tc := range cases {
		if _, err := client.Extractions.Create(context.Background(), ExtractionsRequest{
			Model:  "ext-m",
			Fields: map[string]any{"total": map[string]any{"type": "number"}},
			State:  String("see doc"),
			Extra:  map[string]any{"provider": tc.provider},
		}); err != nil {
			t.Fatalf("case %d extraction failed: %v", idx, err)
		}
		if recordedProviders[idx] != tc.want {
			t.Fatalf("case %d provider wire JSON = %s, want %s", idx, recordedProviders[idx], tc.want)
		}
	}
	if _, err := client.Messages.Create(context.Background(), MessagesRequest{
		Model:     "m1",
		Messages:  []any{map[string]any{"role": "user", "content": "hi"}},
		MaxTokens: 8,
		Extra:     map[string]any{"provider": map[string]any{"zdr": nil, "verified_zdr": true}},
	}); err != nil {
		t.Fatalf("messages.create provider normalization failed: %v", err)
	}
	if got := recordedProviders[len(cases)]; got != `{"verified_zdr":true}` {
		t.Fatalf("messages.create provider wire JSON = %s, want {\"verified_zdr\":true}", got)
	}
}
