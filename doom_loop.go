package melara

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/melaralabs/melara-go/internal/locales"
)

type DoomLoopDetector struct {
	threshold  int
	windowSize int

	mu     sync.Mutex
	window []string
}

func NewDoomLoopDetector(threshold, windowSize int) (*DoomLoopDetector, error) {
	if threshold < 2 || windowSize < threshold {
		return nil, fmt.Errorf(locales.InvalidValueFor, "doom_loop", threshold)
	}
	return &DoomLoopDetector{
		threshold:  threshold,
		windowSize: windowSize,
	}, nil
}

func (d *DoomLoopDetector) Record(toolName string, rawArgs json.RawMessage, errText string) bool {
	if d == nil {
		return false
	}
	canonical := string(rawArgs)
	var decoded any
	if len(rawArgs) > 0 && json.Unmarshal(rawArgs, &decoded) == nil {
		if norm, err := json.Marshal(decoded); err == nil {
			canonical = string(norm)
		}
	}
	errFlag := 0
	if errText != "" {
		errFlag = 1
	}
	raw := []byte(fmt.Sprintf("%s|%d|%s", toolName, errFlag, canonical))
	sum := sha256.Sum256(raw)
	fp := hex.EncodeToString(sum[:])

	d.mu.Lock()
	defer d.mu.Unlock()
	d.window = append(d.window, fp)
	if len(d.window) > d.windowSize {
		d.window = d.window[len(d.window)-d.windowSize:]
	}
	count := 0
	for _, item := range d.window {
		if item == fp {
			count++
		}
	}
	return count >= d.threshold
}

func (d *DoomLoopDetector) Reset() {
	if d == nil {
		return
	}
	d.mu.Lock()
	d.window = nil
	d.mu.Unlock()
}
