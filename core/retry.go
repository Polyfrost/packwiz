package core

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

const retryMaxWait = 20 * time.Second

type RetryTransport struct {
	Base http.RoundTripper
}

func (t RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.Base.RoundTrip(req)
	if !shouldRetry(resp, err) || !rewindBody(req) {
		return resp, err
	}
	wait := retryWait(resp)
	if resp != nil {
		_ = resp.Body.Close()
		fmt.Fprintf(os.Stderr, "%s returned %s for %s, retrying in %s\n", req.URL.Host, resp.Status, req.URL.Path, wait)
	} else {
		fmt.Fprintf(os.Stderr, "Request to %s%s failed (%v), retrying in %s\n", req.URL.Host, req.URL.Path, err, wait)
	}
	select {
	case <-time.After(wait):
	case <-req.Context().Done():
		return nil, req.Context().Err()
	}
	return t.Base.RoundTrip(req)
}

func shouldRetry(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}
	return resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 ||
		(resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-Ratelimit-Remaining") == "0")
}

func rewindBody(req *http.Request) bool {
	if req.Body == nil || req.Body == http.NoBody {
		return true
	}
	if req.GetBody == nil {
		return false
	}
	body, err := req.GetBody()
	if err != nil {
		return false
	}
	req.Body = body
	return true
}

func retryWait(resp *http.Response) time.Duration {
	if resp != nil {
		for _, h := range []string{"Retry-After", "X-Ratelimit-Reset"} {
			s, err := strconv.ParseInt(resp.Header.Get(h), 10, 64)
			if err != nil || s < 0 {
				continue
			}
			if s > 1_000_000_000 {
				s -= time.Now().Unix()
			}
			return min(time.Duration(max(s, 0)+1)*time.Second, retryMaxWait)
		}
	}
	return retryMaxWait
}
