package http

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hendrhou/wsw3-student-events/services/semantic-service/internal/sparql"
	"github.com/hendrhou/wsw3-student-events/services/shared/authx"
	"github.com/hendrhou/wsw3-student-events/services/shared/httpx"
)

func (h *Handlers) sameCategory(c *gin.Context) {
	id := c.Param("id")

	if !validResourceID(id) {
		httpx.BadRequest(c, "invalid event ID")
		return
	}

	uri := "https://campus-pulse.ufp.pt/events/" + id

	h.semanticSuggestions(c, sparql.EventsBySameCategory(uri), "CQ2")
}

func (h *Handlers) sharedTopics(c *gin.Context) {
	id := c.Param("id")

	if !validResourceID(id) {
		httpx.BadRequest(c, "invalid event ID")
		return
	}

	uri := "https://campus-pulse.ufp.pt/events/" + id

	h.semanticSuggestions(c, sparql.EventsBySharedTopics(uri), "CQ3")
}

func (h *Handlers) attendanceRecommendations(c *gin.Context) {
	claims := authx.GetClaims(c)
	ctx := c.Request.Context()

	if !validResourceID(claims.UserID) {
		httpx.BadRequest(c, "invalid user ID")
		return
	}

	if err := h.syncAttendance(
		ctx, claims.UserID, c.GetHeader("Authorization"),
	); err != nil {
		h.Logger.WarnContext(ctx,
			"attendance synchronization failed", "error", err)
		httpx.Abort(c, 502, "attendance history unavailable")
		return
	}

	uri := "https://campus-pulse.ufp.pt/users/" + claims.UserID
	today := time.Now().UTC().Format("2006-01-02")

	h.semanticSuggestions(c,
		sparql.RecommendationsFromAttendance(uri, today), "CQ4")
}

func (h *Handlers) semanticSuggestions(
	c *gin.Context, query, cq string,
) {
	ctx := c.Request.Context()

	rows, err := h.SPARQL.Select(ctx, query)
	if err != nil {
		h.Logger.ErrorContext(ctx,
			"semantic query failed", "cq", cq, "error", err)
		httpx.Abort(c, 502, "recommendations unavailable")
		return
	}

	out := []gin.H{}
	positions := make(map[string]int)
	seenReasons := make(map[string]bool)

	for _, row := range rows {
		const prefix = "https://campus-pulse.ufp.pt/events/"

		if !strings.HasPrefix(row["event"], prefix) {
			continue
		}

		id := strings.TrimPrefix(row["event"], prefix)

		if !validResourceID(id) {
			continue
		}

		event, err := h.Events.GetEvent(ctx, id)
		if err != nil {
			h.Logger.WarnContext(ctx,
				"suggested event unavailable", "error", err)
			continue
		}

		var reason, explanation string

		switch cq {
		case "CQ1":
			reason = row["topicLabel"]
			explanation = fmt.Sprintf(
				"Recommended because you follow %s and this event covers that topic or one of its subtopics.", reason)

		case "CQ2":
			reason = strings.TrimPrefix(
				row["category"],
				"https://campus-pulse.ufp.pt/ontology#",
			)
			explanation = fmt.Sprintf(
				"This event belongs to the same category: %s.", reason)

		case "CQ3":
			reason = row["topicLabel"]
			explanation = fmt.Sprintf(
				"This event shares the topic %s.", reason)

		case "CQ4":
			reason = row["reason"]
			explanation = fmt.Sprintf(
				"Similar to %s, which you attended. Match: %s.",
				row["previousTitle"], reason)
		}

		key := id + "|" + explanation

		if seenReasons[key] {
			continue
		}
		seenReasons[key] = true

		if index, exists := positions[id]; exists {
			out[index]["explanation"] = out[index]["explanation"].(string) + " " + explanation

			reasons := strings.Split(out[index]["matchReason"].(string), ", ")
			found := false
			for _, existing := range reasons {
				if existing == reason {
					found = true
					break
				}
			}

			if !found {
				out[index]["matchReason"] = out[index]["matchReason"].(string) + ", " + reason
			}
			continue
		}

		positions[id] = len(out)

		out = append(out, gin.H{
			"event":       event,
			"matchReason": reason,
			"explanation": explanation,
		})
	}

	if cq == "CQ1" && len(out) > 5 {
		out = out[:5]
	}

	c.JSON(200, out)
}

func (h *Handlers) skillsFromAttendance(c *gin.Context) {
	claims := authx.GetClaims(c)
	ctx := c.Request.Context()

	if !validResourceID(claims.UserID) {
		httpx.BadRequest(c, "invalid user ID")
		return
	}

	if err := h.syncAttendance(
		ctx, claims.UserID, c.GetHeader("Authorization"),
	); err != nil {
		h.Logger.WarnContext(ctx,
			"attendance synchronization failed", "error", err)
		httpx.Abort(c, 502, "attendance history unavailable")
		return
	}

	uri := "https://campus-pulse.ufp.pt/users/" + claims.UserID

	rows, err := h.SPARQL.Select(
		ctx, sparql.SkillsFromAttendance(uri),
	)
	if err != nil {
		h.Logger.ErrorContext(ctx,
			"skill query failed", "error", err)
		httpx.Abort(c, 502, "skills unavailable")
		return
	}

	out := []gin.H{}

	for _, row := range rows {
		out = append(out, gin.H{
			"skillUri":   row["skill"],
			"skillLabel": row["skillLabel"],
			"eventUri":   row["event"],
			"eventTitle": row["title"],
		})
	}

	c.JSON(200, out)
}

func (h *Handlers) eventPrerequisites(c *gin.Context) {
	claims := authx.GetClaims(c)
	eventID := c.Param("id")
	ctx := c.Request.Context()

	if !validResourceID(eventID) || !validResourceID(claims.UserID) {
		httpx.BadRequest(c, "invalid resource ID")
		return
	}

	eventURI := "https://campus-pulse.ufp.pt/events/" + eventID
	userURI := "https://campus-pulse.ufp.pt/users/" + claims.UserID

	rows, err := h.SPARQL.Select(
		ctx, sparql.EventPrerequisites(eventURI, userURI),
	)

	if err != nil {
		h.Logger.ErrorContext(ctx,
			"prerequisite query failed", "error", err)
		httpx.Abort(c, 502, "prerequisites unavailable")
		return
	}

	out := []gin.H{}

	for _, row := range rows {
		out = append(out, gin.H{
			"skillUri":   row["skill"],
			"skillLabel": row["skillLabel"],
			"direct":     row["direct"] == "true" || row["direct"] == "1",
			"known":      row["known"] == "true" || row["known"] == "1",
		})
	}

	c.JSON(200, out)
}

func (h *Handlers) eventClassifications(c *gin.Context) {
	eventID := c.Param("id")
	ctx := c.Request.Context()

	if !validResourceID(eventID) {
		httpx.BadRequest(c, "invalid event ID")
		return
	}

	eventURI := "https://campus-pulse.ufp.pt/events/" + eventID

	rows, err := h.SPARQL.Select(
		ctx, sparql.EventClassifications(eventURI),
	)

	if err != nil {
		h.Logger.ErrorContext(ctx,
			"classification query failed", "error", err)
		httpx.Abort(c, 502, "classifications unavailable")
		return
	}

	out := []gin.H{}

	for _, row := range rows {
		out = append(out, gin.H{
			"classUri": row["classification"],
			"label":    row["label"],
		})
	}

	c.JSON(200, out)
}
