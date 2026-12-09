package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type ChatUserMessageContentType string

const (
	ChatUserMessageContentTypeStr                     ChatUserMessageContentType = "str"
	ChatUserMessageContentTypeArrayOfChatContentItems ChatUserMessageContentType = "arrayOfChatContentItems"
)

// ChatUserMessageContent - User message content
type ChatUserMessageContent struct {
	Str                     *string            `queryParam:"inline" union:"member"`
	ArrayOfChatContentItems []ChatContentItems `queryParam:"inline" union:"member"`

	Type ChatUserMessageContentType
}

func CreateChatUserMessageContentStr(str string) ChatUserMessageContent {
	typ := ChatUserMessageContentTypeStr

	return ChatUserMessageContent{
		Str:  &str,
		Type: typ,
	}
}

func CreateChatUserMessageContentArrayOfChatContentItems(arrayOfChatContentItems []ChatContentItems) ChatUserMessageContent {
	typ := ChatUserMessageContentTypeArrayOfChatContentItems

	return ChatUserMessageContent{
		ArrayOfChatContentItems: arrayOfChatContentItems,
		Type:                    typ,
	}
}

func (u *ChatUserMessageContent) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = ChatUserMessageContent{}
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
			Type:  ChatUserMessageContentTypeStr,
			Value: &str,
		})
	}

	var arrayOfChatContentItems []ChatContentItems = []ChatContentItems{}
	if err := utils.UnmarshalJSON(data, &arrayOfChatContentItems, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ChatUserMessageContentTypeArrayOfChatContentItems,
			Value: arrayOfChatContentItems,
		})
	}

	if len(candidates) == 0 {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatUserMessageContent")
	}

	// Pick the best candidate using multi-stage filtering
	best := utils.PickBestUnionCandidate(candidates, data)
	if best == nil {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatUserMessageContent")
	}

	// Set the union type and value based on the best candidate
	u.Type = best.Type.(ChatUserMessageContentType)
	switch best.Type {
	case ChatUserMessageContentTypeStr:
		u.Str = best.Value.(*string)
		return nil
	case ChatUserMessageContentTypeArrayOfChatContentItems:
		u.ArrayOfChatContentItems = best.Value.([]ChatContentItems)
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatUserMessageContent")
}

func (u ChatUserMessageContent) MarshalJSON() ([]byte, error) {
	if u.Str != nil {
		return utils.MarshalJSON(u.Str, "", true)
	}

	if u.ArrayOfChatContentItems != nil {
		return utils.MarshalJSON(u.ArrayOfChatContentItems, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "ChatUserMessageContent")
}

type ChatUserMessageRole string

const (
	ChatUserMessageRoleUser ChatUserMessageRole = "user"
)

func (e ChatUserMessageRole) ToPointer() *ChatUserMessageRole {
	return &e
}
func (e *ChatUserMessageRole) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "user":
		*e = ChatUserMessageRole(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "ChatUserMessageRole", v)
	}
}

// ChatUserMessage - User message
type ChatUserMessage struct {
	// User message content
	Content ChatUserMessageContent `json:"content"`
	// Optional name for the user
	Name *string             `json:"name,omitzero"`
	Role ChatUserMessageRole `json:"role"`
}

func (c ChatUserMessage) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(c, "", false)
}

func (c *ChatUserMessage) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &c, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (c *ChatUserMessage) GetContent() ChatUserMessageContent {
	if c == nil {
		return ChatUserMessageContent{}
	}
	return c.Content
}

func (c *ChatUserMessage) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *ChatUserMessage) GetRole() ChatUserMessageRole {
	if c == nil {
		return ChatUserMessageRole("")
	}
	return c.Role
}
