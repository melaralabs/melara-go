package operations

import (
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/models/components"
	"github.com/melaralabs/melara-go/types/stream"
)

type CreateResponsesRequest struct {
	ResponsesRequest components.ResponsesRequest `request:"mediaType=application/json"`
}

func (c *CreateResponsesRequest) GetResponsesRequest() components.ResponsesRequest {
	if c == nil {
		return components.ResponsesRequest{}
	}
	return c.ResponsesRequest
}

type CreateResponsesResponseType string

const (
	CreateResponsesResponseTypeOpenResponsesResult CreateResponsesResponseType = "OpenResponsesResult"
	CreateResponsesResponseTypeEventStream         CreateResponsesResponseType = "event-stream"
)

type CreateResponsesResponse struct {
	OpenResponsesResult *components.OpenResponsesResult                            `queryParam:"inline" union:"member"`
	EventStream         *stream.EventStream[components.ResponsesStreamingResponse] `queryParam:"inline" union:"member"`

	Type CreateResponsesResponseType
}

func CreateCreateResponsesResponseOpenResponsesResult(openResponsesResult components.OpenResponsesResult) CreateResponsesResponse {
	typ := CreateResponsesResponseTypeOpenResponsesResult

	return CreateResponsesResponse{
		OpenResponsesResult: &openResponsesResult,
		Type:                typ,
	}
}

func CreateCreateResponsesResponseEventStream(eventStream *stream.EventStream[components.ResponsesStreamingResponse]) CreateResponsesResponse {
	typ := CreateResponsesResponseTypeEventStream

	return CreateResponsesResponse{
		EventStream: eventStream,
		Type:        typ,
	}
}

func (u *CreateResponsesResponse) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = CreateResponsesResponse{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	var candidates []utils.UnionCandidate

	// Collect all valid candidates
	var openResponsesResult components.OpenResponsesResult = components.OpenResponsesResult{}
	if err := utils.UnmarshalJSON(data, &openResponsesResult, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  CreateResponsesResponseTypeOpenResponsesResult,
			Value: &openResponsesResult,
		})
	}

	var eventStream *stream.EventStream[components.ResponsesStreamingResponse] = &stream.EventStream[components.ResponsesStreamingResponse]{}
	if err := utils.UnmarshalJSON(data, &eventStream, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  CreateResponsesResponseTypeEventStream,
			Value: eventStream,
		})
	}

	if len(candidates) == 0 {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "CreateResponsesResponse")
	}

	// Pick the best candidate using multi-stage filtering
	best := utils.PickBestUnionCandidate(candidates, data)
	if best == nil {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "CreateResponsesResponse")
	}

	// Set the union type and value based on the best candidate
	u.Type = best.Type.(CreateResponsesResponseType)
	switch best.Type {
	case CreateResponsesResponseTypeOpenResponsesResult:
		u.OpenResponsesResult = best.Value.(*components.OpenResponsesResult)
		return nil
	case CreateResponsesResponseTypeEventStream:
		u.EventStream = best.Value.(*stream.EventStream[components.ResponsesStreamingResponse])
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "CreateResponsesResponse")
}

func (u CreateResponsesResponse) MarshalJSON() ([]byte, error) {
	if u.OpenResponsesResult != nil {
		return utils.MarshalJSON(u.OpenResponsesResult, "", true)
	}

	if u.EventStream != nil {
		return utils.MarshalJSON(u.EventStream, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "CreateResponsesResponse")
}
