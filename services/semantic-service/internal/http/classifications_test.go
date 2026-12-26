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

func TestEventClassifications(t *testing.T) {
	cases := []struct {
		name           string
		authenticated  bool
		eventID        string
		rows           []sparql.Binding
		sparqlFailure  bool
		expectedStatus int
	}{
		{
			name:           "unauthenticated",
			eventID:        "evt-sparql",
			expectedStatus: 401,
		},
		{
			name:          "classifications returned",
			authenticated: true,
			eventID:       "evt-sparql",
			rows: []sparql.Binding{
				{
					"classification": "https://campus-pulse.ufp.pt/ontology#IntermediateEvent",
					"label":          "Intermediate event",
				},
				{
					"classification": "https://campus-pulse.ufp.pt/ontology#TechnicalLearningEvent",
					"label":          "Technical learning event",
				},
			},
			expectedStatus: 200,
		},
		{
			name:           "no classification",
			authenticated:  true,
			eventID:        "evt-unknown-level",
			expectedStatus: 200,
		},
		{
			name:           "invalid event ID",
			authenticated:  true,
			eventID:        "invalid!",
			expectedStatus: 400,
		},
		{
			name:           "SPARQL unavailable",
			authenticated:  true,
			eventID:        "evt-sparql",
			sparqlFailure:  true,
			expectedStatus: 502,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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
				SessionKeys: issuer,
				Logger:      logger,
			})

			w := httptest.NewRecorder()
			req := httptest.NewRequest(
				http.MethodGet,
				"/api/recommendations/events/"+tc.eventID+"/classifications",
				nil,
			)

			if tc.authenticated {
				req.Header.Set("Authorization", "Bearer "+userToken(t))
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

			var out []struct {
				ClassURI string `json:"classUri"`
				Label    string `json:"label"`
			}

			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}

			if out == nil || len(out) != len(tc.rows) {
				t.Fatalf("unexpected response: %s", w.Body.String())
			}

			for i, row := range tc.rows {
				if out[i].ClassURI != row["classification"] ||
					out[i].Label != row["label"] {
					t.Fatal("incorrect classification response")
				}
			}

			if len(sp.queries) != 1 {
				t.Fatal("expected one SPARQL query")
			}

			expected := []string{
				"cp:hasDifficulty",
				"cp:teachesSkill",
				"rdfs:subClassOf*",
				"cp:TechnicalLearningEvent",
				"events/" + tc.eventID,
			}

			for _, fragment := range expected {
				if !strings.Contains(sp.queries[0], fragment) {
					t.Errorf("missing query fragment: %s", fragment)
				}
			}
		})
	}
}
