package melara_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
)

func transcribe(client *melara.Melara, file operations.CreateAudioTranscriptionsMultipartFile) error {
	_, err := client.STT.CreateTranscriptionMultipart(context.Background(),
		operations.CreateAudioTranscriptionsMultipartRequest{Model: "m", File: &file})
	return err
}

func TestAnUploadWithNoContentIsAnErrorNotAPanic(t *testing.T) {
	defer func() {
		if caught := recover(); caught != nil {
			t.Fatalf("panic: %v", caught)
		}
	}()
	g := newGateway(t, refusal(400, `"bad_request"`))
	err := transcribe(g.client(), operations.CreateAudioTranscriptionsMultipartFile{FileName: "a.wav"})
	if err == nil || len(g.requests()) != 0 {
		t.Errorf("error = %v, requests = %d", err, len(g.requests()))
	}
}

func TestAnUploadWithATypedNilReaderIsAnErrorNotAPanic(t *testing.T) {
	g := newGateway(t, refusal(400, `"bad_request"`))
	for name, content := range map[string]any{
		"strings reader": (*strings.Reader)(nil),
		"bytes buffer":   (*bytes.Buffer)(nil),
	} {
		func() {
			defer func() {
				if caught := recover(); caught != nil {
					t.Errorf("%s: panic: %v", name, caught)
				}
			}()
			err := transcribe(g.client(), operations.CreateAudioTranscriptionsMultipartFile{FileName: "a.wav", Content: content})
			if err == nil || len(g.requests()) != 0 {
				t.Errorf("%s: error = %v, requests = %d", name, err, len(g.requests()))
			}
		}()
	}
}

func TestAnUploadWithAReaderSendsTheFile(t *testing.T) {
	g := newGateway(t, refusal(400, `"bad_request"`))
	_ = transcribe(g.client(), operations.CreateAudioTranscriptionsMultipartFile{
		FileName: "a.wav", Content: strings.NewReader("reader-content"),
	})
	if seen := g.requests(); len(seen) != 1 || !strings.Contains(seen[0].body, "reader-content") {
		t.Errorf("requests = %+v", seen)
	}
}

func TestAFileContentTypeIsSentAndChecked(t *testing.T) {
	g := newGateway(t, refusal(400, `"bad_request"`))
	file := operations.CreateAudioTranscriptionsMultipartFile{FileName: "a.bin", Content: []byte("x"),
		ContentType: melara.String("audio/x-test")}
	_ = transcribe(g.client(), file)
	if seen := g.requests(); len(seen) != 1 || !strings.Contains(seen[0].body, "Content-Type: audio/x-test\r\n") {
		t.Fatalf("requests = %+v", seen)
	}
	for _, good := range []struct{ declared, emitted string }{
		{"audio/wav; charset=utf-8", "audio/wav; charset=utf-8"},
		{"audio/wav\u00a0", "audio/wav"},
	} {
		file.ContentType = melara.String(good.declared)
		before := len(g.requests())
		_ = transcribe(g.client(), file)
		seen := g.requests()
		if len(seen) != before+1 || !strings.Contains(seen[before].body, "Content-Type: "+good.emitted+"\r\n") || strings.Contains(seen[before].body, "\u00a0") {
			t.Errorf("%q: requests = %+v", good.declared, seen)
		}
	}
	for _, bad := range []string{"audio/wav\r\nX-Injected: 1", "audio/wav\n", "not a type", "wav", "audio", "audio/", "/wav", "wav; a/b", "audio/wav; *0=foo"} {
		before := len(g.requests())
		file.ContentType = melara.String(bad)
		if err := transcribe(g.client(), file); err == nil || len(g.requests()) != before {
			t.Errorf("%q was sent (error = %v)", bad, err)
		}
	}
	if sent := len(g.requests()); sent != 3 {
		t.Errorf("requests = %d", sent)
	}
}

func TestRealtimeConnectHonorsTheTimeout(t *testing.T) {
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer slow.Close()
	defer close(release)
	client := melara.New(melara.WithServerURL(slow.URL), melara.WithSecurity("k"))
	for _, option := range []struct {
		client *melara.Melara
		call   []operations.Option
	}{
		{client, []operations.Option{operations.WithOperationTimeout(100 * time.Millisecond)}},
		{melara.New(melara.WithServerURL(slow.URL), melara.WithSecurity("k"), melara.WithTimeout(100*time.Millisecond)), nil},
	} {
		started := time.Now()
		_, err := option.client.Realtime.Connect(deadline(t), "m", option.call...)
		if err == nil || time.Since(started) > 3*time.Second {
			t.Errorf("error = %v after %s", err, time.Since(started))
		}
	}
}

type counting struct {
	mu   sync.Mutex
	keys []string
}

func (c *counting) Do(req *http.Request) (*http.Response, error) {
	c.mu.Lock()
	c.keys = append(c.keys, req.Header.Get("Authorization"))
	c.mu.Unlock()
	return http.DefaultTransport.RoundTrip(req)
}

func TestRealtimeGoesThroughACustomClient(t *testing.T) {
	s, ctx := newSession(t, func(ctx context.Context, socket *websocket.Conn, _ *session) {
		_ = socket.Write(ctx, websocket.MessageText, []byte(`{"type":"session.created"}`))
		_ = socket.Close(websocket.StatusNormalClosure, "")
	}), deadline(t)
	own := &counting{}
	client := melara.New(melara.WithServerURL(s.URL), melara.WithSecurity("k"), melara.WithClient(own))
	connection, err := client.Realtime.Connect(ctx, "m")
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	event, err := connection.Receive(ctx)
	if err != nil || event["type"] != "session.created" || len(own.keys) != 1 || own.keys[0] != "Bearer k" {
		t.Errorf("event = %v, error = %v, calls = %v", event, err, own.keys)
	}
}

func TestARedirectToAnotherOriginDropsTheKey(t *testing.T) {
	elsewhere := newGateway(t, answer{status: 200, body: emptyList})
	for name, target := range map[string]func(self string) string{
		"another port": func(string) string { return elsewhere.URL + "/models" },
		"same origin":  func(self string) string { return self + "/moved" },
	} {
		var final []string
		var server *httptest.Server
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/moved" {
				final = append(final, r.Header.Get("Authorization"))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(emptyList))
				return
			}
			http.Redirect(w, r, target(server.URL), http.StatusTemporaryRedirect)
		}))
		before := len(elsewhere.requests())
		if err := listModels(melara.New(melara.WithServerURL(server.URL), melara.WithSecurity("k"))); err != nil {
			t.Fatal(err)
		}
		server.Close()
		if name == "same origin" {
			if len(final) != 1 || final[0] != "Bearer k" {
				t.Errorf("%s: keys = %v", name, final)
			}
		} else if got := elsewhere.requests()[before].header.Get("Authorization"); got != "" {
			t.Errorf("%s received the key", name)
		}
	}
}

func TestAFractionalRetryAfterIsHonored(t *testing.T) {
	for _, header := range []string{"Retry-After", "Retry-After-Ms"} {
		value := map[string]string{"Retry-After": "0.05", "Retry-After-Ms": "50.5"}[header]
		first := refusal(429, `"rate_limit_exceeded"`)
		first.headers = map[string]string{header: value}
		g := newGateway(t, first, answer{status: 200, body: emptyList})
		started := time.Now()
		if err := listModels(g.client()); err != nil {
			t.Fatal(err)
		}
		if waited := time.Since(started); waited > 400*time.Millisecond || len(g.requests()) != 2 {
			t.Errorf("%s: waited %s over %d requests", header, waited, len(g.requests()))
		}
	}
}

func TestAStreamErrorWithoutACodeNamesTheStatus(t *testing.T) {
	g := newGateway(t, events(`{"error":{"message":"broke"}}`))
	res, err := g.client().Chat.Send(context.Background(),
		components.ChatRequest{Messages: userMessages(), Stream: melara.Bool(true)})
	if err != nil {
		t.Fatal(err)
	}
	for res.EventStream.Next() {
	}
	failure, ok := res.EventStream.Err().(*sdkerrors.APIError)
	if !ok || failure.Message != "200" {
		t.Errorf("error = %v", res.EventStream.Err())
	}
}

func TestResponsesRequestsCarryNoMetadataHeader(t *testing.T) {
	if _, found := reflect.TypeOf(operations.CreateResponsesRequest{}).FieldByName("XMelaraMetadata"); found {
		t.Error("the request still offers a header the other SDKs do not")
	}
}
