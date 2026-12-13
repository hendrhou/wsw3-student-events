// registration-service: registrations, capacity coordination, check-in
// (domain: participation). Verifies credentials via ticket-service at the door.
package main

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hendrhou/wsw3-student-events/services/registration-service/internal/http"
	"github.com/hendrhou/wsw3-student-events/services/registration-service/internal/store"
	"github.com/hendrhou/wsw3-student-events/services/shared/authx"
	"github.com/hendrhou/wsw3-student-events/services/shared/configuration"
	"github.com/hendrhou/wsw3-student-events/services/shared/httpx"
	"github.com/hendrhou/wsw3-student-events/services/shared/messaging"
	"github.com/hendrhou/wsw3-student-events/services/shared/telemetry"
	"github.com/nats-io/nats.go"
)

func main() {
	httpx.RunHealthcheck()
	observability, err := telemetry.Start("registration-service")
	if err != nil {
		slog.Error("telemetry configuration invalid", "error", err)
		os.Exit(1)
	}
	defer telemetry.Flush(observability)
	logger := observability.Logger
	slog.SetDefault(logger)

	cfg, err := configuration.Load([]string{"DATABASE_URL", "JWT_SECRET", "EVENT_SERVICE_URL", "TICKET_SERVICE_URL"})
	if err != nil {
		logger.Error("configuration invalid", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database unavailable", "error", err)
		os.Exit(1)
	}
	defer st.Close()
	if err := observability.ObservePool(st.Stats); err != nil {
		logger.Error("database metrics setup failed", "error", err)
		os.Exit(1)
	}
	if err := st.Migrate(ctx); err != nil {
		logger.Error("migrations failed", "error", err)
		os.Exit(1)
	}

	issuer, err := authx.NewIssuer(os.Getenv("JWT_SECRET"), 24*time.Hour)
	if err != nil {
		logger.Error("jwt issuer invalid", "error", err)
		os.Exit(1)
	}

	if cfg.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(observability.Middleware(), httpx.RequestLogger(logger), httpx.Recovery(logger))
	httpx.Healthz(router)
	httpx.Readyz(router, map[string]func(context.Context) error{
		"postgres": st.Ping,
	})
	var publisher *messaging.Publisher

	if natsURL := os.Getenv("NATS_URL"); natsURL != "" {
		nc, err := nats.Connect(natsURL,
			nats.Name("registration-service"),
			nats.Timeout(3*time.Second),
			nats.MaxReconnects(-1),
		)
		if err != nil {
			logger.Warn("NATS unavailable, using HTTP", "error", err)
		} else {
			defer nc.Close()
			publisher = messaging.NewPublisher(nc)
			logger.Info("NATS publisher ready")
		}
	}

	http.RegisterRoutes(router, &http.Handlers{
		SemanticURL: os.Getenv("SEMANTIC_SERVICE_URL"),
		Publisher:   publisher,
		Store:       st,
		Events:      http.NewEventClient(os.Getenv("EVENT_SERVICE_URL")),
		Tickets:     http.NewTicketClient(os.Getenv("TICKET_SERVICE_URL")),
		Issuer:      issuer,
		Logger:      logger,
	})

	logger.Info("registration-service listening", "port", cfg.Port, "env", cfg.Env)
	if err := observability.Serve(router, ":"+strconv.Itoa(cfg.Port)); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
