package http

import (
	"context"

	"github.com/hendrhou/wsw3-student-events/services/shared/messaging"
)

func (h *Handlers) HandleRegistrationCreated(
	ctx context.Context,
	event messaging.RegistrationCreated,
) error {
	return h.IssueOne(ctx, issueBody(event))
}
