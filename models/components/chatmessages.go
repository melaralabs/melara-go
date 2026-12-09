package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type ChatMessagesType string

const (
	ChatMessagesTypeAssistant ChatMessagesType = "assistant"
	ChatMessagesTypeDeveloper ChatMessagesType = "developer"
	ChatMessagesTypeSystem    ChatMessagesType = "system"
	ChatMessagesTypeTool      ChatMessagesType = "tool"
	ChatMessagesTypeUser      ChatMessagesType = "user"
)

// ChatMessages - Chat completion message with role-based discrimination
type ChatMessages struct {
	ChatSystemMessage    *ChatSystemMessage    `queryParam:"inline" union:"member"`
	ChatUserMessage      *ChatUserMessage      `queryParam:"inline" union:"member"`
	ChatDeveloperMessage *ChatDeveloperMessage `queryParam:"inline" union:"member"`
	ChatAssistantMessage *ChatAssistantMessage `queryParam:"inline" union:"member"`
	ChatToolMessage      *ChatToolMessage      `queryParam:"inline" union:"member"`

	Type ChatMessagesType
}

func CreateChatMessagesAssistant(assistant ChatAssistantMessage) ChatMessages {
	typ := ChatMessagesTypeAssistant

	typStr := ChatAssistantMessageRole(typ)
	assistant.Role = typStr

	return ChatMessages{
		ChatAssistantMessage: &assistant,
		Type:                 typ,
	}
}

func CreateChatMessagesDeveloper(developer ChatDeveloperMessage) ChatMessages {
	typ := ChatMessagesTypeDeveloper

	typStr := ChatDeveloperMessageRole(typ)
	developer.Role = typStr

	return ChatMessages{
		ChatDeveloperMessage: &developer,
		Type:                 typ,
	}
}

func CreateChatMessagesSystem(system ChatSystemMessage) ChatMessages {
	typ := ChatMessagesTypeSystem

	typStr := ChatSystemMessageRole(typ)
	system.Role = typStr

	return ChatMessages{
		ChatSystemMessage: &system,
		Type:              typ,
	}
}

func CreateChatMessagesTool(tool ChatToolMessage) ChatMessages {
	typ := ChatMessagesTypeTool

	typStr := ChatToolMessageRole(typ)
	tool.Role = typStr

	return ChatMessages{
		ChatToolMessage: &tool,
		Type:            typ,
	}
}

func CreateChatMessagesUser(user ChatUserMessage) ChatMessages {
	typ := ChatMessagesTypeUser

	typStr := ChatUserMessageRole(typ)
	user.Role = typStr

	return ChatMessages{
		ChatUserMessage: &user,
		Type:            typ,
	}
}

func (u *ChatMessages) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = ChatMessages{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	type discriminator struct {
		Role string `json:"role"`
	}

	dis := new(discriminator)
	if err := json.Unmarshal(data, &dis); err != nil {
		return fmt.Errorf(locales.CouldNotUnmarshalDiscriminator, err)
	}

	switch dis.Role {
	case "assistant":
		chatAssistantMessage := new(ChatAssistantMessage)
		if err := utils.UnmarshalJSON(data, &chatAssistantMessage, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Role == assistant", "ChatAssistantMessage", "ChatMessages", err)
		}

		u.ChatAssistantMessage = chatAssistantMessage
		u.Type = ChatMessagesTypeAssistant
		return nil
	case "developer":
		chatDeveloperMessage := new(ChatDeveloperMessage)
		if err := utils.UnmarshalJSON(data, &chatDeveloperMessage, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Role == developer", "ChatDeveloperMessage", "ChatMessages", err)
		}

		u.ChatDeveloperMessage = chatDeveloperMessage
		u.Type = ChatMessagesTypeDeveloper
		return nil
	case "system":
		chatSystemMessage := new(ChatSystemMessage)
		if err := utils.UnmarshalJSON(data, &chatSystemMessage, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Role == system", "ChatSystemMessage", "ChatMessages", err)
		}

		u.ChatSystemMessage = chatSystemMessage
		u.Type = ChatMessagesTypeSystem
		return nil
	case "tool":
		chatToolMessage := new(ChatToolMessage)
		if err := utils.UnmarshalJSON(data, &chatToolMessage, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Role == tool", "ChatToolMessage", "ChatMessages", err)
		}

		u.ChatToolMessage = chatToolMessage
		u.Type = ChatMessagesTypeTool
		return nil
	case "user":
		chatUserMessage := new(ChatUserMessage)
		if err := utils.UnmarshalJSON(data, &chatUserMessage, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Role == user", "ChatUserMessage", "ChatMessages", err)
		}

		u.ChatUserMessage = chatUserMessage
		u.Type = ChatMessagesTypeUser
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatMessages")
}

func (u ChatMessages) MarshalJSON() ([]byte, error) {
	if u.ChatSystemMessage != nil {
		return utils.MarshalJSON(u.ChatSystemMessage, "", true)
	}

	if u.ChatUserMessage != nil {
		return utils.MarshalJSON(u.ChatUserMessage, "", true)
	}

	if u.ChatDeveloperMessage != nil {
		return utils.MarshalJSON(u.ChatDeveloperMessage, "", true)
	}

	if u.ChatAssistantMessage != nil {
		return utils.MarshalJSON(u.ChatAssistantMessage, "", true)
	}

	if u.ChatToolMessage != nil {
		return utils.MarshalJSON(u.ChatToolMessage, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "ChatMessages")
}
