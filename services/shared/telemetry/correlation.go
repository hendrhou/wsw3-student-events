package telemetry

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"regexp"
)

const CorrelationHeader = "X-Correlation"

type correlationKey struct{}

var correlationPattern = regexp.MustCompile(`^(c-[a-f0-9]{32}|[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12})$`)

func correlationID(ctx context.Context) string {
	value, _ := ctx.Value(correlationKey{}).(string)
	return value
}

func withCorrelation(ctx context.Context, incoming string) context.Context {
	if !correlationPattern.MatchString(incoming) {
		var random [16]byte
		if _, err := rand.Read(random[:]); err != nil {
			return ctx
		}
		incoming = "c-" + hex.EncodeToString(random[:])
	}

	return context.WithValue(ctx, correlationKey{}, incoming)
}
