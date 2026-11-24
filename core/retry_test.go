package core

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestRetryTransportRetries429Once(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("X-Ratelimit-Reset", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := &http.Client{Transport: RetryTransport{http.DefaultTransport}}
	resp, err := client.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || calls != 2 {
		t.Fatalf("got status %d after %d calls", resp.StatusCode, calls)
	}
}

func TestRetryWaitGitHubResetTimestamp(t *testing.T) {
	resp := &http.Response{Header: http.Header{}}
	resp.Header.Set("X-Ratelimit-Reset", strconv.FormatInt(time.Now().Unix()+5, 10))
	if w := retryWait(resp); w < 5*time.Second || w > 6*time.Second {
		t.Fatalf("got wait %s", w)
	}
	resp.Header.Set("X-Ratelimit-Reset", strconv.FormatInt(time.Now().Unix()+3600, 10))
	if w := retryWait(resp); w != retryMaxWait {
		t.Fatalf("got wait %s", w)
	}
}
