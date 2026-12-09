package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

type ChatSystemMessageContentType string

const (
	ChatSystemMessageContentTypeStr                    ChatSystemMessageContentType = "str"
	ChatSystemMessageContentTypeArrayOfChatContentText ChatSystemMessageContentType = "arrayOfChatContentText"
)

// ChatSystemMessageContent - System message content
type ChatSystemMessageContent struct {
	Str                    *string           `queryParam:"inline" union:"member"`
	ArrayOfChatContentText []ChatContentText `queryParam:"inline" union:"member"`

	Type ChatSystemMessageContentType
}

func CreateChatSystemMessageContentStr(str string) ChatSystemMessageContent {
	typ := ChatSystemMessageContentTypeStr

	return ChatSystemMessageContent{
		Str:  &str,
		Type: typ,
	}
}

func CreateChatSystemMessageContentArrayOfChatContentText(arrayOfChatContentText []ChatContentText) ChatSystemMessageContent {
	typ := ChatSystemMessageContentTypeArrayOfChatContentText

	return ChatSystemMessageContent{
		ArrayOfChatContentText: arrayOfChatContentText,
		Type:                   typ,
	}
}

func (u *ChatSystemMessageContent) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = ChatSystemMessageContent{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	var candidates []utils.UnionCandidate

	// Collect all valid candidates
	var str string = ""
	if err := utils.UnmarshalJSON(data, &str, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ChatSystemMessageContentTypeStr,
			Value: &str,
		})
	}

	var arrayOfChatContentText []ChatContentText = []ChatContentText{}
	if err := utils.UnmarshalJSON(data, &arrayOfChatContentText, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ChatSystemMessageContentTypeArrayOfChatContentText,
			Value: arrayOfChatContentText,
		})
	}

	if len(candidates) == 0 {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatSystemMessageContent")
	}

	// Pick the best candidate using multi-stage filtering
	best := utils.PickBestUnionCandidate(candidates, data)
	if best == nil {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatSystemMessageContent")
	}

	// Set the union type and value based on the best candidate
	u.Type = best.Type.(ChatSystemMessageContentType)
	switch best.Type {
	case ChatSystemMessageContentTypeStr:
		u.Str = best.Value.(*string)
		return nil
	case ChatSystemMessageContentTypeArrayOfChatContentText:
		u.ArrayOfChatContentText = best.Value.([]ChatContentText)
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatSystemMessageContent")
}

func (u ChatSystemMessageContent) MarshalJSON() ([]byte, error) {
	if u.Str != nil {
		return utils.MarshalJSON(u.Str, "", true)
	}

	if u.ArrayOfChatContentText != nil {
		return utils.MarshalJSON(u.ArrayOfChatContentText, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "ChatSystemMessageContent")
}

type ChatSystemMessageRole string

const (
	ChatSystemMessageRoleSystem ChatSystemMessageRole = "system"
)

func (e ChatSystemMessageRole) ToPointer() *ChatSystemMessageRole {
	return &e
}
func (e *ChatSystemMessageRole) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "system":
		*e = ChatSystemMessageRole(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "ChatSystemMessageRole", v)
	}
}

// ChatSystemMessage - System message for setting behavior
type ChatSystemMessage struct {
	// Melara extension. Changes reasoning effort from this point in the conversation onward without invalidating the prompt cache for the preceding turns. Place it on a content-less system message (`content: ""`) directly before the user message it should apply to, and keep it at that position in later requests. Equivalent to the OpenAI Responses `configuration_update` input item and the Anthropic Messages per-message `output_config.effort`.
	ConfigurationUpdate optionalnullable.OptionalNullable[ConfigurationUpdate] `json:"configuration_update,omitzero"`
	// System message content
	Content ChatSystemMessageContent `json:"content"`
	// Optional name for the system message
	Name *string               `json:"name,omitzero"`
	Role ChatSystemMessageRole `json:"role"`
}

func (c ChatSystemMessage) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(c, "", false)
}

func (c *ChatSystemMessage) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &c, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (c *ChatSystemMessage) GetConfigurationUpdate() optionalnullable.OptionalNullable[ConfigurationUpdate] {
	if c == nil {
		return nil
	}
	return c.ConfigurationUpdate
}

func (c *ChatSystemMessage) GetContent() ChatSystemMessageContent {
	if c == nil {
		return ChatSystemMessageContent{}
	}
	return c.Content
}

func (c *ChatSystemMessage) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *ChatSystemMessage) GetRole() ChatSystemMessageRole {
	if c == nil {
		return ChatSystemMessageRole("")
	}
	return c.Role
}
