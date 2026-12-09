package stream

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

type ServerEvent struct {
	ID    *string         `json:"id,omitempty"`
	Event *string         `json:"event,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
	Retry *int64          `json:"retry,omitempty"`
}

var (
	boundary   = regexp.MustCompile(`\r\n\r\n|\r\n\r|\r\n\n|\r\r\n|\n\r\n|\r\r|\n\r|\n\n`)
	lineEnding = regexp.MustCompile(`\r\n|\r|\n`)
	bom        = "\uFEFF"
)

// maxBoundaryLen is the length of the longest message boundary (\r\n\r\n).
const maxBoundaryLen = 4

// maxEventSize bounds a single server-sent event. The scanner buffer grows on
// demand, so this caps pathological streams without reserving memory up front.
const maxEventSize = 1 << 30

// serverEventSplitter re-scans only the last maxBoundaryLen-1 bytes across reads, so large
// events stay linear to parse and a boundary split across chunks is still found.
type serverEventSplitter struct {
	scanned      int
	unterminated bool
}

func (s *serverEventSplitter) split(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}

	start := s.scanned - (maxBoundaryLen - 1)
	if start < 0 {
		start = 0
	}

	if result := boundary.FindIndex(data[start:]); result != nil {
		end := start + result[1]
		if !atEOF && end == len(data) && data[end-1] == '\r' {
			s.scanned = start + result[0]
			return 0, nil, nil
		}
		s.scanned = 0
		return end, data[:start+result[0]], nil
	}

	if atEOF {
		s.scanned = 0
		s.unterminated = true
		return len(data), bytes.TrimRight(data, "\r\n"), nil
	}

	s.scanned = len(data)
	return 0, nil, nil
}

type EventType interface {
	GetEventEncoding(event string) (string, error)
}

type EventStream[T any] struct {
	r            io.ReadCloser
	scanner      *bufio.Scanner
	splitter     serverEventSplitter
	unmarshaller func(se []byte) (T, error)
	sentinel     string
	ctx          context.Context
	cancel       context.CancelFunc
	releaseOnce  sync.Once
	dataRequired bool

	finished         atomic.Bool
	sentinelReceived bool
	first            bool
	err              error
	val              *T
	raw              json.RawMessage
	eventID          *string
}

func NewEventStream[T any](
	ctx context.Context,
	source io.Reader,
	unmarshaller func(se []byte) (T, error),
	sentinel string,
	opts ...func(*EventStream[T]),
) *EventStream[T] {
	var src io.ReadCloser
	if s, ok := source.(io.ReadCloser); ok {
		src = s
	} else {
		src = io.NopCloser(source)
	}

	if ctx == nil {
		ctx = context.Background()
	}

	es := &EventStream[T]{
		r:            src,
		scanner:      bufio.NewScanner(source),
		unmarshaller: unmarshaller,
		sentinel:     sentinel,
		ctx:          ctx,
		first:        true,
		dataRequired: true,
	}
	es.scanner.Buffer(nil, maxEventSize)
	es.scanner.Split(es.splitter.split)
	for _, opt := range opts {
		opt(es)
	}
	return es
}

func WithDataRequired[T any](dataRequired bool) func(*EventStream[T]) {
	return func(es *EventStream[T]) {
		es.dataRequired = dataRequired
	}
}

// WithCancel gives the stream its deadline's cancel function, released when the stream
// ends or closes. The deadline bounds the whole stream; a nil cancel is ignored.
func WithCancel[T any](cancel context.CancelFunc) func(*EventStream[T]) {
	return func(es *EventStream[T]) {
		if cancel != nil {
			es.cancel = cancel
		}
	}
}

// release cancels the owned context, once.
func (es *EventStream[T]) release() {
	es.releaseOnce.Do(func() {
		if es.cancel != nil {
			es.cancel()
		}
	})
}

// Next waits for the next event, read with Value. It returns false when the stream
// ends or fails; Err then reports any error.
func (es *EventStream[T]) Next() bool {
	if es.err != nil || es.finished.Load() {
		return false
	}

	for {
		// Checked every pass: keepalive frames loop here without publishing,
		// and the operation timeout must still stop the stream.
		select {
		case <-es.ctx.Done():
			es.err = es.ctx.Err()
			es.release()
			return false
		default:
		}

		if !es.scanner.Scan() {
			es.err = es.scanner.Err()
			if es.sentinel != "" {
				es.err = es.endedBeforeSentinel()
			}
			es.finished.Store(true)
			es.release()
			return false
		}

		b := es.scanner.Bytes()
		content := string(b)
		if es.first {
			es.first = false
			content = strings.TrimPrefix(content, bom)
		}

		var event ServerEvent
		lines := lineEnding.Split(content, -1)
		publish := false
		data := ""
		for _, line := range lines {
			if line == "" {
				continue
			}

			delim := strings.Index(line, ":")
			if delim == 0 {
				continue
			}

			var field, value string
			if delim > 0 {
				field = line[:delim]
				value = line[delim+1:]
				value = strings.TrimPrefix(value, " ")
			} else {
				field = line
				value = ""
			}

			switch field {
			case "id":
				publish = true
				if !strings.Contains(value, "\x00") {
					es.eventID = &value
				}
			case "event":
				publish = true
				event.Event = &value
			case "retry":
				retry, err := strconv.ParseInt(value, 10, 64)
				if err == nil {
					publish = true
					event.Retry = &retry
				}
			case "data":
				publish = true
				data += value + "\n"
			}
		}

		// Skip comment-only or empty blocks (e.g. SSE keepalive heartbeats)
		if !publish {
			continue
		}

		// Skip events with no data lines when data is required
		if data == "" && es.dataRequired {
			continue
		}

		event.ID = es.eventID

		if es.sentinel != "" && data == es.sentinel+"\n" {
			es.sentinelReceived = true
			es.finished.Store(true)
			es.release()
			return false
		}

		if es.sentinel != "" && es.splitter.unterminated {
			es.err = es.endedBeforeSentinel()
			es.finished.Store(true)
			es.release()
			return false
		}

		if len(data) > 0 {
			data = data[:len(data)-1]
		}

		encoding := "application/json"

		var t T
		if et, ok := any(t).(EventType); ok {
			ev := ""
			if event.Event != nil {
				ev = *event.Event
			}
			encoding, _ = et.GetEventEncoding(ev)
		} else {
			var a interface{}
			if err := json.Unmarshal([]byte(data), &a); err != nil {
				encoding = "string"
			}
		}

		// "auto" means the data field is a mixed union (JSON + plain-text variants).
		// Probe the actual data to decide.
		if encoding == "auto" {
			var a interface{}
			if err := json.Unmarshal([]byte(data), &a); err != nil {
				encoding = "string"
			} else {
				encoding = "application/json"
			}
		}

		if encoding == "string" {
			jsonData, err := json.Marshal(data)
			if err != nil {
				es.err = err
				es.release()
				return false
			}
			event.Data = jsonData
		} else {
			event.Data = []byte(data)
		}

		e, err := json.Marshal(event)
		if err != nil {
			es.err = err
			es.release()
			return false
		}

		parsedEvent, err := es.unmarshaller(e)
		if err != nil {
			es.err = err
			es.release()
			return false
		}

		es.val = &parsedEvent
		es.raw = e

		return true
	}
}

func (es *EventStream[T]) endedBeforeSentinel() error {
	if err := es.scanner.Err(); err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	if err := es.ctx.Err(); err != nil {
		return err
	}
	return fmt.Errorf(locales.StreamEndedBeforeTheSentinel, es.sentinel, io.ErrUnexpectedEOF)
}

// Value returns the most recent event that was generated from a call to Next
func (es *EventStream[T]) Value() *T {
	return es.val
}

// RawValue returns the JSON that Value was decoded from: the frame's event,
// data and retry, plus the last event id seen.
func (es *EventStream[T]) RawValue() json.RawMessage {
	return es.raw
}

// Err returns the first non-EOF error that was encountered
func (es *EventStream[T]) Err() error {
	return es.err
}

func (es *EventStream[T]) SentinelReceived() bool {
	return es.sentinelReceived
}

// Close will release underlying resources held by an event stream. It must
// always be called.
func (es *EventStream[T]) Close() error {
	es.finished.Store(true)
	err := es.r.Close()
	es.release()
	return err
}
