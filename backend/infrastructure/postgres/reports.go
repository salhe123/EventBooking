package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
)

func (r *repo) OrganizerDashboard(ctx context.Context, organizerID uuid.UUID) (domain.OrganizerDashboard, error) {
	var dash domain.OrganizerDashboard
	dash.Currency = domain.CurrencyETB
	var events int64
	if err := r.orm(ctx).Model(&eventRecord{}).Where("organizer_id = ?", organizerID).Count(&events).Error; err != nil {
		return domain.OrganizerDashboard{}, err
	}
	var tickets int64
	if err := r.orm(ctx).Table("tickets AS t").Joins("JOIN events e ON e.id = t.event_id").Where("e.organizer_id = ? AND t.status <> ?", organizerID, domain.TicketCancelled).Count(&tickets).Error; err != nil {
		return domain.OrganizerDashboard{}, err
	}
	online, err := r.channelSales(ctx, organizerID, domain.ChannelOnline)
	if err != nil {
		return domain.OrganizerDashboard{}, err
	}
	pos, err := r.channelSales(ctx, organizerID, domain.ChannelPOS)
	if err != nil {
		return domain.OrganizerDashboard{}, err
	}
	totals, err := r.OrganizerTotals(ctx, organizerID)
	if err != nil {
		return domain.OrganizerDashboard{}, err
	}
	balance := totals.Balance()
	dash.TotalEvents = int(events)
	dash.TotalTicketsSold = int(tickets)
	dash.OnlineSalesCents = online
	dash.POSSalesCents = pos
	dash.GrossRevenueCents = balance.GrossSalesCents
	dash.PlatformFeesCents = balance.PlatformFeesCents
	dash.NetPayableCents = balance.NetEarningsCents
	dash.PendingPayoutRequests = totals.PendingCount
	dash.PendingPayoutCents = balance.PendingPayoutsCents
	dash.ApprovedPayoutsCents = balance.ApprovedPayoutsCents
	dash.AvailableBalanceCents = balance.AvailableCents
	return dash, nil
}

func (r *repo) channelSales(ctx context.Context, organizerID uuid.UUID, channel string) (int64, error) {
	var row struct {
		Cents int64
	}
	err := r.orm(ctx).Table("bookings AS b").
		Joins("JOIN events e ON e.id = b.event_id").
		Where("e.organizer_id = ? AND b.status = ? AND b.channel = ?", organizerID, domain.BookingConfirmed, channel).
		Select("COALESCE(SUM(b.subtotal_cents), 0) AS cents").
		Scan(&row).Error
	return row.Cents, err
}

func (r *repo) AdminDashboard(ctx context.Context) (domain.AdminDashboard, error) {
	var dash domain.AdminDashboard
	dash.Currency = domain.CurrencyETB
	organizers, err := r.countModel(ctx, &organizerRecord{}, "")
	if err != nil {
		return domain.AdminDashboard{}, err
	}
	events, err := r.countModel(ctx, &eventRecord{}, "")
	if err != nil {
		return domain.AdminDashboard{}, err
	}
	tickets, err := r.countWhere(ctx, &ticketRecord{}, "status <> ?", domain.TicketCancelled)
	if err != nil {
		return domain.AdminDashboard{}, err
	}
	online, err := r.allChannelSales(ctx, domain.ChannelOnline)
	if err != nil {
		return domain.AdminDashboard{}, err
	}
	pos, err := r.allChannelSales(ctx, domain.ChannelPOS)
	if err != nil {
		return domain.AdminDashboard{}, err
	}
	var money struct {
		Gross int64
		Fee   int64
	}
	err = r.orm(ctx).Model(&ledgerRecord{}).
		Select(`COALESCE(SUM(amount_cents) FILTER (WHERE entry_type = 'sale_gross'), 0)
				- COALESCE(SUM(amount_cents) FILTER (WHERE entry_type = 'sale_refund'), 0) AS gross,
			COALESCE(SUM(amount_cents) FILTER (WHERE entry_type = 'platform_fee'), 0)
				- COALESCE(SUM(amount_cents) FILTER (WHERE entry_type = 'fee_refund'), 0) AS fee`).
		Scan(&money).Error
	if err != nil {
		return domain.AdminDashboard{}, err
	}
	pending, err := r.countWhere(ctx, &payoutRecord{}, "status = ?", domain.PayoutPending)
	if err != nil {
		return domain.AdminDashboard{}, err
	}
	approved, err := r.countWhere(ctx, &payoutRecord{}, "status = ?", domain.PayoutApproved)
	if err != nil {
		return domain.AdminDashboard{}, err
	}
	rejected, err := r.countWhere(ctx, &payoutRecord{}, "status = ?", domain.PayoutRejected)
	if err != nil {
		return domain.AdminDashboard{}, err
	}
	dash.TotalOrganizers = organizers
	dash.TotalEvents = events
	dash.TotalTicketsSold = tickets
	dash.OnlineSalesCents = online
	dash.POSSalesCents = pos
	dash.GrossRevenueCents = money.Gross
	dash.PlatformFeesCents = money.Fee
	dash.PendingPayouts = pending
	dash.ApprovedPayouts = approved
	dash.RejectedPayouts = rejected
	return dash, nil
}

func (r *repo) allChannelSales(ctx context.Context, channel string) (int64, error) {
	var row struct {
		Cents int64
	}
	err := r.orm(ctx).Model(&bookingRecord{}).
		Where("status = ? AND channel = ?", domain.BookingConfirmed, channel).
		Select("COALESCE(SUM(subtotal_cents), 0) AS cents").
		Scan(&row).Error
	return row.Cents, err
}

func (r *repo) countModel(ctx context.Context, model any, _ string) (int, error) {
	var count int64
	err := r.orm(ctx).Model(model).Count(&count).Error
	return int(count), err
}

func (r *repo) countWhere(ctx context.Context, model any, query string, arg any) (int, error) {
	var count int64
	err := r.orm(ctx).Model(model).Where(query, arg).Count(&count).Error
	return int(count), err
}

func (r *repo) AttendeeStats(ctx context.Context, userID uuid.UUID) (int, int, error) {
	bookings, err := r.countWhere(ctx, &bookingRecord{}, "attendee_id = ?", userID)
	if err != nil {
		return 0, 0, err
	}
	tickets, err := r.countWhere(ctx, &ticketRecord{}, "attendee_id = ?", userID)
	return bookings, tickets, err
}

func (r *repo) POSStats(ctx context.Context, staffID uuid.UUID) (int, int64, error) {
	var result struct {
		Sales int64
		Cents int64
	}
	err := r.orm(ctx).Model(&bookingRecord{}).
		Select("COUNT(*) AS sales, COALESCE(SUM(subtotal_cents), 0) AS cents").
		Where("pos_account_id = ? AND status = ?", staffID, domain.BookingConfirmed).
		Scan(&result).Error
	return int(result.Sales), result.Cents, err
}

func (r *repo) ScannerStats(ctx context.Context, staffID uuid.UUID) (int, error) {
	return r.countWhere(ctx, &checkInRecord{}, "scanner_account_id = ?", staffID)
}
