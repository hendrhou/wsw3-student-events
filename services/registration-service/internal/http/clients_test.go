package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestEventClientTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
				w.WriteHeader(http.StatusOK)
			}
		},
	))
	defer server.Close()

	client := NewEventClient(server.URL)

	_, err := client.GetEvent(context.Background(), "evt-test")

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected timeout, got %v", err)
	}
}
func TestAdjustCountersTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
				w.WriteHeader(http.StatusNoContent)
			}
		},
	))
	defer server.Close()

	client := NewEventClient(server.URL)

	err := client.AdjustCounters(
		context.Background(), "evt-test", 1, 0,
	)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected timeout, got %v", err)
	}
}

func TestTicketClientTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(7 * time.Second):
				w.WriteHeader(http.StatusOK)
			}
		},
	))
	defer server.Close()

	client := NewTicketClient(server.URL)

	_, err := client.Verify(context.Background(), "test-token")

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected timeout, got %v", err)
	}
}

func TestEventClientRecoversAfter502(t *testing.T) {
	var calls atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusBadGateway)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"evt-test","title":"Test Event"}`))
		},
	))
	defer server.Close()

	client := NewEventClient(server.URL)

	event, err := client.GetEvent(context.Background(), "evt-test")

	if err != nil {
		t.Fatalf("expected recovery, got %v", err)
	}

	if event == nil {
		t.Fatal("expected event data")
	}

	if calls.Load() != 2 {
		t.Fatalf("expected 2 calls, got %d", calls.Load())
	}
}
