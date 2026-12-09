package components

// ChatStreamOptions - Streaming configuration options
type ChatStreamOptions struct {
	// Deprecated: This field has no effect; full usage details are always included.
	// It will be removed in a future release.
	IncludeUsage *bool `json:"include_usage,omitzero"`
}

func (c *ChatStreamOptions) GetIncludeUsage() *bool {
	if c == nil {
		return nil
	}
	return c.IncludeUsage
}
