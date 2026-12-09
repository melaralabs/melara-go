package components

type ChatStreamingResponse struct {
	// Streaming chat completion chunk
	Data ChatStreamChunk `json:"data"`
}

func (c *ChatStreamingResponse) GetData() ChatStreamChunk {
	if c == nil {
		return ChatStreamChunk{}
	}
	return c.Data
}

func (c ChatStreamingResponse) GetEventEncoding(event string) (string, error) {
	return "application/json", nil
}
