package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
)

func (r *repo) OrganizerDashboard(ctx context.Context, organizerID uuid.UUID) (domain.OrganizerDashboard, error) {
	var dash domain.OrganizerDashboard
	dash.Currency = domain.CurrencyETB
	err := r.q.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM events WHERE organizer_id=$1),
			(SELECT count(*) FROM tickets t JOIN events e ON e.id=t.event_id WHERE e.organizer_id=$1),
			(SELECT COALESCE(SUM(b.subtotal_cents),0) FROM bookings b JOIN events e ON e.id=b.event_id
			   WHERE e.organizer_id=$1 AND b.status='confirmed' AND b.channel='online'),
			(SELECT COALESCE(SUM(b.subtotal_cents),0) FROM bookings b JOIN events e ON e.id=b.event_id
			   WHERE e.organizer_id=$1 AND b.status='confirmed' AND b.channel='pos')
	`, organizerID.String()).Scan(&dash.TotalEvents, &dash.TotalTicketsSold, &dash.OnlineSalesCents, &dash.POSSalesCents)
	if err != nil {
		return domain.OrganizerDashboard{}, err
	}
	totals, err := r.OrganizerTotals(ctx, organizerID)
	if err != nil {
		return domain.OrganizerDashboard{}, err
	}
	balance := totals.Balance()
	dash.GrossRevenueCents = balance.GrossSalesCents
	dash.PlatformFeesCents = balance.PlatformFeesCents
	dash.NetPayableCents = balance.NetEarningsCents
	dash.PendingPayoutRequests = totals.PendingCount
	dash.PendingPayoutCents = balance.PendingPayoutsCents
	dash.ApprovedPayoutsCents = balance.ApprovedPayoutsCents
	dash.AvailableBalanceCents = balance.AvailableCents
	return dash, nil
}

func (r *repo) AdminDashboard(ctx context.Context) (domain.AdminDashboard, error) {
	var dash domain.AdminDashboard
	dash.Currency = domain.CurrencyETB
	err := r.q.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM organizer_profiles),
			(SELECT count(*) FROM events),
			(SELECT count(*) FROM tickets),
			(SELECT COALESCE(SUM(subtotal_cents),0) FROM bookings WHERE status='confirmed' AND channel='online'),
			(SELECT COALESCE(SUM(subtotal_cents),0) FROM bookings WHERE status='confirmed' AND channel='pos'),
			(SELECT COALESCE(SUM(amount_cents) FILTER (WHERE entry_type='sale_gross'),0) FROM ledger_entries),
			(SELECT COALESCE(SUM(amount_cents) FILTER (WHERE entry_type='platform_fee'),0) FROM ledger_entries),
			(SELECT count(*) FROM payout_requests WHERE status='pending'),
			(SELECT count(*) FROM payout_requests WHERE status='approved'),
			(SELECT count(*) FROM payout_requests WHERE status='rejected')
	`).Scan(
		&dash.TotalOrganizers, &dash.TotalEvents, &dash.TotalTicketsSold, &dash.OnlineSalesCents, &dash.POSSalesCents,
		&dash.GrossRevenueCents, &dash.PlatformFeesCents, &dash.PendingPayouts, &dash.ApprovedPayouts, &dash.RejectedPayouts,
	)
	return dash, err
}

func (r *repo) AttendeeStats(ctx context.Context, userID uuid.UUID) (int, int, error) {
	var bookings, tickets int
	err := r.q.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM bookings WHERE attendee_id=$1),
			(SELECT count(*) FROM tickets WHERE attendee_id=$1)
	`, userID.String()).Scan(&bookings, &tickets)
	return bookings, tickets, err
}

func (r *repo) POSStats(ctx context.Context, staffID uuid.UUID) (int, int64, error) {
	var sales int
	var cents int64
	err := r.q.QueryRow(ctx, `
		SELECT count(*), COALESCE(SUM(subtotal_cents),0)
		FROM bookings WHERE pos_account_id=$1 AND status='confirmed'`, staffID.String()).Scan(&sales, &cents)
	return sales, cents, err
}

func (r *repo) ScannerStats(ctx context.Context, staffID uuid.UUID) (int, error) {
	var n int
	err := r.q.QueryRow(ctx, `SELECT count(*) FROM check_ins WHERE scanner_account_id=$1`, staffID.String()).Scan(&n)
	return n, err
}
