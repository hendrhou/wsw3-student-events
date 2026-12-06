package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAttachCredentialIsIdempotent(t *testing.T) {
	ctx := context.Background()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required")
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}

	cfg.MaxConns = 1

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx,
		`CREATE TEMP TABLE tickets (LIKE public.tickets INCLUDING ALL)`)
	if err != nil {
		t.Fatal(err)
	}

	st := &Store{pool: pool}

	ticket := &Ticket{
		ID:             "tkt_test",
		BookingRef:     "CP-2026-10001",
		EventID:        "evt-test",
		EventTitle:     "Test Event",
		DateVenueLabel: "Test Venue",
		EventDate:      time.Now(),
		UserID:         "usr-test",
		UserName:       "Test Student",
		StudentNumber:  "20260001",
	}

	if err := st.Create(ctx, ticket); err != nil {
		t.Fatal(err)
	}

	if err := st.AttachCredential(ctx, ticket.BookingRef,
		[]byte(`{"version":"A"}`), "jwt-A"); err != nil {
		t.Fatal(err)
	}

	if err := st.AttachCredential(ctx, ticket.BookingRef,
		[]byte(`{"version":"B"}`), "jwt-B"); err != nil {
		t.Fatal(err)
	}

	saved, err := st.GetByBookingRef(ctx, ticket.BookingRef)
	if err != nil {
		t.Fatal(err)
	}

	if saved.VcJWT == nil || *saved.VcJWT != "jwt-A" {
		t.Fatal("original credential was overwritten")
	}
}
