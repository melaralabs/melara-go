package retry

import (
	"errors"
	"net/http"
	"strconv"
	"time"
)

// BackoffStrategy defines the parameters for exponential backoff. This can be
// used to drive a retry loop for example.
type BackoffStrategy struct {
	InitialInterval int
	MaxInterval     int
	Exponent        float64
	MaxElapsedTime  int
}

// Config configures a retry policy.
type Config struct {
	// Strategy is "backoff" (exponential, with random jitter),
	// or "none" or "" to disable retries.
	Strategy              string
	Backoff               *BackoffStrategy
	RetryConnectionErrors bool
}

// PermanentError is an error that signals that some operation has terminally
// failed and should not be retried.
type PermanentError struct {
	cause error
}

// Permanent creates a PermanentError that signals to a retry loop that it
// should stop retrying an operation and return the underlying error.
func Permanent(cause error) error {
	if IsPermanentError(cause) {
		return cause
	}

	return &PermanentError{
		cause: cause,
	}
}

func (e *PermanentError) Error() string {
	return e.cause.Error()
}

func (e *PermanentError) Unwrap() error {
	return e.cause
}

// TemporaryError represents a retryable error and signals to a retry loop that
// an operation may be retried with an optional wait interval.
type TemporaryError struct {
	wait    time.Duration
	message string
}

// Temporary marks an operation as retryable; the error may carry a wait
// that overrides the retry policy.
func Temporary(message string) error {
	return &TemporaryError{
		message: message,
	}
}

// TemporaryFromResponse is Temporary with the wait read from Retry-After.
func TemporaryFromResponse(message string, res *http.Response) error {
	return &TemporaryError{
		wait:    retryIntervalFromResponse(res),
		message: message,
	}
}

func (e *TemporaryError) Error() string {
	return e.message
}

// RetryAfter is the wait before retrying. Zero means use the policy's own wait,
// not retry at once.
func (e *TemporaryError) RetryAfter() time.Duration {
	return e.wait
}

func retryIntervalFromResponse(res *http.Response) time.Duration {
	if res == nil {
		return 0
	}

	retryAfterMsVal := res.Header.Get("retry-after-ms")
	if retryAfterMsVal != "" {
		if wait, ok := waitOf(retryAfterMsVal, time.Millisecond); ok {
			return wait
		}
	}

	retryVal := res.Header.Get("retry-after")
	if retryVal == "" {
		return 0
	}

	if wait, ok := waitOf(retryVal, time.Second); ok {
		return wait
	}

	parsedDate, err := time.Parse(time.RFC1123, retryVal)
	if err == nil {
		delta := time.Until(parsedDate)
		if delta < 0 {
			return 0
		} else {
			return delta
		}
	}

	return 0
}

// IsPermanentError returns true if an error value is or contains a
// PermanentError in its chain of errors.
func IsPermanentError(err error) bool {
	if err == nil {
		return false
	}

	var pe *PermanentError
	return errors.As(err, &pe)
}

// IsTemporaryError returns true if an error value is or contains a
// TemporaryError in its chain of errors.
func IsTemporaryError(err error) bool {
	if err == nil {
		return false
	}

	var pe *TemporaryError
	return errors.As(err, &pe)
}

// DefaultConfig is the rule every request starts with: up to ten seconds of retries.
func DefaultConfig() *Config {
	return &Config{
		Strategy:              "backoff",
		Backoff:               &BackoffStrategy{InitialInterval: 500, MaxInterval: 4000, Exponent: 2, MaxElapsedTime: 10000},
		RetryConnectionErrors: true,
	}
}

// StatusCodes are the HTTP statuses that are retried.
func StatusCodes() []string {
	return []string{"429", "500", "502", "503"}
}

func waitOf(value string, unit time.Duration) (time.Duration, bool) {
	number, err := strconv.ParseFloat(value, 64)
	if (err != nil && !errors.Is(err, strconv.ErrRange)) || !(number >= 0) {
		return 0, false
	}
	// A wait past a day counts as a day, so it still ends the retries instead of being ignored.
	return time.Duration(min(number*float64(unit), float64(24*time.Hour))), true
}
