package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
)

// ContextCompressionEngine - The compression engine to use. Defaults to "middle-out".
type ContextCompressionEngine string

const (
	ContextCompressionEngineMiddleOut ContextCompressionEngine = "middle-out"
)

func (e ContextCompressionEngine) ToPointer() *ContextCompressionEngine {
	return &e
}
func (e *ContextCompressionEngine) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "middle-out":
		*e = ContextCompressionEngine(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "ContextCompressionEngine", v)
	}
}
