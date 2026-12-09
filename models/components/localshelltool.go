package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type LocalShellToolType string

const (
	LocalShellToolTypeLocalShell LocalShellToolType = "local_shell"
)

func (e LocalShellToolType) ToPointer() *LocalShellToolType {
	return &e
}
func (e *LocalShellToolType) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "local_shell":
		*e = LocalShellToolType(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "LocalShellToolType", v)
	}
}

type LocalShellTool struct {
	Type LocalShellToolType `json:"type"`
}

func (l LocalShellTool) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(l, "", false)
}

func (l *LocalShellTool) UnmarshalJSON(data []byte) error {
	return utils.UnmarshalJSON(data, &l, "", false, nil)
}

func (l *LocalShellTool) GetType() LocalShellToolType {
	if l == nil {
		return LocalShellToolType("")
	}
	return l.Type
}
