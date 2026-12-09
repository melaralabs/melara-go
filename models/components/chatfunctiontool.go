package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
	"github.com/melaralabs/melara-go/optionalnullable"
)

// ChatFunctionToolFunctionFunction - Function definition for tool calling
type ChatFunctionToolFunctionFunction struct {
	DeferLoading *bool `json:"defer_loading,omitzero"`
	// Function description for the model
	Description *string `json:"description,omitzero"`
	// Function name (a-z, A-Z, 0-9, underscores, dashes, max 64 chars)
	Name string `json:"name"`
	// Function parameters as JSON Schema object
	Parameters map[string]any `json:"parameters,omitzero"`
	// Enable strict schema adherence
	Strict optionalnullable.OptionalNullable[bool] `json:"strict,omitzero"`
}

func (c ChatFunctionToolFunctionFunction) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(c, "", false)
}

func (c *ChatFunctionToolFunctionFunction) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &c, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (c *ChatFunctionToolFunctionFunction) GetDeferLoading() *bool {
	if c == nil {
		return nil
	}
	return c.DeferLoading
}

func (c *ChatFunctionToolFunctionFunction) GetDescription() *string {
	if c == nil {
		return nil
	}
	return c.Description
}

func (c *ChatFunctionToolFunctionFunction) GetName() string {
	if c == nil {
		return ""
	}
	return c.Name
}

func (c *ChatFunctionToolFunctionFunction) GetParameters() map[string]any {
	if c == nil {
		return nil
	}
	return c.Parameters
}

func (c *ChatFunctionToolFunctionFunction) GetStrict() optionalnullable.OptionalNullable[bool] {
	if c == nil {
		return nil
	}
	return c.Strict
}

type ChatFunctionToolType string

const (
	ChatFunctionToolTypeFunction ChatFunctionToolType = "function"
)

func (e ChatFunctionToolType) ToPointer() *ChatFunctionToolType {
	return &e
}
func (e *ChatFunctionToolType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "function":
		*e = ChatFunctionToolType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "ChatFunctionToolType", v)
	}
}

type ChatFunctionToolFunction struct {
	// Anthropic-style cache breakpoint for the content part. Interchangeable with the OpenAI-style `prompt_cache_breakpoint` marker: Melara converts between the two based on the provider serving the request.
	CacheControl *ChatContentCacheControl `json:"cache_control,omitzero"`
	DeferLoading *bool                    `json:"defer_loading,omitzero"`
	// Function definition for tool calling
	Function ChatFunctionToolFunctionFunction `json:"function"`
	Type     ChatFunctionToolType             `json:"type"`
}

func (c ChatFunctionToolFunction) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(c, "", false)
}

func (c *ChatFunctionToolFunction) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &c, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (c *ChatFunctionToolFunction) GetCacheControl() *ChatContentCacheControl {
	if c == nil {
		return nil
	}
	return c.CacheControl
}

func (c *ChatFunctionToolFunction) GetDeferLoading() *bool {
	if c == nil {
		return nil
	}
	return c.DeferLoading
}

func (c *ChatFunctionToolFunction) GetFunction() ChatFunctionToolFunctionFunction {
	if c == nil {
		return ChatFunctionToolFunctionFunction{}
	}
	return c.Function
}

func (c *ChatFunctionToolFunction) GetType() ChatFunctionToolType {
	if c == nil {
		return ChatFunctionToolType("")
	}
	return c.Type
}

type ChatFunctionToolUnionType string

const (
	ChatFunctionToolUnionTypeChatFunctionToolFunction ChatFunctionToolUnionType = "ChatFunctionTool_Function"
	ChatFunctionToolUnionTypeChatWebSearchShorthand   ChatFunctionToolUnionType = "ChatWebSearchShorthand"
	ChatFunctionToolUnionTypeChatDynamicServerTool    ChatFunctionToolUnionType = "ChatDynamicServerTool"
)

// ChatFunctionTool - Tool definition for function calling (regular function or Melara built-in server tool)
type ChatFunctionTool struct {
	ChatFunctionToolFunction *ChatFunctionToolFunction `queryParam:"inline" union:"member"`
	ChatWebSearchShorthand   *ChatWebSearchShorthand   `queryParam:"inline" union:"member"`
	ChatDynamicServerTool    *ChatDynamicServerTool    `queryParam:"inline" union:"member"`

	Type ChatFunctionToolUnionType
}

func CreateChatFunctionToolChatFunctionToolFunction(chatFunctionToolFunction ChatFunctionToolFunction) ChatFunctionTool {
	typ := ChatFunctionToolUnionTypeChatFunctionToolFunction

	return ChatFunctionTool{
		ChatFunctionToolFunction: &chatFunctionToolFunction,
		Type:                     typ,
	}
}

func CreateChatFunctionToolChatWebSearchShorthand(chatWebSearchShorthand ChatWebSearchShorthand) ChatFunctionTool {
	typ := ChatFunctionToolUnionTypeChatWebSearchShorthand

	return ChatFunctionTool{
		ChatWebSearchShorthand: &chatWebSearchShorthand,
		Type:                   typ,
	}
}

func CreateChatFunctionToolChatDynamicServerTool(chatDynamicServerTool ChatDynamicServerTool) ChatFunctionTool {
	typ := ChatFunctionToolUnionTypeChatDynamicServerTool

	return ChatFunctionTool{
		ChatDynamicServerTool: &chatDynamicServerTool,
		Type:                  typ,
	}
}

func (u *ChatFunctionTool) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = ChatFunctionTool{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	var candidates []utils.UnionCandidate

	// Collect all valid candidates
	var chatFunctionToolFunction ChatFunctionToolFunction = ChatFunctionToolFunction{}
	if err := utils.UnmarshalJSON(data, &chatFunctionToolFunction, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ChatFunctionToolUnionTypeChatFunctionToolFunction,
			Value: &chatFunctionToolFunction,
		})
	}

	var chatWebSearchShorthand ChatWebSearchShorthand = ChatWebSearchShorthand{}
	if err := utils.UnmarshalJSON(data, &chatWebSearchShorthand, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ChatFunctionToolUnionTypeChatWebSearchShorthand,
			Value: &chatWebSearchShorthand,
		})
	}

	var chatDynamicServerTool ChatDynamicServerTool = ChatDynamicServerTool{}
	if err := utils.UnmarshalJSON(data, &chatDynamicServerTool, "", true, nil); err == nil {
		candidates = append(candidates, utils.UnionCandidate{
			Type:  ChatFunctionToolUnionTypeChatDynamicServerTool,
			Value: &chatDynamicServerTool,
		})
	}

	if len(candidates) == 0 {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatFunctionTool")
	}

	// Pick the best candidate using multi-stage filtering
	best := utils.PickBestUnionCandidate(candidates, data)
	if best == nil {
		return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatFunctionTool")
	}

	// Set the union type and value based on the best candidate
	u.Type = best.Type.(ChatFunctionToolUnionType)
	switch best.Type {
	case ChatFunctionToolUnionTypeChatFunctionToolFunction:
		u.ChatFunctionToolFunction = best.Value.(*ChatFunctionToolFunction)
		return nil
	case ChatFunctionToolUnionTypeChatWebSearchShorthand:
		u.ChatWebSearchShorthand = best.Value.(*ChatWebSearchShorthand)
		return nil
	case ChatFunctionToolUnionTypeChatDynamicServerTool:
		u.ChatDynamicServerTool = best.Value.(*ChatDynamicServerTool)
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "ChatFunctionTool")
}

func (u ChatFunctionTool) MarshalJSON() ([]byte, error) {
	if u.ChatFunctionToolFunction != nil {
		return utils.MarshalJSON(u.ChatFunctionToolFunction, "", true)
	}

	if u.ChatWebSearchShorthand != nil {
		return utils.MarshalJSON(u.ChatWebSearchShorthand, "", true)
	}

	if u.ChatDynamicServerTool != nil {
		return utils.MarshalJSON(u.ChatDynamicServerTool, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "ChatFunctionTool")
}
