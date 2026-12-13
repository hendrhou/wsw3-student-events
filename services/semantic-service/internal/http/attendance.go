package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type AttendanceClient interface {
	GetAttendance(ctx context.Context, authorization string) ([]string, error)
}

type httpAttendanceClient struct {
	baseURL string
	client  *http.Client
}

func NewAttendanceClient(baseURL string) AttendanceClient {
	if strings.TrimSpace(baseURL) == "" {
		return nil
	}

	return &httpAttendanceClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: 3 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *httpAttendanceClient) GetAttendance(
	ctx context.Context, authorization string,
) ([]string, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"/internal/attendance/me",
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", authorization)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"registration-service answered %d", resp.StatusCode,
		)
	}

	var out struct {
		EventIDs []string `json:"eventIds"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}

	return out.EventIDs, nil
}

// syncAttendance restores confirmed attendance into the RDF graph.
func (h *Handlers) syncAttendance(
	ctx context.Context, userID, authorization string,
) error {
	if !validResourceID(userID) {
		return fmt.Errorf("invalid user ID")
	}

	if h.Attendance == nil {
		return fmt.Errorf("attendance client not configured")
	}

	eventIDs, err := h.Attendance.GetAttendance(ctx, authorization)
	if err != nil {
		return fmt.Errorf("fetch attendance: %w", err)
	}

	if len(eventIDs) == 0 {
		return nil
	}

	var b strings.Builder

	b.WriteString("@prefix cp: <https://campus-pulse.ufp.pt/ontology#> .\n")

	for _, eventID := range eventIDs {
		if !validResourceID(eventID) {
			return fmt.Errorf("invalid attendance event ID")
		}

		fmt.Fprintf(&b,
			"<https://campus-pulse.ufp.pt/users/%s> a cp:Participant ; cp:attended <https://campus-pulse.ufp.pt/events/%s> .\n",
			userID, eventID,
		)
	}

	if err := h.SPARQL.LoadTurtle(ctx, b.String()); err != nil {
		return fmt.Errorf("synchronize attendance: %w", err)
	}

	return nil
}
