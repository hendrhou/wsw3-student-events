package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSyncAttendance(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet ||
				r.URL.Path != "/internal/attendance/me" {
				w.WriteHeader(404)
				return
			}

			if r.Header.Get("Authorization") != "Bearer test-token" {
				w.WriteHeader(401)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(
				`{"eventIds":["evt-sparql","evt-hackathon"]}`,
			))
		},
	))
	defer server.Close()

	sp := &fakeSPARQL{}

	h := &Handlers{
		SPARQL:     sp,
		Attendance: NewAttendanceClient(server.URL),
	}

	err := h.syncAttendance(
		context.Background(),
		"usr_vitor",
		"Bearer test-token",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(sp.loaded) != 1 {
		t.Fatalf("expected one RDF insertion, got %d", len(sp.loaded))
	}

	expected := []string{
		"<https://campus-pulse.ufp.pt/users/usr_vitor>",
		"a cp:Participant",
		"cp:attended <https://campus-pulse.ufp.pt/events/evt-sparql>",
		"cp:attended <https://campus-pulse.ufp.pt/events/evt-hackathon>",
	}

	for _, fragment := range expected {
		if !strings.Contains(sp.loaded[0], fragment) {
			t.Errorf("missing RDF fragment: %s", fragment)
		}
	}
}

func TestSyncAttendanceUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(503)
		},
	))
	defer server.Close()

	sp := &fakeSPARQL{}

	h := &Handlers{
		SPARQL:     sp,
		Attendance: NewAttendanceClient(server.URL),
	}

	err := h.syncAttendance(
		context.Background(),
		"usr_vitor",
		"Bearer test-token",
	)

	if err == nil {
		t.Fatal("expected synchronization error")
	}

	if len(sp.loaded) != 0 {
		t.Fatal("RDF must not be modified after a failed request")
	}
}
