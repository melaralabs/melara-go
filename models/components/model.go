package components

type Model struct {
	ID              string              `json:"id"`
	Object          string              `json:"object"`
	Created         int64               `json:"created"`
	OwnedBy         string              `json:"owned_by"`
	Mode            *string             `json:"mode,omitzero"`
	MaxInputTokens  *int64              `json:"max_input_tokens,omitzero"`
	MaxOutputTokens *int64              `json:"max_output_tokens,omitzero"`
	Metadata        map[string][]string `json:"metadata,omitzero"`
}
