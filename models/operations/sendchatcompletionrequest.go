package operations

import (
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/types/stream"
)

type SendChatCompletionRequestRequest struct {
	ChatRequest components.ChatRequest `request:"mediaType=application/json"`
}

func (s *SendChatCompletionRequestRequest) GetChatRequest() components.ChatRequest {
	if s == nil {
		return components.ChatRequest{}
	}
	return s.ChatRequest
}

type SendChatCompletionRequestResponseType string

const (
	SendChatCompletionRequestResponseTypeChatResult  SendChatCompletionRequestResponseType = "ChatResult"
	SendChatCompletionRequestResponseTypeEventStream SendChatCompletionRequestResponseType = "event-stream"
)

type SendChatCompletionRequestResponse struct {
	ChatResult  *components.ChatResult                                `queryParam:"inline" union:"member"`
	EventStream *stream.EventStream[components.ChatStreamingResponse] `queryParam:"inline" union:"member"`

	Type SendChatCompletionRequestResponseType
}

func CreateSendChatCompletionRequestResponseChatResult(chatResult components.ChatResult) SendChatCompletionRequestResponse {
	typ := SendChatCompletionRequestResponseTypeChatResult

	return SendChatCompletionRequestResponse{
		ChatResult: &chatResult,
		Type:       typ,
	}
}

func CreateSendChatCompletionRequestResponseEventStream(eventStream *stream.EventStream[components.ChatStreamingResponse]) SendChatCompletionRequestResponse {
	typ := SendChatCompletionRequestResponseTypeEventStream

	return SendChatCompletionRequestResponse{
		EventStream: eventStream,
		Type:        typ,
	}
}

func (u *SendChatCompletionRequestResponse) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = SendChatCompletionRequestResponse{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	var candidates []utils.UnionCandidate

	// Collect all valid candidates
	var chatResult components.ChatResult = components.ChatResult{}
	if err := utils.UnmarshalJSON(data, &chatResult, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  SendChatCompletionRequestResponseTypeChatResult,
			Value: &chatResult,
		})
	}

	var eventStream *stream.EventStream[components.ChatStreamingResponse] = &stream.EventStream[components.ChatStreamingResponse]{}
	if err := utils.UnmarshalJSON(data, &eventStream, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  SendChatCompletionRequestResponseTypeEventStream,
			Value: eventStream,
		})
	}

	if len(candidates) == 0 {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "SendChatCompletionRequestResponse")
	}

	// Pick the best candidate using multi-stage filtering
	best := utils.PickBestUnionCandidate(candidates, data)
	if best == nil {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "SendChatCompletionRequestResponse")
	}

	// Set the union type and value based on the best candidate
	u.Type = best.Type.(SendChatCompletionRequestResponseType)
	switch best.Type {
	case SendChatCompletionRequestResponseTypeChatResult:
		u.ChatResult = best.Value.(*components.ChatResult)
		return nil
	case SendChatCompletionRequestResponseTypeEventStream:
		u.EventStream = best.Value.(*stream.EventStream[components.ChatStreamingResponse])
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "SendChatCompletionRequestResponse")
}

func (u SendChatCompletionRequestResponse) MarshalJSON() ([]byte, error) {
	if u.ChatResult != nil {
		return utils.MarshalJSON(u.ChatResult, "", true)
	}

	if u.EventStream != nil {
		return utils.MarshalJSON(u.EventStream, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "SendChatCompletionRequestResponse")
}
