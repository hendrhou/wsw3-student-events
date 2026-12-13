package http

import (
	"bytes"
	"encoding/json"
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

func TestCompetencyRecommendations(t *testing.T) {
	cases := []struct {
		name        string
		path        string
		predicate   string
		reason      string
		explanation string
		row         sparql.Binding
	}{
		{
			"CQ2",
			"/api/recommendations/events/evt-sparql/category",
			"cp:hasCategory",
			"Workshop",
			"same category",
			sparql.Binding{
				"category": "https://campus-pulse.ufp.pt/ontology#Workshop",
			},
		},
		{
			"CQ3",
			"/api/recommendations/events/evt-sparql/topics",
			"cp:hasTopic",
			"Knowledge Graphs",
			"shares the topic",
			sparql.Binding{
				"topicLabel": "Knowledge Graphs",
			},
		},
		{
			"CQ4",
			"/api/recommendations/me/attendance",
			"cp:attended",
			"Same category",
			"Intro to SPARQL Workshop",
			sparql.Binding{
				"reason":        "Same category",
				"previousTitle": "Intro to SPARQL Workshop",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.row["event"] = "https://campus-pulse.ufp.pt/events/evt-rdf-lab"

			sp := &fakeSPARQL{
				rows: []sparql.Binding{tc.row},
			}

			ev := &fakeEvents{
				events: map[string]map[string]any{
					"evt-rdf-lab": {
						"id":    "evt-rdf-lab",
						"title": "RDF Knowledge Graphs Lab",
					},
				},
			}

			token := userToken(t)

			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if r.Header.Get("Authorization") != "Bearer "+token {
						w.WriteHeader(401)
						return
					}
					_, _ = w.Write([]byte(
						`{"eventIds":["evt-sparql"]}`,
					))
				},
			))
			defer server.Close()

			issuer, _ := authx.NewIssuer(testSecret, time.Hour)
			logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))

			gin.SetMode(gin.TestMode)
			r := gin.New()

			RegisterRoutes(r, &Handlers{
				SPARQL:      sp,
				Events:      ev,
				Attendance:  NewAttendanceClient(server.URL),
				SessionKeys: issuer,
				Logger:      logger,
			})

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Authorization", "Bearer "+token)

			r.ServeHTTP(w, req)

			if w.Code != 200 {
				t.Fatalf("expected 200, got %d: %s",
					w.Code, w.Body.String())
			}

			var out []struct {
				Event       map[string]any `json:"event"`
				MatchReason string         `json:"matchReason"`
				Explanation string         `json:"explanation"`
			}

			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}

			if len(out) != 1 {
				t.Fatalf("expected one suggestion, got %v", out)
			}

			if out[0].Event["id"] != "evt-rdf-lab" {
				t.Error("incorrect suggested event")
			}

			if out[0].MatchReason != tc.reason {
				t.Errorf("incorrect reason: %s", out[0].MatchReason)
			}

			if !strings.Contains(out[0].Explanation, tc.explanation) {
				t.Errorf("incorrect explanation: %s", out[0].Explanation)
			}

			if len(sp.queries) != 1 ||
				!strings.Contains(sp.queries[0], tc.predicate) {
				t.Error("incorrect SPARQL query")
			}

			if tc.name == "CQ4" {
				if len(sp.loaded) != 1 {
					t.Fatal("attendance was not synchronized")
				}

				if !strings.Contains(sp.queries[0], "users/usr_vitor") {
					t.Error("query must target authenticated user")
				}
			}
		})
	}
}

func TestCompetencyRecommendationsRequireAuth(t *testing.T) {
	r := setup(&fakeSPARQL{}, &fakeEvents{})

	paths := []string{
		"/api/recommendations/events/evt-sparql/category",
		"/api/recommendations/events/evt-sparql/topics",
		"/api/recommendations/me/attendance",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			w := httptest.NewRecorder()

			r.ServeHTTP(w, httptest.NewRequest(
				http.MethodGet, path, nil))

			if w.Code != 401 {
				t.Errorf("expected 401, got %d", w.Code)
			}
		})
	}
}

func TestCompetencyDeduplicatesEvents(t *testing.T) {
	sp := &fakeSPARQL{
		rows: []sparql.Binding{
			{
				"event":      "https://campus-pulse.ufp.pt/events/evt-rdf-lab",
				"topicLabel": "RDF",
			},
			{
				"event":      "https://campus-pulse.ufp.pt/events/evt-rdf-lab",
				"topicLabel": "Knowledge Graphs",
			},
			{
				"event":      "https://campus-pulse.ufp.pt/events/evt-rdf-lab",
				"topicLabel": "RDF",
			},
		},
	}

	ev := &fakeEvents{
		events: map[string]map[string]any{
			"evt-rdf-lab": {
				"id":    "evt-rdf-lab",
				"title": "RDF Knowledge Graphs Lab",
			},
		},
	}

	r := setup(sp, ev)
	w := httptest.NewRecorder()

	req := httptest.NewRequest(http.MethodGet,
		"/api/recommendations/events/evt-sparql/topics", nil)

	req.Header.Set("Authorization", "Bearer "+userToken(t))
	r.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var out []struct {
		MatchReason string `json:"matchReason"`
		Explanation string `json:"explanation"`
	}

	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}

	if len(out) != 1 {
		t.Fatalf("expected one unique event, got %d", len(out))
	}

	if out[0].MatchReason != "RDF, Knowledge Graphs" {
		t.Errorf("incorrect reasons: %s", out[0].MatchReason)
	}

	if strings.Count(out[0].Explanation, "RDF") != 1 ||
		strings.Count(out[0].Explanation, "Knowledge Graphs") != 1 {
		t.Errorf("incorrect explanation: %s", out[0].Explanation)
	}
}
