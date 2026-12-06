package messaging

import (
	"context"
	"encoding/json"

	"github.com/nats-io/nats.go"
)

type Publisher struct {
	conn *nats.Conn
}

func NewPublisher(conn *nats.Conn) *Publisher {
	return &Publisher{conn: conn}
}

func (p *Publisher) PublishRegistrationCreated(
	ctx context.Context,
	event RegistrationCreated,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	if err := p.conn.Publish(RegistrationCreatedSubject, data); err != nil {
		return err
	}

	return p.conn.FlushWithContext(ctx)
}
