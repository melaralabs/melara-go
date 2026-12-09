package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type OutputWebSearchServerToolItemTypeURL string

const (
	OutputWebSearchServerToolItemTypeURLURL OutputWebSearchServerToolItemTypeURL = "url"
)

func (e OutputWebSearchServerToolItemTypeURL) ToPointer() *OutputWebSearchServerToolItemTypeURL {
	return &e
}
func (e *OutputWebSearchServerToolItemTypeURL) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "url":
		*e = OutputWebSearchServerToolItemTypeURL(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "OutputWebSearchServerToolItemTypeURL", v)
	}
}

type OutputWebSearchServerToolItemSource struct {
	Type OutputWebSearchServerToolItemTypeURL `json:"type"`
	URL  string                               `json:"url"`
}

func (o OutputWebSearchServerToolItemSource) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(o, "", false)
}

func (o *OutputWebSearchServerToolItemSource) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &o, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (o *OutputWebSearchServerToolItemSource) GetType() OutputWebSearchServerToolItemTypeURL {
	if o == nil {
		return OutputWebSearchServerToolItemTypeURL("")
	}
	return o.Type
}

func (o *OutputWebSearchServerToolItemSource) GetURL() string {
	if o == nil {
		return ""
	}
	return o.URL
}

type OutputWebSearchServerToolItemTypeSearch string

const (
	OutputWebSearchServerToolItemTypeSearchSearch OutputWebSearchServerToolItemTypeSearch = "search"
)

func (e OutputWebSearchServerToolItemTypeSearch) ToPointer() *OutputWebSearchServerToolItemTypeSearch {
	return &e
}
func (e *OutputWebSearchServerToolItemTypeSearch) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "search":
		*e = OutputWebSearchServerToolItemTypeSearch(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "OutputWebSearchServerToolItemTypeSearch", v)
	}
}

// OutputWebSearchServerToolItemAction - The search action performed, matching OpenAI web_search_call.action shape. Includes the query the model issued and optional source URLs returned by the search provider.
type OutputWebSearchServerToolItemAction struct {
	Query   string                                  `json:"query"`
	Sources []OutputWebSearchServerToolItemSource   `json:"sources,omitzero"`
	Type    OutputWebSearchServerToolItemTypeSearch `json:"type"`
}

func (o OutputWebSearchServerToolItemAction) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(o, "", false)
}

func (o *OutputWebSearchServerToolItemAction) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &o, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (o *OutputWebSearchServerToolItemAction) GetQuery() string {
	if o == nil {
		return ""
	}
	return o.Query
}

func (o *OutputWebSearchServerToolItemAction) GetSources() []OutputWebSearchServerToolItemSource {
	if o == nil {
		return nil
	}
	return o.Sources
}

func (o *OutputWebSearchServerToolItemAction) GetType() OutputWebSearchServerToolItemTypeSearch {
	if o == nil {
		return OutputWebSearchServerToolItemTypeSearch("")
	}
	return o.Type
}

type OutputWebSearchServerToolItemTypeMelaraWebSearch string

const (
	OutputWebSearchServerToolItemTypeMelaraWebSearchMelaraWebSearch OutputWebSearchServerToolItemTypeMelaraWebSearch = "melara:web_search"
)

func (e OutputWebSearchServerToolItemTypeMelaraWebSearch) ToPointer() *OutputWebSearchServerToolItemTypeMelaraWebSearch {
	return &e
}
func (e *OutputWebSearchServerToolItemTypeMelaraWebSearch) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "melara:web_search":
		*e = OutputWebSearchServerToolItemTypeMelaraWebSearch(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "OutputWebSearchServerToolItemTypeMelaraWebSearch", v)
	}
}

// OutputWebSearchServerToolItem - An melara:web_search server tool output item
type OutputWebSearchServerToolItem struct {
	// The search action performed, matching OpenAI web_search_call.action shape. Includes the query the model issued and optional source URLs returned by the search provider.
	Action *OutputWebSearchServerToolItemAction `json:"action,omitzero"`
	// The error message when the tool call failed before producing a result. Set together with `status: 'failed'`; absent on a successful call.
	Error  *string                                          `json:"error,omitzero"`
	ID     *string                                          `json:"id,omitzero"`
	Status FailableToolCallStatus                           `json:"status"`
	Type   OutputWebSearchServerToolItemTypeMelaraWebSearch `json:"type"`
}

func (o OutputWebSearchServerToolItem) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(o, "", false)
}

func (o *OutputWebSearchServerToolItem) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &o, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (o *OutputWebSearchServerToolItem) GetAction() *OutputWebSearchServerToolItemAction {
	if o == nil {
		return nil
	}
	return o.Action
}

func (o *OutputWebSearchServerToolItem) GetError() *string {
	if o == nil {
		return nil
	}
	return o.Error
}

func (o *OutputWebSearchServerToolItem) GetID() *string {
	if o == nil {
		return nil
	}
	return o.ID
}

func (o *OutputWebSearchServerToolItem) GetStatus() FailableToolCallStatus {
	if o == nil {
		return FailableToolCallStatus("")
	}
	return o.Status
}

func (o *OutputWebSearchServerToolItem) GetType() OutputWebSearchServerToolItemTypeMelaraWebSearch {
	if o == nil {
		return OutputWebSearchServerToolItemTypeMelaraWebSearch("")
	}
	return o.Type
}
