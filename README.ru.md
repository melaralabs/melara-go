# Melara Go SDK

[English](https://github.com/melaralabs/melara-go/blob/main/README.md) | Русский

Официальный Go-клиент для Melara API: чат, Responses API, эмбеддинги, изображения, синтез и распознавание речи, список моделей, realtime-сессии и гардрейлы. Требуется Go 1.26.10 или новее.

```bash
go get github.com/melaralabs/melara-go
```

## Быстрый старт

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
		Content: components.CreateChatUserMessageContentStr("Привет"),
	})},
})
if err != nil {
	return err
}
if content, ok := res.ChatResult.Choices[0].Message.Content.Get(); ok && content != nil && content.Str != nil {
	fmt.Println(*content.Str)
}
```

## Конфигурация

По умолчанию клиент обращается к API Melara. Чтобы задать другой базовый URL, передайте `melara.WithServerURL` или установите `MELARA_BASE_URL` (включая `/v1`). Явный параметр имеет приоритет над окружением. API-ключ передается через `melara.WithSecurity` или `MELARA_API_KEY`; `melara.WithSecuritySource` принимает функцию, вызываемую для каждого запроса.

`WithAppName` и `WithAppURL` (или `MELARA_APP_NAME` и `MELARA_APP_URL`) идентифицируют приложение в каждом запросе (`X-Melara-App-Name` и `X-Melara-App-Url`). `operations.WithSetHeaders` переопределяет их для одного вызова.

Собственный HTTP-клиент (`melara.WithClient`) используется и для realtime-сессий. Стандартный `*http.Client` без собственной политики редиректов не пересылает API-ключ на другой origin; клиент другого типа использует собственное правило и для realtime должен возвращать тело upgrade-ответа без изменений.

## Таймауты и повторы

Клиент не ограничивает время ожидания ответа; лимит применяется только к подключению (10 секунд). Для собственного лимита передайте контекст с дедлайном, `melara.WithTimeout` для клиента или `operations.WithOperationTimeout` для одного вызова.

Запросы chat, responses, embeddings, images, speech, transcription и models при статусе 429 или серверной ошибке (500, 502, 503) повторяются до 10 секунд с учетом паузы от сервера; если пауза превышает 10 секунд, ошибка возвращается сразу. Остальные ошибки и уже тарифицированные генерации изображений не повторяются. Неудавшееся подключение повторяется; таймаут или разрыв соединения после отправки запроса не повторяется. Realtime-запросы не повторяются. Настройте повторы через `retry.Config` с `melara.WithRetryConfig` или `operations.WithRetries`.

## Возможности

- `client.Chat.Send` и `client.Responses.Send`
- `client.CallModel` для многошаговых циклов с инструментами, подтверждениями, клиентскими инструментами и стримингом событий
- `client.Search.Create` для веб-поиска
- `client.Embeddings.Generate`
- `client.Models.List` (поддерживает `operations.WithIncludeMetadata(true)`), возвращает список моделей в `res.Result`
- `client.Images.Generate` (URL или base64)
- `client.TTS.CreateSpeech` для синтеза речи (не забудьте закрыть возвращенный reader)
- `client.STT.CreateTranscriptionMultipart` для расшифровки аудиофайлов
- `client.Realtime` для голосовых и текстовых сессий в реальном времени
- `client.Guardrails` для управления гардрейлами рабочего пространства
- `github.com/melaralabs/melara-go/melaratest` для детерминированных офлайн-тестов HTTP/SSE

## Стриминг

Укажите `Stream: melara.Bool(true)` в запросе chat или responses, затем читайте `res.EventStream` и закройте его после завершения:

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

## Гардрейлы

Чтобы применить сохраненные гардрейлы рабочего пространства к одному запросу, укажите `Guardrails: []string{"strict-pii"}` в запросах chat, responses, embeddings, images, speech и transcription. Именованные гардрейлы дополняют правила ключа и рабочего пространства и не могут их ослаблять. В транскрибации действуют правила моделей, маршрутизации, приватности и лимитов; аудио и расшифровка не фильтруются. В realtime-сессиях действуют правила ключа и рабочего пространства.

Для управления гардрейлами создайте клиент с ключом управления:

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

Доступны также методы `Get`, `Update`, `Delete`, `Catalog`, `SetAssignments`, `AddPattern`, `RemovePattern` и `Test`. Ответы возвращаются в виде `json.RawMessage`.

Delete Guard и Comment Guard проверяют вызовы инструментов модели до их выполнения приложением. `ShellTools` задает ваши shell-инструменты, а `optionalnullable.From((*melara.DeleteGuard)(nil))` отключает защиту. Secrets Guard настраивается через запись `secrets` в `ContentFilterBuiltins`; при обновлении требуется `ExpectedRevision`.

## Realtime

`client.Realtime.Connect` открывает серверную голосовую или текстовую сессию. При нормальном закрытии `Receive` возвращает `io.EOF`; при аварийном закрытии или отказе подключения возвращается `*melara.RealtimeError` с полями `Code` и `Reason`.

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

Для браузера вызовите `client.Realtime.ClientSecrets.Create` на сервере и передайте полученные `Value` и `URL` на страницу. Короткоживущий секрет открывает одну сессию без раскрытия вашего API-ключа.

## Ошибки

```go
var noCredits *sdkerrors.PaymentRequiredResponseError
if errors.As(err, &noCredits) {
	fmt.Println(noCredits.Error_.Code) // например, no_credits или credits_exhausted
}
```

Ошибки содержат код Melara, сообщение, тело и HTTP-ответ. Детали ошибок предназначены для разработчиков, не для показа конечным пользователям.

## Лицензия

Apache-2.0
