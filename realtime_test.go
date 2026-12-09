package melara_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/sdkerrors"
)

type session struct {
	*httptest.Server
	header      http.Header
	url         string
	subprotocol string
	received    string
	done        chan struct{}
}

func newSession(t *testing.T, script func(context.Context, *websocket.Conn, *session)) *session {
	t.Helper()
	s := &session{done: make(chan struct{})}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(s.done)
		s.header, s.url = r.Header.Clone(), r.URL.String()
		socket, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"realtime"}})
		if err != nil {
			return
		}
		s.subprotocol = socket.Subprotocol()
		script(r.Context(), socket, s)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *session) client() *melara.Melara {
	return melara.New(melara.WithServerURL(s.URL+"/v1/"), melara.WithSecurity("secret-key"),
		melara.WithAppName("Example"), melara.WithAppURL("https://app.example"))
}

func deadline(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func chatTurn(ctx context.Context, socket *websocket.Conn, s *session) {
	for _, text := range []string{"not json", `{"no":"type"}`, `{"type":"session.created"}`} {
		_ = socket.Write(ctx, websocket.MessageText, []byte(text))
	}
	_, data, _ := socket.Read(ctx)
	s.received = string(data)
	_ = socket.Write(ctx, websocket.MessageText, []byte(`{"type":"response.done"}`))
	_ = socket.Close(websocket.StatusNormalClosure, "")
}

func TestRealtimeSendsTheKeyAsAHeaderAndStreamsEvents(t *testing.T) {
	s, ctx := newSession(t, chatTurn), deadline(t)
	connection, err := s.client().Realtime.Connect(ctx, "voice model")
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	var seen []string
	for {
		event, err := connection.Receive(ctx)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		seen = append(seen, event["type"].(string))
		if event["type"] == "session.created" {
			if err := connection.Send(ctx, map[string]any{"type": "response.create"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	<-s.done
	if strings.Join(seen, ",") != "session.created,response.done" || s.received != `{"type":"response.create"}` {
		t.Errorf("events = %v, received = %s", seen, s.received)
	}
	if s.url != "/v1/realtime?model=voice+model" || s.subprotocol != "realtime" {
		t.Errorf("url = %s, subprotocol = %s", s.url, s.subprotocol)
	}
	for name, value := range map[string]string{
		"Authorization": "Bearer secret-key", "X-Melara-App-Name": "Example",
		"X-Melara-App-Url": "https://app.example", "User-Agent": "melara-go/" + melara.Version,
	} {
		if got := s.header.Get(name); got != value {
			t.Errorf("%s = %q", name, got)
		}
	}
}

func TestARealtimePolicyCloseKeepsCodeAndReason(t *testing.T) {
	s, ctx := newSession(t, func(_ context.Context, socket *websocket.Conn, _ *session) {
		_ = socket.Close(websocket.StatusPolicyViolation, "credential_withdrawn")
	}), deadline(t)
	connection, err := s.client().Realtime.Connect(ctx, "m")
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	_, err = connection.Receive(ctx)
	var failure *melara.RealtimeError
	if !errors.As(err, &failure) || failure.Code != 1008 || failure.Reason != "credential_withdrawn" {
		t.Fatalf("error = %v", err)
	}
}

func TestARefusedRealtimeUpgradeKeepsTheStatus(t *testing.T) {
	g := newGateway(t, refusal(403, `"plan_key"`))
	_, err := g.client().Realtime.Connect(deadline(t), "m")
	var failure *melara.RealtimeError
	if !errors.As(err, &failure) || failure.Code != 403 {
		t.Fatalf("error = %v", err)
	}
}

func TestRealtimeNeedsAKeyBeforeConnecting(t *testing.T) {
	clearEnvironment(t)
	g := newGateway(t, refusal(403, `"plan_key"`))
	_, err := melara.New(melara.WithServerURL(g.URL)).Realtime.Connect(deadline(t), "m")
	var failure *melara.RealtimeError
	if !errors.As(err, &failure) || len(g.requests()) != 0 {
		t.Fatalf("error = %v, requests = %d", err, len(g.requests()))
	}
}

func TestAClientSecretComesWithItsSocketAddress(t *testing.T) {
	g := newGateway(t, answer{status: 200, body: `{"value":"short-lived","expires_at":1900000000}`})
	client, ctx := accountClient(g), deadline(t)
	secret, err := client.Realtime.ClientSecrets.Create(ctx, "voice-model", 120)
	if err != nil {
		t.Fatal(err)
	}
	socket := "ws" + strings.TrimPrefix(g.URL, "http") + "/v1/realtime?model=voice-model"
	if secret.Value != "short-lived" || *secret.ExpiresAt != 1900000000 || secret.URL != socket {
		t.Errorf("secret = %+v", secret)
	}
	if _, err := client.Realtime.ClientSecrets.Create(ctx, "voice-model", 0); err != nil {
		t.Fatal(err)
	}
	seen := g.requests()
	for index, want := range []string{
		`{"session":{"type":"realtime","model":"voice-model"},"expires_after":{"anchor":"created_at","seconds":120}}`,
		`{"session":{"type":"realtime","model":"voice-model"}}`,
	} {
		if seen[index].path != "/v1/realtime/client_secrets" || !sameJSON(seen[index].body, want) {
			t.Errorf("call %d sent %s %s", index, seen[index].path, seen[index].body)
		}
	}
}

func TestARefusedClientSecretIsAnAPIError(t *testing.T) {
	for _, reply := range []answer{refusal(403, `"plan_key"`), {status: 200, body: `{"value":""}`}} {
		g := newGateway(t, reply)
		_, err := accountClient(g).Realtime.ClientSecrets.Create(deadline(t), "m", 0)
		var failure *sdkerrors.APIError
		if !errors.As(err, &failure) || failure.StatusCode != reply.status || len(g.requests()) != 1 {
			t.Errorf("status %d gave %v after %d requests", reply.status, err, len(g.requests()))
		}
	}
}
