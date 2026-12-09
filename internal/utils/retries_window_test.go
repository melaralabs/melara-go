package utils

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/melaralabs/melara-go/retry"
)

type lateTimer struct{ fired chan time.Time }

func (t *lateTimer) Start(wait time.Duration) {
	time.Sleep(wait + 100*time.Millisecond)
	t.fired <- time.Now()
}
func (t *lateTimer) C() <-chan time.Time { return t.fired }
func (t *lateTimer) Stop()               {}

func TestNothingIsSentOnceAWaitHasOverrunTheWindow(t *testing.T) {
	original := newTimer
	newTimer = func() Timer { return &lateTimer{fired: make(chan time.Time, 1)} }
	defer func() { newTimer = original }()
	attempts := 0
	config := &retry.Config{Strategy: "backoff",
		Backoff: &retry.BackoffStrategy{InitialInterval: 1, MaxInterval: 1, Exponent: 1, MaxElapsedTime: 50}}
	res, err := Retry(context.Background(), Retries{Config: config, StatusCodes: []string{"429"}},
		func() (*http.Response, error) {
			attempts++
			return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After-Ms": {"20"}},
				Body: io.NopCloser(strings.NewReader("{}"))}, nil
		})
	if attempts != 1 || err != nil || res.StatusCode != 429 {
		t.Errorf("attempts = %d, response = %v, error = %v", attempts, res, err)
	}
}
