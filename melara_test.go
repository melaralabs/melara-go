package melara_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
)

type recorded struct {
	method, path, body string
	header             http.Header
}

type gateway struct {
	*httptest.Server
	mu      sync.Mutex
	seen    []recorded
	answers []answer
}

type answer struct {
	status  int
	body    string
	headers map[string]string
}

const emptyList = `{"object":"list","data":[]}`

func newGateway(t *testing.T, answers ...answer) *gateway {
	t.Helper()
	g := &gateway{answers: answers}
	g.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		g.mu.Lock()
		g.seen = append(g.seen, recorded{r.Method, r.URL.Path, string(body), r.Header.Clone()})
		next := g.answers[min(len(g.seen), len(g.answers))-1]
		g.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		for name, value := range next.headers {
			w.Header().Set(name, value)
		}
		w.WriteHeader(next.status)
		_, _ = io.WriteString(w, next.body)
	}))
	t.Cleanup(g.Close)
	return g
}

func (g *gateway) requests() []recorded {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]recorded(nil), g.seen...)
}

func (g *gateway) client(opts ...melara.SDKOption) *melara.Melara {
	return melara.New(append([]melara.SDKOption{melara.WithServerURL(g.URL), melara.WithSecurity("k")}, opts...)...)
}

func clearEnvironment(t *testing.T) {
	for _, name := range []string{"MELARA_API_KEY", "MELARA_BASE_URL", "MELARA_APP_NAME", "MELARA_APP_URL"} {
		t.Setenv(name, "")
	}
}

func userMessages() []components.ChatMessages {
	return []components.ChatMessages{components.CreateChatMessagesUser(components.ChatUserMessage{
		Role: components.ChatUserMessageRoleUser, Content: components.CreateChatUserMessageContentStr("hi"),
	})}
}

func chat(client *melara.Melara) error {
	model := "maker/model"
	_, err := client.Chat.Send(context.Background(), components.ChatRequest{Model: &model, Messages: userMessages()})
	return err
}

func listModels(client *melara.Melara) error {
	_, err := client.Models.List(context.Background())
	return err
}

func generateImage(client *melara.Melara) error {
	_, err := client.Images.Generate(context.Background(), components.ImageGenerationRequest{Model: "m", Prompt: "p"})
	return err
}

func refusal(status int, code string) answer {
	return answer{status: status, body: `{"error":{"code":` + code + `,"message":"no"}}`}
}

func TestEnvironmentSuppliesKeyServerAndAttribution(t *testing.T) {
	clearEnvironment(t)
	g := newGateway(t, answer{status: 200, body: emptyList})
	t.Setenv("MELARA_API_KEY", "from-environment")
	t.Setenv("MELARA_BASE_URL", g.URL+"/v1")
	t.Setenv("MELARA_APP_NAME", "Example")
	t.Setenv("MELARA_APP_URL", "https://app.example")
	_ = listModels(melara.New())
	seen := g.requests()
	if len(seen) != 1 {
		t.Fatalf("requests: %d", len(seen))
	}
	want := map[string]string{
		"Authorization": "Bearer from-environment", "X-Melara-App-Name": "Example",
		"X-Melara-App-Url": "https://app.example", "User-Agent": "melara-go/" + melara.Version,
		"Http-Referer": "", "X-Title": "",
	}
	for name, value := range want {
		if got := seen[0].header.Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if seen[0].path != "/v1/models" {
		t.Errorf("path = %s", seen[0].path)
	}
}

func TestOptionsAndCallHeadersWinOverTheEnvironment(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("MELARA_APP_NAME", "env")
	g := newGateway(t, answer{status: 200, body: emptyList})
	client := g.client(melara.WithAppName("client"), melara.WithAppURL("https://client.example"))
	_ = listModels(client)
	_, _ = client.Models.List(context.Background(),
		operations.WithSetHeaders(map[string]string{"X-Melara-App-Name": "call"}))
	seen := g.requests()
	if got := seen[0].header.Get("X-Melara-App-Name"); got != "client" {
		t.Errorf("client name = %q", got)
	}
	if got := seen[1].header.Get("X-Melara-App-Name"); got != "call" {
		t.Errorf("call name = %q", got)
	}
}

type capture struct{ url string }

func (c *capture) Do(r *http.Request) (*http.Response, error) {
	c.url = r.URL.String()
	return nil, errors.New("stop")
}

func TestDefaultServerIsThePublishedEndpoint(t *testing.T) {
	clearEnvironment(t)
	own, err := os.ReadFile("endpoints.json")
	if err != nil {
		t.Fatal(err)
	}
	if shared, err := os.ReadFile("../endpoints.json"); err == nil && string(shared) != string(own) {
		t.Error("endpoints.json differs from the one every SDK shares")
	}
	sent := &capture{}
	_ = listModels(melara.New(melara.WithClient(sent), melara.WithSecurity("k")))
	base := strings.Split(strings.Split(string(own), `"baseUrl"`)[1], `"`)[1]
	if sent.url != strings.TrimRight(base, "/")+"/models" {
		t.Errorf("url = %q", sent.url)
	}
}

func TestStringAndNumberErrorCodesBecomeTypedErrors(t *testing.T) {
	g := newGateway(t, refusal(402, `"no_credits"`))
	var payment *sdkerrors.PaymentRequiredResponseError
	if err := chat(g.client()); !errors.As(err, &payment) {
		t.Fatalf("error = %v", err)
	}
	if fmt.Sprint(payment.Error_.Code) != "no_credits" {
		t.Errorf("code = %v", payment.Error_.Code)
	}
	g = newGateway(t, answer{status: 429, body: `{"error":{"code":429}}`, headers: map[string]string{"retry-after": "3600"}})
	var limited *sdkerrors.TooManyRequestsResponseError
	if err := chat(g.client()); !errors.As(err, &limited) {
		t.Fatalf("error = %v", err)
	}
	if fmt.Sprint(limited.Error_.Code) != "429" {
		t.Errorf("code = %v", limited.Error_.Code)
	}
}

func TestStatusesOutsideTheSetAreSentOnce(t *testing.T) {
	for _, status := range []int{400, 401, 402, 403, 404, 408, 409, 413, 422, 501, 504, 524} {
		g := newGateway(t, refusal(status, `"no"`))
		_ = chat(g.client())
		if got := len(g.requests()); got != 1 {
			t.Errorf("%d: sent %d times", status, got)
		}
	}
}

func TestStatusesInTheSetAreRetried(t *testing.T) {
	for _, status := range []int{429, 500, 502, 503} {
		refused := refusal(status, `"busy"`)
		refused.headers = map[string]string{"retry-after-ms": "5"}
		g := newGateway(t, refused, answer{status: 200, body: emptyList})
		_ = listModels(g.client())
		if got := len(g.requests()); got != 2 {
			t.Errorf("%d: sent %d times", status, got)
		}
	}
}

func TestAWaitThatDoesNotFitTheWindowSendsNothingMore(t *testing.T) {
	refused := refusal(429, `"daily_limit_exceeded"`)
	refused.headers = map[string]string{"retry-after": "11"}
	g := newGateway(t, refused)
	started := time.Now()
	_ = listModels(g.client())
	if len(g.requests()) != 1 || time.Since(started) > 2*time.Second {
		t.Errorf("sent %d times after %s", len(g.requests()), time.Since(started))
	}
}

func TestAnImageAnswerAlreadyBilledIsNotAskedForAgain(t *testing.T) {
	for _, body := range []string{
		`{"detail":{"error":{"code":"invalid_response"}}}`,
		`{"error":{"message":"bad image","code":"invalid_response"}}`,
		`{"error":{"message":"502: {'error': {'code': 'invalid_response'}}","code":"502"}}`,
	} {
		g := newGateway(t, answer{status: 502, body: body, headers: map[string]string{"retry-after-ms": "5"}})
		_ = generateImage(g.client())
		if got := len(g.requests()); got != 1 {
			t.Errorf("%s: sent %d times", body, got)
		}
	}
}

func TestARequestThatMayHaveArrivedIsNeverSentAgain(t *testing.T) {
	var arrived atomic.Int32
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		arrived.Add(1)
		<-release
	}))
	defer server.Close()
	defer close(release)
	transport := &http.Transport{ResponseHeaderTimeout: 50 * time.Millisecond}
	client := melara.New(melara.WithServerURL(server.URL), melara.WithSecurity("k"),
		melara.WithClient(&http.Client{Transport: transport}))
	_ = chat(client)
	if got := arrived.Load(); got != 1 {
		t.Errorf("sent %d times", got)
	}
}

type refusing struct{ attempts atomic.Int32 }

func (r *refusing) Do(*http.Request) (*http.Response, error) {
	if r.attempts.Add(1) == 1 {
		return nil, &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
	}
	return nil, errors.New("stop")
}

func TestAConnectionThatNeverOpenedIsTriedAgain(t *testing.T) {
	transport := &refusing{}
	_ = chat(melara.New(melara.WithServerURL("http://gateway.invalid"), melara.WithSecurity("k"),
		melara.WithClient(transport)))
	if got := transport.attempts.Load(); got != 2 {
		t.Errorf("attempts = %d", got)
	}
}

func TestOnlyTheListedRoutesAreCalled(t *testing.T) {
	listed, err := os.ReadFile("testdata/routes.txt")
	if err != nil {
		t.Fatal(err)
	}
	g := newGateway(t, refusal(404, `"model_not_found"`))
	client := g.client()
	ctx := context.Background()
	_ = chat(client)
	_ = listModels(client)
	_ = generateImage(client)
	_, _ = client.Responses.Send(ctx, components.ResponsesRequest{})
	_, _ = client.Embeddings.Generate(ctx, operations.CreateEmbeddingsRequest{
		Model: "m", Input: operations.CreateInputUnionStr("a"),
	})
	_, _ = client.TTS.CreateSpeech(ctx, components.SpeechRequest{Model: "m", Input: components.CreateSpeechInputStr("a")})
	_, _ = client.STT.CreateTranscriptionMultipart(ctx, operations.CreateAudioTranscriptionsMultipartRequest{
		Model: "m", File: &operations.CreateAudioTranscriptionsMultipartFile{FileName: "a.wav", Content: []byte("x")},
	})
	_, _ = client.Realtime.ClientSecrets.Create(ctx, "m", 0)
	_, _ = client.Realtime.Connect(ctx, "m")
	seen := g.requests()
	if len(seen) != 9 {
		t.Fatalf("requests: %d", len(seen))
	}
	for _, request := range seen {
		if !slices.Contains(strings.Fields(string(listed)), request.path) {
			t.Errorf("%s is not in testdata/routes.txt", request.path)
		}
	}
}
