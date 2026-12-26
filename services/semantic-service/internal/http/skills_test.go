package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hendrhou/wsw3-student-events/services/semantic-service/internal/sparql"
	"github.com/hendrhou/wsw3-student-events/services/shared/authx"
)

type failingSkillSPARQL struct {
	fakeSPARQL
}

func (f *failingSkillSPARQL) Select(
	ctx context.Context, query string,
) ([]sparql.Binding, error) {
	return nil, errors.New("SPARQL unavailable")
}

func TestSkillsFromAttendance(t *testing.T) {
	cases := []struct {
		name             string
		authenticated    bool
		attendanceStatus int
		rows             []sparql.Binding
		sparqlFailure    bool
		expectedStatus   int
	}{
		{
			name:           "unauthenticated",
			expectedStatus: 401,
		},
		{
			name:             "skills returned",
			authenticated:    true,
			attendanceStatus: 200,
			rows: []sparql.Binding{
				{
					"skill":      "https://campus-pulse.ufp.pt/ontology#SPARQLQuerying",
					"skillLabel": "SPARQL querying",
					"event":      "https://campus-pulse.ufp.pt/events/evt-sparql",
					"title":      "Intro to SPARQL Workshop",
				},
			},
			expectedStatus: 200,
		},
		{
			name:             "empty history",
			authenticated:    true,
			attendanceStatus: 200,
			expectedStatus:   200,
		},
		{
			name:             "attendance unavailable",
			authenticated:    true,
			attendanceStatus: 503,
			expectedStatus:   502,
		},
		{
			name:             "SPARQL unavailable",
			authenticated:    true,
			attendanceStatus: 200,
			sparqlFailure:    true,
			expectedStatus:   502,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			token := userToken(t)

			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet ||
						r.URL.Path != "/internal/attendance/me" {
						w.WriteHeader(404)
						return
					}

					if r.Header.Get("Authorization") != "Bearer "+token {
						w.WriteHeader(401)
						return
					}

					if tc.attendanceStatus != 200 {
						w.WriteHeader(tc.attendanceStatus)
						return
					}

					w.Header().Set("Content-Type", "application/json")

					if tc.name == "empty history" {
						_, _ = w.Write([]byte(`{"eventIds":[]}`))
					} else {
						_, _ = w.Write([]byte(`{"eventIds":["evt-sparql"]}`))
					}
				},
			))
			defer server.Close()

			sp := &fakeSPARQL{rows: tc.rows}

			var store SPARQL = sp

			if tc.sparqlFailure {
				store = &failingSkillSPARQL{}
			}

			issuer, _ := authx.NewIssuer(testSecret, time.Hour)
			logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))

			gin.SetMode(gin.TestMode)
			r := gin.New()

			RegisterRoutes(r, &Handlers{
				SPARQL:      store,
				Events:      &fakeEvents{},
				Attendance:  NewAttendanceClient(server.URL),
				SessionKeys: issuer,
				Logger:      logger,
			})

			w := httptest.NewRecorder()
			req := httptest.NewRequest(
				http.MethodGet,
				"/api/recommendations/me/skills",
				nil,
			)

			if tc.authenticated {
				req.Header.Set("Authorization", "Bearer "+token)
			}

			r.ServeHTTP(w, req)

			if w.Code != tc.expectedStatus {
				t.Fatalf("expected %d, got %d: %s",
					tc.expectedStatus, w.Code, w.Body.String())
			}

			if tc.expectedStatus != 200 {
				if len(sp.queries) != 0 {
					t.Fatal("unexpected SPARQL query")
				}
				return
			}

			var out []map[string]string

			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}

			if out == nil || len(out) != len(tc.rows) {
				t.Fatalf("unexpected response: %s", w.Body.String())
			}

			if len(sp.queries) != 1 ||
				!strings.Contains(sp.queries[0], "cp:teachesSkill") ||
				!strings.Contains(sp.queries[0], "cp:attended") ||
				!strings.Contains(sp.queries[0], "users/usr_vitor") {
				t.Fatal("incorrect skill query")
			}

			if len(tc.rows) > 0 {
				if out[0]["skillUri"] != tc.rows[0]["skill"] ||
					out[0]["skillLabel"] != tc.rows[0]["skillLabel"] ||
					out[0]["eventUri"] != tc.rows[0]["event"] ||
					out[0]["eventTitle"] != tc.rows[0]["title"] {
					t.Fatal("incorrect skill response")
				}

				if len(sp.loaded) != 1 ||
					!strings.Contains(sp.loaded[0], "cp:attended") {
					t.Fatal("attendance was not synchronized")
				}
			}
		})
	}
}
