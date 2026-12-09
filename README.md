# Melara Go SDK

English | [Русский](https://github.com/melaralabs/melara-go/blob/main/README.ru.md)

The official Go client for the Melara API: chat, responses, embeddings, images, speech, transcription, model listing, realtime sessions and guardrails. Go 1.26.10 or later is required.

```bash
go get github.com/melaralabs/melara-go
```

## Quick start

```go
import (
	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/components"
)

client := melara.New(
	melara.WithSecurity(os.Getenv("MELARA_API_KEY")),
	melara.WithAppName("Example app"),
	melara.WithAppURL("https://app.example"),
)
model := "your-model-id"
res, err := client.Chat.Send(ctx, components.ChatRequest{
	Model: &model,
	Messages: []components.ChatMessages{components.CreateChatMessagesUser(components.ChatUserMessage{
		Role:    components.ChatUserMessageRoleUser,
		Content: components.CreateChatUserMessageContentStr("Hello"),
	})},
})
if err != nil {
	return err
}
if content, ok := res.ChatResult.Choices[0].Message.Content.Get(); ok && content != nil && content.Str != nil {
	fmt.Println(*content.Str)
}
```

## Configuration

The client calls Melara's API by default. To use another base URL, pass `melara.WithServerURL` or set `MELARA_BASE_URL`, including `/v1`. An explicit value takes precedence over the environment. The API key comes from `melara.WithSecurity` or `MELARA_API_KEY`; `melara.WithSecuritySource` takes a function that is called for each request.

`WithAppName` and `WithAppURL` (or `MELARA_APP_NAME` and `MELARA_APP_URL`) identify your app on every request, sent as `X-Melara-App-Name` and `X-Melara-App-Url`. `operations.WithSetHeaders` overrides them for one call.

A client of your own (`melara.WithClient`) also carries realtime sessions. An `*http.Client` without its own redirect rule keeps your API key on one origin; a client of another type that follows redirects itself uses its own rule, and for realtime it must return the upgrade response body as it received it.

## Timeouts and retries

The client waits as long as a reply takes; only connecting is limited, to 10 seconds. To set a limit of your own, pass a context with a deadline, `melara.WithTimeout` for the client or `operations.WithOperationTimeout` for one call.

A chat, responses, embeddings, image, speech, transcription or model list request that gets a rate limit (429) or a server error (500, 502 or 503) is tried again for up to 10 seconds, after the wait the server asks for when it gives one; if that wait does not fit in the 10 seconds, the error is returned straight away. Any other error, such as a model that is not found, is not retried, and neither is an image request whose result was already billed. A connection that never reached the server is tried again. A request that times out or loses its connection after it was sent is never sent again, because the first attempt may already have been billed. Realtime requests are never retried. Pass your own `retry.Config` with `melara.WithRetryConfig` or `operations.WithRetries` to change this.

## What you can call

- `client.Chat.Send` and `client.Responses.Send`
- `client.CallModel` for multi-turn tool loops with approvals, manual client tools, and streaming events
- `client.Search.Create` for paid web search
- `client.Embeddings.Generate`
- `client.Models.List` (supports `operations.WithIncludeMetadata(true)`), which returns the model records in `res.Result`
- `client.Images.Generate`, which returns URL or base64 images
- `client.TTS.CreateSpeech` for text to speech; close the returned reader
- `client.STT.CreateTranscriptionMultipart` for speech to text, with an uploaded audio file
- `client.Realtime` for live voice and text sessions (below)
- `client.Guardrails` to manage a workspace's guardrails (below)
- `github.com/melaralabs/melara-go/melaratest` for deterministic offline HTTP/SSE testing

## Streaming

Set `Stream: melara.Bool(true)` on a chat or responses request, then read `res.EventStream` and close it when you are done:

```go
stream := res.EventStream
defer stream.Close()
for stream.Next() {
	for _, choice := range stream.Value().Data.Choices {
		if text, ok := choice.Delta.Content.Get(); ok && text != nil {
			fmt.Print(*text)
		}
	}
}
if err := stream.Err(); err != nil {
	return err
}
```

## Guardrails

To check one request against guardrails saved in your workspace, name them in `Guardrails: []string{"strict-pii"}` on chat, responses, embeddings, image, speech and transcription requests. Named guardrails come on top of your key and workspace rules and can never lift them. On transcription their model, routing, privacy and spending rules apply; the audio and the transcript are not checked for content. Realtime sessions take no names; your key and workspace rules still apply there.

To manage them, create a client with a management key:

```go
admin := melara.New(melara.WithSecurity(os.Getenv("MELARA_MANAGEMENT_KEY")))
listed, err := admin.Guardrails.List(ctx, workspaceID)
_, err = admin.Guardrails.Create(ctx, workspaceID, melara.GuardrailFields{
	Name:         melara.String("strict-tools"),
	DeleteGuard:  optionalnullable.From(&melara.DeleteGuard{Action: "block"}),
	CommentGuard: optionalnullable.From(&melara.CommentGuard{Action: "refuse", MaxLines: melara.Int(2)}),
	ShellTools:   []string{"run_script"},
})
```

It also has `Get`, `Update`, `Delete`, `Catalog`, `SetAssignments`, `AddPattern`, `RemovePattern` and `Test`. Answers are the JSON the API returned (`json.RawMessage`).

Delete Guard and Comment Guard are settings of a saved guardrail. They check the tool calls a model sends back, before your app runs them. `ShellTools` names your own shell tools, and `optionalnullable.From((*melara.DeleteGuard)(nil))` turns a guard off in that guardrail. Secrets Guard is the `secrets` entry of `ContentFilterBuiltins`; an `Update` that changes it needs `ExpectedRevision`.

## Realtime

`client.Realtime.Connect` opens a voice and text session from your server. `Receive` returns `io.EOF` when the server ends the session normally; an abnormal close or a refused connection is a `*melara.RealtimeError` with its `Code` and `Reason`.

```go
session, err := client.Realtime.Connect(ctx, "your-realtime-model")
if err != nil {
	return err
}
defer session.Close()
err = session.Send(ctx, map[string]any{"type": "response.create"})
for err == nil {
	var event melara.RealtimeEvent
	event, err = session.Receive(ctx)
	if event["type"] == "response.done" {
		break
	}
}
```

For a browser app, call `client.Realtime.ClientSecrets.Create` on your server and hand the returned `Value` and `URL` to the page. The secret is short-lived and opens one session without exposing your API key.

## Errors

```go
var noCredits *sdkerrors.PaymentRequiredResponseError
if errors.As(err, &noCredits) {
	fmt.Println(noCredits.Error_.Code) // for example no_credits or credits_exhausted
}
```

Errors keep the Melara error code and message, the response body and the HTTP response. Error details are meant for developers; show your own message to end users.

## License

Apache-2.0
