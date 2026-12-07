package telemetry

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCorrelationAcrossServices(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var logsA, logsB bytes.Buffer

	a, err := New(Config{Service: "service-a", SampleRatio: 1}, &logsA)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown(context.Background())

	b, err := New(Config{Service: "service-b", SampleRatio: 1}, &logsB)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Shutdown(context.Background())

	routerB := gin.New()
	routerB.Use(b.Middleware())
	routerB.GET("/internal", func(c *gin.Context) {
		b.Logger.InfoContext(c.Request.Context(), "service B")
		c.Status(http.StatusOK)
	})

	serverB := httptest.NewServer(routerB)
	defer serverB.Close()

	client := &http.Client{
		Transport: a.Transport(http.DefaultTransport),
	}

	routerA := gin.New()
	routerA.Use(a.Middleware())
	routerA.GET("/start", func(c *gin.Context) {
		a.Logger.InfoContext(c.Request.Context(), "service A")

		req, err := http.NewRequestWithContext(
			c.Request.Context(), http.MethodGet,
			serverB.URL+"/internal", nil,
		)
		if err != nil {
			c.Status(500)
			return
		}

		resp, err := client.Do(req)
		if err != nil {
			c.Status(502)
			return
		}
		defer resp.Body.Close()

		c.Status(resp.StatusCode)
	})

	for _, incoming := range []string{
		"",
		"550e8400-e29b-41d4-a716-446655440000",
		"invalid-correlation",
	} {
		logsA.Reset()
		logsB.Reset()

		req := httptest.NewRequest(http.MethodGet, "/start", nil)
		req.Header.Set(CorrelationHeader, incoming)

		result := httptest.NewRecorder()
		routerA.ServeHTTP(result, req)

		id := result.Header().Get(CorrelationHeader)

		if result.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d", result.Code)
		}

		if !correlationPattern.MatchString(id) {
			t.Fatalf("invalid correlation: %q", id)
		}

		if correlationPattern.MatchString(incoming) && id != incoming {
			t.Fatal("valid correlation was replaced")
		}

		expected := `"correlation":"` + id + `"`

		if !strings.Contains(logsA.String(), expected) ||
			!strings.Contains(logsB.String(), expected) {
			t.Fatal("correlation missing across services")
		}
	}
}
