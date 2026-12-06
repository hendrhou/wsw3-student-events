package httpx

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// DoWithRetry retries safe GET requests within a global timeout.
func DoWithRetry(client *http.Client, req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodGet {
		return client.Do(req)
	}

	ctx := req.Context()

	if client.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, client.Timeout)

		// Cancellation must happen after the response body is consumed.
		resp, err := retryGET(client, req.WithContext(ctx))
		if err != nil {
			cancel()
			return nil, err
		}

		resp.Body = &cancelBody{
			interfaceReadCloser: resp.Body,
			cancel:              cancel,
		}
		return resp, nil
	}

	return retryGET(client, req)
}

func retryGET(client *http.Client, req *http.Request) (*http.Response, error) {
	const maxAttempts = 3

	for attempt := 1; ; attempt++ {
		if err := req.Context().Err(); err != nil {
			return nil, err
		}

		resp, err := client.Do(req.Clone(req.Context()))

		retry := false

		if err != nil {
			var netErr net.Error
			retry = errors.As(err, &netErr)
		} else {
			switch resp.StatusCode {
			case 502, 503, 504:
				retry = true
			}
		}

		if !retry || attempt == maxAttempts {
			return resp, err
		}

		if resp != nil {
			_ = resp.Body.Close()
		}

		timer := time.NewTimer(time.Duration(attempt) * 100 * time.Millisecond)

		select {
		case <-req.Context().Done():
			timer.Stop()
			return nil, req.Context().Err()
		case <-timer.C:
		}
	}
}

type cancelBody struct {
	interfaceReadCloser
	cancel context.CancelFunc
}

type interfaceReadCloser interface {
	Read([]byte) (int, error)
	Close() error
}

func (b *cancelBody) Close() error {
	defer b.cancel()
	return b.interfaceReadCloser.Close()
}
