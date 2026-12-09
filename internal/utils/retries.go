package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/retry"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Deprecated: Use retry.BackoffStrategy instead.
type BackoffStrategy = retry.BackoffStrategy

// Deprecated: Use retry.Config instead.
type RetryConfig = retry.Config

type Retries struct {
	Config      *retry.Config
	StatusCodes []string
}

func Retry(ctx context.Context, r Retries, operation func() (*http.Response, error)) (*http.Response, error) {
	switch r.Config.Strategy {
	case "backoff":
		if r.Config.Backoff == nil {
			return operation()
		}

		var resp *http.Response

		err := retryWithBackoff(ctx, r.Config.Backoff, func() error {
			if resp != nil {
				resp.Body.Close()
				resp = nil
			}

			select {
			case <-ctx.Done():
				return retry.Permanent(ctx.Err())
			default:
			}

			res, err := operation()
			if err != nil {
				if r.Config.RetryConnectionErrors && neverSent(err) {
					return err
				}
				return retry.Permanent(err)
			}

			resp = res
			if res == nil {
				return fmt.Errorf(locales.NoResponse)
			}

			if matchesStatus(res.StatusCode, r.StatusCodes) && !isFinal(res) {
				bufferResponseBody(ctx, res)
				return retry.TemporaryFromResponse("request failed", res)
			}

			resp = res

			return nil
		})

		return retryResult(resp, err)
	default:
		return operation()
	}
}

func retryResult(resp *http.Response, err error) (*http.Response, error) {
	var tempErr *retry.TemporaryError
	if err != nil && !errors.As(err, &tempErr) {
		if resp != nil {
			resp.Body.Close()
		}
		return nil, err
	}

	if resp == nil {
		return nil, err
	}

	return resp, nil
}

func retryWithBackoff(ctx context.Context, s *retry.BackoffStrategy, operation func() error) error {
	var (
		err            error
		attempt        int
		start          = time.Now()
		maxElapsedTime = time.Duration(s.MaxElapsedTime) * time.Millisecond
	)

	timer := newTimer()
	defer func() {
		timer.Stop()
	}()

	for {
		var next time.Duration
		err = operation()
		if err == nil {
			return nil
		}

		var permanent *retry.PermanentError
		if errors.As(err, &permanent) {
			return permanent.Unwrap()
		}

		if ctxErr := ctx.Err(); ctxErr != nil {
			return lastResponseOnDeadline(ctxErr, err)
		}

		if time.Since(start) >= maxElapsedTime {
			return err
		}

		var temporary *retry.TemporaryError
		hasRetryAfter := false
		if errors.As(err, &temporary) {
			next = temporary.RetryAfter()
			hasRetryAfter = next > 0
		}

		if !hasRetryAfter {
			next = nextInterval(s, attempt)
		}
		if next > maxElapsedTime-time.Since(start) {
			return err
		}

		timer.Start(next)

		select {
		case <-ctx.Done():
			return lastResponseOnDeadline(ctx.Err(), err)
		case <-timer.C():
		}
		// A wait that ends late must not be followed by another send.
		if time.Since(start) > maxElapsedTime {
			return err
		}

		attempt += 1
	}
}

func lastResponseOnDeadline(ctxErr error, err error) error {
	var temporary *retry.TemporaryError
	if errors.Is(ctxErr, context.DeadlineExceeded) && errors.As(err, &temporary) {
		return err
	}
	return ctxErr
}

func bufferResponseBody(ctx context.Context, res *http.Response) {
	if _, ok := ctx.Deadline(); !ok {
		return
	}

	buffered := &bufferedBody{body: res.Body, done: make(chan struct{})}
	go func() {
		buffered.data, buffered.err = io.ReadAll(io.LimitReader(buffered.body, maxBufferedResponseBody+1))
		if buffered.err == nil && len(buffered.data) > maxBufferedResponseBody {
			buffered.data = buffered.data[:maxBufferedResponseBody]
			buffered.err = fmt.Errorf(locales.RetryableResponseBodyExceededBytesAndWasNotRetained, maxBufferedResponseBody)
		}
		buffered.closeBody()
		close(buffered.done)
	}()
	res.Body = buffered
}

const maxBufferedResponseBody = 1 << 20

type bufferedBody struct {
	body      io.ReadCloser
	done      chan struct{}
	data      []byte
	err       error
	reader    io.Reader
	closeOnce sync.Once
	closeErr  error
}

func (b *bufferedBody) closeBody() error {
	b.closeOnce.Do(func() {
		b.closeErr = b.body.Close()
	})
	return b.closeErr
}

func (b *bufferedBody) Read(p []byte) (int, error) {
	<-b.done
	if b.reader == nil {
		b.reader = bytes.NewReader(b.data)
		if b.err != nil {
			b.reader = io.MultiReader(b.reader, failedBodyReader{err: b.err})
		}
	}
	return b.reader.Read(p)
}

func (b *bufferedBody) Close() error {
	return b.closeBody()
}

type failedBodyReader struct {
	err error
}

func (r failedBodyReader) Read([]byte) (int, error) {
	return 0, r.err
}

type Timer interface {
	Start(duration time.Duration)
	Stop()
	C() <-chan time.Time
}

var newTimer = func() Timer { return &defaultTimer{} }

// defaultTimer implements Timer interface using time.Timer
type defaultTimer struct {
	timer *time.Timer
}

// C returns the timers channel which receives the current time when the timer fires.
func (t *defaultTimer) C() <-chan time.Time {
	return t.timer.C
}

// Start starts the timer to fire after the given duration
func (t *defaultTimer) Start(duration time.Duration) {
	if t.timer == nil {
		t.timer = time.NewTimer(duration)
		return
	}

	if !t.timer.Stop() {
		select {
		case <-t.timer.C:
		default:
		}
	}

	t.timer.Reset(duration)
}

// Stop is called when the timer is not used anymore and resources may be freed.
func (t *defaultTimer) Stop() {
	if t.timer != nil {
		t.timer.Stop()
	}
}

func nextInterval(s *retry.BackoffStrategy, attempt int) time.Duration {
	initial := float64(time.Duration(s.InitialInterval) * time.Millisecond)
	interval := initial*math.Pow(s.Exponent, float64(attempt)) + rand.Float64()*float64(time.Second)
	return min(time.Duration(interval), time.Duration(s.MaxInterval)*time.Millisecond)
}

func matchesStatus(status int, codes []string) bool {
	for _, code := range codes {
		if len(code) == 3 && strings.EqualFold(code[1:], "XX") {
			if strconv.Itoa(status/100) == code[:1] {
				return true
			}
		} else if strconv.Itoa(status) == code {
			return true
		}
	}
	return false
}

// A request that never reached the server cannot have been billed, so only that is sent again.
func neverSent(err error) bool {
	var operation *net.OpError
	if errors.As(err, &operation) && (operation.Op == "dial" || operation.Op == "proxyconnect") {
		return true
	}
	return strings.Contains(err.Error(), "TLS handshake timeout")
}

const finalErrorCode = "invalid_response"

// An answer naming this code was already billed; the image route names it only inside its message.
func isFinal(res *http.Response) bool {
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBufferedResponseBody))
	res.Body = &replayedBody{Reader: io.MultiReader(bytes.NewReader(body), res.Body), Closer: res.Body}
	if err != nil {
		return false
	}
	type failure struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
	}
	var answer struct {
		Error  failure `json:"error"`
		Detail any     `json:"detail"`
	}
	_ = json.Unmarshal(body, &answer)
	failures := []failure{answer.Error}
	if detail, ok := answer.Detail.(map[string]any); ok {
		if nested, ok := detail["error"].(map[string]any); ok {
			message, _ := nested["message"].(string)
			failures = append(failures, failure{Code: nested["code"], Message: message})
		}
	}
	for _, found := range failures {
		if found.Code == finalErrorCode || strings.Contains(found.Message, "'"+finalErrorCode+"'") {
			return true
		}
	}
	return false
}

type replayedBody struct {
	io.Reader
	io.Closer
}
