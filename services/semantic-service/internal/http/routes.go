// Package http wires semantic-service: ontology browsing (interest concepts)
// and SPARQL-backed recommendations, plus push-on-write ingestion.
package http

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hendrhou/wsw3-student-events/services/semantic-service/internal/sparql"
	"github.com/hendrhou/wsw3-student-events/services/shared/authx"
	"github.com/hendrhou/wsw3-student-events/services/shared/httpx"
)

// SPARQL is the store contract (faked in tests).
type SPARQL interface {
	Select(ctx context.Context, query string) ([]sparql.Binding, error)
	LoadTurtle(ctx context.Context, turtle string) error
}

// EventClient fetches full event summaries (semantic-service stores ids +
// topics; event-service stays the source of truth for capacity etc.).
type EventClient interface {
	GetEvent(ctx context.Context, id string) (map[string]any, error)
}

type Handlers struct {
	Attendance  AttendanceClient
	SPARQL      SPARQL
	Events      EventClient
	SessionKeys *authx.Issuer
	Logger      *slog.Logger
}

func RegisterRoutes(r *gin.Engine, h *Handlers) {
	r.GET("/api/ontology/interests", h.searchInterests)

	authed := r.Group("/", authx.RequireAuth(h.SessionKeys))
	authed.GET("/api/recommendations/me", h.recommendations)
	authed.GET("/api/recommendations/events/:id/category", h.sameCategory)
	authed.GET("/api/recommendations/events/:id/topics", h.sharedTopics)
	authed.GET("/api/recommendations/me/attendance", h.attendanceRecommendations)
	authed.GET("/api/recommendations/me/skills", h.skillsFromAttendance)
	authed.GET("/api/recommendations/events/:id/prerequisites", h.eventPrerequisites)
	authed.GET("/api/recommendations/events/:id/classifications", h.eventClassifications)

	// Service-to-service ingestion (compose network only; not routed by Kong)
	r.POST("/internal/ingest/event", h.ingestEvent)
	r.POST("/internal/ingest/interests", h.ingestInterests)
	r.POST("/internal/ingest/attendance", h.ingestAttendance)
}

// ---------- ontology browsing ----------

type interestDTO struct {
	Value string `json:"value"`
	Label string `json:"label"`
	URI   string `json:"uri"`
}

func (h *Handlers) searchInterests(c *gin.Context) {
	rows, err := h.SPARQL.Select(c.Request.Context(), sparql.SearchInterests(c.Query("q")))
	if err != nil {
		h.Logger.ErrorContext(c.Request.Context(), "interest search failed", "error", err)
		httpx.Abort(c, 502, "ontology store unavailable")
		return
	}
	out := make([]interestDTO, 0, len(rows))
	for _, row := range rows {
		uri := row["topic"]
		label := row["label"]
		out = append(out, interestDTO{Value: valueFromURI(uri), Label: label, URI: uri})
	}
	c.JSON(200, out)
}

// valueFromURI: "...ontology#SemanticWeb" → "semantic-web" (frontend value).
// Acronym fragments (all-caps like "RDF", "SPARQL") become a single lowercase word.
func valueFromURI(uri string) string {
	frag := uri
	if i := strings.LastIndex(uri, "#"); i >= 0 {
		frag = uri[i+1:]
	}
	if frag == strings.ToUpper(frag) {
		return strings.ToLower(frag)
	}
	var b strings.Builder
	for i, r := range frag {
		if r >= 'A' && r <= 'Z' && i > 0 {
			b.WriteByte('-')
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}

// ---------- recommendations ----------

func (h *Handlers) recommendations(c *gin.Context) {
	claims := authx.GetClaims(c)

	if !validResourceID(claims.UserID) {
		httpx.BadRequest(c, "invalid user ID")
		return
	}

	userURI := "https://campus-pulse.ufp.pt/users/" + claims.UserID

	h.semanticSuggestions(c, sparql.RecommendationsForUser(userURI), "CQ1")
}

// ---------- ingestion (push-on-write) ----------

type ingestEventBody struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Category string   `json:"category"`
	Date     string   `json:"date"`
	Venue    string   `json:"venue"`
	Topics   []string `json:"topics"`
}

func (h *Handlers) ingestEvent(c *gin.Context) {
	var body ingestEventBody
	if err := c.ShouldBindJSON(&body); err != nil || body.ID == "" {
		httpx.BadRequest(c, "id is required")
		return
	}
	var b strings.Builder
	esc := strings.ReplaceAll
	b.WriteString(fmt.Sprintf(`<https://campus-pulse.ufp.pt/events/%s> a cp:Event ;
	cp:eventTitle "%s" ; cp:eventCategory "%s" ; cp:eventDate "%s"^^xsd:date ; cp:venueName "%s"`,
		esc(body.ID, `"`, `\"`), esc(body.Title, `"`, `\"`), esc(body.Category, `"`, `\"`),
		esc(body.Date, `"`, `\"`), esc(body.Venue, `"`, `\"`)))
	for _, t := range body.Topics {
		b.WriteString(fmt.Sprintf(" ; cp:hasTopic cp:%s", pascal(t)))
	}
	if strings.EqualFold(strings.TrimSpace(body.Category), "workshop") {
		b.WriteString(" ; a cp:WorkshopEvent")
	}
	if body.Category != "" {
		categoryURI := "https://campus-pulse.ufp.pt/ontology#" + pascal(body.Category)
		b.WriteString(fmt.Sprintf(" ; cp:hasCategory <%s>", categoryURI))
	}

	venueURI := ""
	if strings.TrimSpace(body.Venue) != "" {
		venueURI = "https://campus-pulse.ufp.pt/venues/" + venueSlug(body.Venue)
		b.WriteString(fmt.Sprintf(" ; cp:hostedAt <%s>", venueURI))
	}

	b.WriteString(" .")

	if venueURI != "" {
		b.WriteString(fmt.Sprintf("\n<%s> a cp:Venue ; <https://schema.org/name> %q .", venueURI, body.Venue))
	}
	if err := h.SPARQL.LoadTurtle(c.Request.Context(), "@prefix cp: <https://campus-pulse.ufp.pt/ontology#> .\n@prefix xsd: <http://www.w3.org/2001/XMLSchema#> .\n"+b.String()); err != nil {
		h.Logger.ErrorContext(c.Request.Context(), "event ingestion failed", "error", err)
		httpx.Abort(c, 502, "ontology store unavailable")
		return
	}
	c.Status(204)
}

type ingestInterestsBody struct {
	UserID       string   `json:"userId"`
	InterestURIs []string `json:"interestUris"`
}

func (h *Handlers) ingestInterests(c *gin.Context) {
	var body ingestInterestsBody
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID == "" {
		httpx.BadRequest(c, "userId is required")
		return
	}
	var b strings.Builder
	for _, uri := range body.InterestURIs {
		frag := uri
		if i := strings.LastIndex(uri, "#"); i >= 0 {
			frag = uri[i+1:]
		}
		b.WriteString(fmt.Sprintf("<https://campus-pulse.ufp.pt/users/%s> a cp:Participant ; cp:hasInterest cp:%s .\n", body.UserID, frag))
	}
	if err := h.SPARQL.LoadTurtle(c.Request.Context(), "@prefix cp: <https://campus-pulse.ufp.pt/ontology#> .\n"+b.String()); err != nil {
		h.Logger.ErrorContext(c.Request.Context(), "interest ingestion failed", "error", err)
		httpx.Abort(c, 502, "ontology store unavailable")
		return
	}
	c.Status(204)
}

func pascal(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "rdf":
		return "RDF"
	case "sparql":
		return "SPARQL"
	}
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == '-' || r == ' ' })
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

// ---------- HTTP peer client for event-service ----------

type httpEventClient struct {
	baseURL string
	client  *http.Client
}

func NewEventClient(baseURL string) EventClient {
	return &httpEventClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *httpEventClient) GetEvent(ctx context.Context, id string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/events/"+id, nil)
	if err != nil {
		return nil, fmt.Errorf("create event request: %w", err)
	}
	resp, err := httpx.DoWithRetry(c.client, req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("event-service answered %d", resp.StatusCode)
	}
	var out map[string]any
	return out, json.NewDecoder(resp.Body).Decode(&out)
}

func venueSlug(value string) string {
	parts := strings.FieldsFunc(strings.ToLower(value), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
	return strings.Join(parts, "-")
}

// ---------- Attendance ingestion (CQ4) ----------

type ingestAttendanceBody struct {
	UserID  string `json:"userId"`
	EventID string `json:"eventId"`
}

func validResourceID(value string) bool {
	if value == "" {
		return false
	}

	for _, r := range value {
		if !((r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '-' || r == '_') {
			return false
		}
	}

	return true
}

func (h *Handlers) ingestAttendance(c *gin.Context) {
	var body ingestAttendanceBody

	if err := c.ShouldBindJSON(&body); err != nil ||
		!validResourceID(body.UserID) ||
		!validResourceID(body.EventID) {
		httpx.BadRequest(c, "valid userId and eventId are required")
		return
	}

	turtle := fmt.Sprintf(
		`@prefix cp: <https://campus-pulse.ufp.pt/ontology#> .
<https://campus-pulse.ufp.pt/users/%s> a cp:Participant ;
    cp:attended <https://campus-pulse.ufp.pt/events/%s> .`,
		body.UserID, body.EventID,
	)

	if err := h.SPARQL.LoadTurtle(c.Request.Context(), turtle); err != nil {
		h.Logger.ErrorContext(c.Request.Context(),
			"attendance ingestion failed", "error", err)
		httpx.Abort(c, 502, "ontology store unavailable")
		return
	}

	c.Status(204)
}
