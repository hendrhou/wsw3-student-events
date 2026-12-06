package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
)

func SubscribeRegistrationCreated(
	conn *nats.Conn,
	logger *slog.Logger,
	handler func(context.Context, RegistrationCreated) error,
) (*nats.Subscription, error) {
	sub, err := conn.QueueSubscribe(
		RegistrationCreatedSubject,
		TicketWorkersQueue,
		func(msg *nats.Msg) {
			var event RegistrationCreated

			if err := json.Unmarshal(msg.Data, &event); err != nil {
				logger.Error("invalid registration event", "error", err)
				return
			}

			if event.BookingRef == "" {
				logger.Error("invalid registration event",
					"error", errors.New("missing bookingRef"))
				return
			}

			ctx, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			if err := handler(ctx, event); err != nil {
				logger.ErrorContext(ctx,
					"registration event processing failed",
					"error", err,
				)
				return
			}

			logger.InfoContext(ctx,
				"registration event processed",
				"bookingRef", event.BookingRef,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	if err := conn.FlushTimeout(3 * time.Second); err != nil {
		_ = sub.Unsubscribe()
		return nil, err
	}

	return sub, nil
}
