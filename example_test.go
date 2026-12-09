package melara_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	melara "github.com/melaralabs/melara-go"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/models/sdkerrors"
	"github.com/melaralabs/melara-go/optionalnullable"
)

func Example_chat() {
	ctx := context.Background()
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
		Guardrails: []string{"strict-pii"},
	})
	var noCredits *sdkerrors.PaymentRequiredResponseError
	if errors.As(err, &noCredits) {
		fmt.Println(noCredits.Error_.Code)
		return
	}
	if err != nil {
		return
	}
	if content, ok := res.ChatResult.Choices[0].Message.Content.Get(); ok && content != nil && content.Str != nil {
		fmt.Println(*content.Str)
	}
}

func Example_streaming() {
	ctx := context.Background()
	client := melara.New()
	model := "your-model-id"
	res, err := client.Chat.Send(ctx, components.ChatRequest{
		Model: &model,
		Messages: []components.ChatMessages{components.CreateChatMessagesUser(components.ChatUserMessage{
			Role:    components.ChatUserMessageRoleUser,
			Content: components.CreateChatUserMessageContentStr("Hello"),
		})},
		Stream: melara.Bool(true),
	})
	if err != nil {
		return
	}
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
		fmt.Println(err)
	}
}

func Example_realtime() {
	ctx := context.Background()
	client := melara.New()
	session, err := client.Realtime.Connect(ctx, "your-realtime-model")
	if err != nil {
		return
	}
	defer session.Close()
	err = session.Send(ctx, map[string]any{"type": "response.create",
		"response": map[string]any{"output_modalities": []string{"text"}}})
	for err == nil {
		var event melara.RealtimeEvent
		event, err = session.Receive(ctx)
		if event["type"] == "response.output_text.delta" {
			fmt.Print(event["delta"])
		}
		if event["type"] == "response.done" {
			break
		}
	}
	if err != nil && !errors.Is(err, io.EOF) {
		fmt.Println(err)
	}
}

func Example_guardrails() {
	ctx := context.Background()
	admin := melara.New(melara.WithSecurity(os.Getenv("MELARA_MANAGEMENT_KEY")))
	workspaceID := "your-workspace-id"
	listed, err := admin.Guardrails.List(ctx, workspaceID)
	if err != nil {
		return
	}
	fmt.Println(string(listed))
	_, _ = admin.Guardrails.Create(ctx, workspaceID, melara.GuardrailFields{
		Name:         melara.String("strict-tools"),
		DeleteGuard:  optionalnullable.From(&melara.DeleteGuard{Action: "block"}),
		CommentGuard: optionalnullable.From(&melara.CommentGuard{Action: "refuse", MaxLines: melara.Int(2)}),
		ShellTools:   []string{"run_script"},
	})
}
