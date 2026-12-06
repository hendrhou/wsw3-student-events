package httpx

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDoWithRetry(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		statuses   []int
		wantStatus int
		wantCalls  int32
	}{
		{
			"recovers_after_502",
			http.MethodGet,
			[]int{502, 200},
			200, 2,
		},
		{
			"does_not_retry_404",
			http.MethodGet,
			[]int{404},
			404, 1,
		},
		{
			"stops_after_three_attempts",
			http.MethodGet,
			[]int{503},
			503, 3,
		},
		{
			"does_not_retry_post",
			http.MethodPost,
			[]int{503},
			503, 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls atomic.Int32

			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					index := int(calls.Add(1)) - 1
					if index >= len(tt.statuses) {
						index = len(tt.statuses) - 1
					}
					w.WriteHeader(tt.statuses[index])
				},
			))
			defer server.Close()

			client := &http.Client{Timeout: 3 * time.Second}

			req, err := http.NewRequest(
				tt.method, server.URL, nil,
			)
			if err != nil {
				t.Fatal(err)
			}

			resp, err := DoWithRetry(client, req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d",
					resp.StatusCode, tt.wantStatus)
			}

			if calls.Load() != tt.wantCalls {
				t.Errorf("calls = %d, want %d",
					calls.Load(), tt.wantCalls)
			}
		})
	}
}

func TestDoWithRetryCancelledContext(t *testing.T) {
	var calls atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.WriteHeader(200)
		},
	))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, server.URL, nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	client := &http.Client{Timeout: 3 * time.Second}

	_, err = DoWithRetry(client, req)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}

	if calls.Load() != 0 {
		t.Fatal("cancelled request reached server")
	}
}

func TestDoWithRetryGlobalTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		},
	))
	defer server.Close()

	client := &http.Client{Timeout: 150 * time.Millisecond}

	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := DoWithRetry(client, req)
	if resp != nil {
		resp.Body.Close()
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected global timeout, got %v", err)
	}
}

func TestDoWithRetryResponseBody(t *testing.T) {
	var calls atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusBadGateway)
				return
			}

			_, _ = w.Write([]byte("event-data"))
		},
	))
	defer server.Close()

	client := &http.Client{Timeout: 3 * time.Second}

	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := DoWithRetry(client, req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	if string(body) != "event-data" {
		t.Fatalf("unexpected body: %s", body)
	}

	if calls.Load() != 2 {
		t.Fatalf("expected 2 calls, got %d", calls.Load())
	}
}

type retryTestTransport struct {
	calls int
}

func (tr *retryTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tr.calls++

	if tr.calls == 1 {
		return nil, &net.OpError{
			Op:  "dial",
			Net: "tcp",
			Err: errors.New("connection refused"),
		}
	}

	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader("recovered")),
		Header:     make(http.Header),
		Request:    req,
	}, nil
}

func TestDoWithRetryNetworkError(t *testing.T) {
	transport := &retryTestTransport{}

	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: transport,
	}

	req, err := http.NewRequest(http.MethodGet, "http://example.test", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := DoWithRetry(client, req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 || transport.calls != 2 {
		t.Fatal("expected recovery after one network error")
	}
}
