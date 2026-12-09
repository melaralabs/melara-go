package melara_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/operations"
	"github.com/melaralabs/melara-go/models/sdkerrors"
)

const chatBody = `{"id":"c","object":"chat.completion","created":0,"model":"m","system_fingerprint":null,
"choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"hi"}}],
"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`

const sparseResponse = `{"id":"r","created_at":0,"model":"m","object":"response","status":"completed","output":[],
"parallel_tool_calls":null,"tool_choice":null,"tools":null,"store":null,"text":null,
"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2,"input_tokens_details":null,"output_tokens_details":null}}`

func events(frames ...string) answer {
	body := ""
	for _, frame := range frames {
		body += "data: " + strings.ReplaceAll(frame, "\n", "") + "\n\n"
	}
	return answer{status: 200, body: body + "data: [DONE]\n\n", headers: map[string]string{"Content-Type": "text/event-stream"}}
}

func TestModelListingHasTheGatewayShape(t *testing.T) {
	g := newGateway(t, answer{status: 200, body: `{"object":"list","data":[{"id":"m","object":"model","created":0,
"owned_by":"melara","mode":"chat","max_input_tokens":10,"max_output_tokens":5,"metadata":{"fallbacks":["n"]}}]}`})
	res, err := g.client().Models.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	model := res.Result.Data[0]
	if model.OwnedBy != "melara" || *model.MaxOutputTokens != 5 || model.Metadata["fallbacks"][0] != "n" ||
		res.Result.Object != "list" {
		t.Errorf("model = %+v", model)
	}
}

func TestAnImageAnswerKeepsItsRevisedPrompt(t *testing.T) {
	g := newGateway(t, answer{status: 200,
		body: `{"created":0,"data":[{"url":"https://image.example/a","revised_prompt":"better"}]}`})
	res, err := g.client().Images.Generate(context.Background(), components.ImageGenerationRequest{Model: "m", Prompt: "p"})
	if err != nil {
		t.Fatal(err)
	}
	data := res.ImageGenerationResponse.Data[0]
	if *data.URL != "https://image.example/a" || *data.RevisedPrompt != "better" {
		t.Errorf("data = %+v", data)
	}
}

func TestEveryRequestKindCarriesGuardrailNames(t *testing.T) {
	g := newGateway(t, refusal(400, `"bad_request"`))
	client, ctx, names := g.client(), context.Background(), []string{"block-secrets", "no-pii"}
	_, _ = client.Chat.Send(ctx, components.ChatRequest{Messages: userMessages(), Guardrails: names})
	_, _ = client.Responses.Send(ctx, components.ResponsesRequest{Guardrails: names})
	_, _ = client.Embeddings.Generate(ctx, operations.CreateEmbeddingsRequest{
		Model: "m", Input: operations.CreateInputUnionStr("a"), Guardrails: names})
	_, _ = client.Images.Generate(ctx, components.ImageGenerationRequest{Model: "m", Prompt: "p", Guardrails: names})
	_, _ = client.TTS.CreateSpeech(ctx, components.SpeechRequest{
		Model: "m", Input: components.CreateSpeechInputStr("a"), Guardrails: names})
	_, _ = client.STT.CreateTranscriptionMultipart(ctx, operations.CreateAudioTranscriptionsMultipartRequest{
		Model: "m", Guardrails: names,
		File: &operations.CreateAudioTranscriptionsMultipartFile{FileName: "a.wav", Content: []byte("audio")}})
	seen := g.requests()
	if len(seen) != 6 {
		t.Fatalf("requests: %d", len(seen))
	}
	for _, request := range seen[:5] {
		var body struct{ Guardrails []string }
		if err := json.Unmarshal([]byte(request.body), &body); err != nil || strings.Join(body.Guardrails, ",") != "block-secrets,no-pii" {
			t.Errorf("%s sent %q (%v)", request.path, body.Guardrails, err)
		}
	}
	form := seen[5].body
	for _, part := range []string{`name="guardrails[]"` + "\r\n\r\nblock-secrets", `name="guardrails[]"` + "\r\n\r\nno-pii",
		`filename="a.wav"`} {
		if !strings.Contains(form, part) {
			t.Errorf("transcription form lacks %q", part)
		}
	}
}

func TestLegacyAttributionHeadersBecomeMelaraHeaders(t *testing.T) {
	clearEnvironment(t)
	g := newGateway(t, answer{status: 200, body: emptyList})
	client := g.client(melara.WithAppName("client"))
	_, _ = client.Models.List(context.Background(), operations.WithSetHeaders(
		map[string]string{"HTTP-Referer": "https://app.example", "X-Title": "Legacy"}))
	_, _ = client.Models.List(context.Background(), operations.WithSetHeaders(
		map[string]string{"X-Title": "Legacy", "X-Melara-App-Name": "Explicit"}))
	seen := g.requests()
	for index, want := range []map[string]string{
		{"X-Melara-App-Name": "Legacy", "X-Melara-App-Url": "https://app.example", "X-Title": "", "Http-Referer": ""},
		{"X-Melara-App-Name": "Explicit", "X-Title": ""},
	} {
		for name, value := range want {
			if got := seen[index].header.Get(name); got != value {
				t.Errorf("call %d %s = %q, want %q", index, name, got, value)
			}
		}
	}
}

func TestAnHTTPErrorShowsOneMessageAndKeepsTheDetail(t *testing.T) {
	g := newGateway(t, refusal(402, `"no_credits"`))
	err := chat(g.client())
	var failure *sdkerrors.PaymentRequiredResponseError
	if !errors.As(err, &failure) {
		t.Fatalf("error = %v", err)
	}
	if err.Error() != "The API request failed." || failure.Error_.Code != "no_credits" || failure.Error_.Message != "no" {
		t.Errorf("error = %q, detail = %+v", err.Error(), failure.Error_)
	}
	if failure.RawResponse == nil || failure.RawResponse.StatusCode != 402 || !strings.Contains(failure.Body, "no_credits") {
		t.Errorf("status and body are lost: %+v", failure)
	}
}

func TestAnErrorInsideAStreamIsTyped(t *testing.T) {
	for code, target := range map[string]any{
		`"no_credits"`: new(*sdkerrors.PaymentRequiredResponseError), `"credits_exhausted"`: new(*sdkerrors.PaymentRequiredResponseError),
		`"files_disabled"`: new(*sdkerrors.ForbiddenResponseError), `"429"`: new(*sdkerrors.TooManyRequestsResponseError),
		`429`: new(*sdkerrors.TooManyRequestsResponseError), `"provider_failed"`: new(*sdkerrors.APIError),
	} {
		g := newGateway(t, events(`{"error":{"code":`+code+`,"message":"no"}}`))
		client, ctx := g.client(), context.Background()
		chatted, err := client.Chat.Send(ctx, components.ChatRequest{Messages: userMessages(), Stream: melara.Bool(true)})
		if err != nil {
			t.Fatal(err)
		}
		for chatted.EventStream.Next() {
		}
		answered, err := client.Responses.Send(ctx, components.ResponsesRequest{Stream: melara.Bool(true)})
		if err != nil {
			t.Fatal(err)
		}
		for answered.EventStream.Next() {
		}
		drawn, err := client.Images.Generate(ctx,
			components.ImageGenerationRequest{Model: "m", Prompt: "p", Stream: melara.Bool(true)})
		if err != nil {
			t.Fatal(err)
		}
		for drawn.EventStream.Next() {
		}
		for _, failure := range []error{chatted.EventStream.Err(), answered.EventStream.Err(), drawn.EventStream.Err()} {
			if !errors.As(failure, target) {
				t.Errorf("%s gave %T %v", code, failure, failure)
			}
		}
	}
}

func TestASparseResponsesAnswerDecodes(t *testing.T) {
	g := newGateway(t, answer{status: 200, body: sparseResponse})
	res, err := g.client().Responses.Send(context.Background(), components.ResponsesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if res.OpenResponsesResult.ID != "r" || len(res.OpenResponsesResult.Output) != 0 {
		t.Errorf("result = %+v", res.OpenResponsesResult)
	}
}

func TestSparseResponsesStreamEventsDecode(t *testing.T) {
	g := newGateway(t, events(
		`{"type":"response.output_text.delta","content_index":0,"delta":"Hi","item_id":"m","output_index":0,"sequence_number":1}`,
		`{"type":"response.output_text.done","content_index":0,"text":"Hi","item_id":"m","output_index":0}`,
		`{"type":"response.completed","response":`+sparseResponse+`}`))
	res, err := g.client().Responses.Send(context.Background(), components.ResponsesRequest{Stream: melara.Bool(true)})
	if err != nil {
		t.Fatal(err)
	}
	count, total := 0, int64(0)
	for res.EventStream.Next() {
		count++
		if done := res.EventStream.Value().Data.StreamEventsResponseCompleted; done != nil {
			if usage, ok := done.Response.Usage.Get(); ok && usage != nil {
				total = usage.TotalTokens
			}
		}
	}
	if err := res.EventStream.Err(); err != nil || count != 3 || total != 2 {
		t.Errorf("events = %d, total = %d, error = %v", count, total, err)
	}
}

func TestAChatStreamYieldsItsChunks(t *testing.T) {
	chunk := strings.NewReplacer(`"message"`, `"delta"`, `"chat.completion"`, `"chat.completion.chunk"`).Replace(chatBody)
	g := newGateway(t, events(chunk))
	res, err := g.client().Chat.Send(context.Background(), components.ChatRequest{Messages: userMessages(),
		Stream: melara.Bool(true)})
	if err != nil {
		t.Fatal(err)
	}
	chunks := 0
	for res.EventStream.Next() {
		chunks++
	}
	if chunks != 1 || res.EventStream.Err() != nil {
		t.Errorf("chunks = %d, error = %v", chunks, res.EventStream.Err())
	}
}
