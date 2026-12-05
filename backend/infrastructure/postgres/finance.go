package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repo) CreateStaff(ctx context.Context, staff domain.StaffAccount) error {
	row := staffRecord{ID: staff.ID, UserID: staff.UserID, OrganizerID: staff.OrganizerID, Kind: staff.Kind}
	return mapErr(r.orm(ctx).Create(&row).Error, "staff account not found")
}

func (r *repo) GetStaff(ctx context.Context, id uuid.UUID) (domain.StaffAccount, error) {
	return r.oneStaff(ctx, r.staffQuery(ctx).Where("s.id = ?", id))
}

func (r *repo) GetStaffByUserID(ctx context.Context, userID uuid.UUID) (domain.StaffAccount, error) {
	return r.oneStaff(ctx, r.staffQuery(ctx).Where("s.user_id = ?", userID))
}

func (r *repo) ListStaff(ctx context.Context, organizerID uuid.UUID) ([]domain.StaffAccount, error) {
	var rows []staffView
	err := r.staffQuery(ctx).Where("s.organizer_id = ?", organizerID).Order("s.created_at").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.StaffAccount, 0, len(rows))
	for _, row := range rows {
		account, err := r.withEvents(ctx, row.domain())
		if err != nil {
			return nil, err
		}
		out = append(out, account)
	}
	return out, nil
}

func (r *repo) oneStaff(ctx context.Context, q *gorm.DB) (domain.StaffAccount, error) {
	var row staffView
	if err := q.Take(&row).Error; err != nil {
		return domain.StaffAccount{}, mapErr(err, "staff account not found")
	}
	return r.withEvents(ctx, row.domain())
}

func (r *repo) withEvents(ctx context.Context, account domain.StaffAccount) (domain.StaffAccount, error) {
	ids, err := r.staffEvents(ctx, account.ID)
	if err != nil {
		return domain.StaffAccount{}, err
	}
	account.EventIDs = ids
	return account, nil
}

func (r *repo) staffEvents(ctx context.Context, staffID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.orm(ctx).Model(&assignmentRecord{}).Where("staff_account_id = ?", staffID).Order("event_id").Pluck("event_id", &ids).Error
	if err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []uuid.UUID{}
	}
	return ids, nil
}

func (r *repo) ReplaceStaffEvents(ctx context.Context, staffID uuid.UUID, eventIDs []uuid.UUID) error {
	if err := r.orm(ctx).Where("staff_account_id = ?", staffID).Delete(&assignmentRecord{}).Error; err != nil {
		return err
	}
	seen := map[uuid.UUID]struct{}{}
	for _, eventID := range eventIDs {
		if _, ok := seen[eventID]; ok {
			continue
		}
		seen[eventID] = struct{}{}
		row := assignmentRecord{StaffAccountID: staffID, EventID: eventID}
		if err := r.orm(ctx).Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *repo) StaffAssigned(ctx context.Context, staffID, eventID uuid.UUID) (bool, error) {
	var count int64
	err := r.orm(ctx).Model(&assignmentRecord{}).Where("staff_account_id = ? AND event_id = ?", staffID, eventID).Count(&count).Error
	return count > 0, err
}

type staffView struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	OrganizerID uuid.UUID
	Kind        string
	CreatedAt   time.Time
	Email       string
	FullName    string
}

func (row staffView) domain() domain.StaffAccount {
	return domain.StaffAccount{
		ID: row.ID, UserID: row.UserID, OrganizerID: row.OrganizerID, Kind: row.Kind,
		Email: row.Email, FullName: row.FullName, CreatedAt: row.CreatedAt, EventIDs: []uuid.UUID{},
	}
}

func (r *repo) staffQuery(ctx context.Context) *gorm.DB {
	return r.orm(ctx).Table("staff_accounts AS s").
		Select("s.id, s.user_id, s.organizer_id, s.kind, s.created_at, u.email, u.full_name").
		Joins("JOIN users u ON u.id = s.user_id")
}

func (r *repo) GetSettings(ctx context.Context) (domain.Settings, error) {
	var row settingsRecord
	err := r.orm(ctx).First(&row, "id = ?", 1).Error
	if err != nil {
		return domain.Settings{}, mapErr(err, "settings not found")
	}
	return domain.Settings{FeeBps: row.FeeBps, Currency: trimCurrency(row.Currency)}, nil
}

func (r *repo) UpdateFee(ctx context.Context, feeBps int) error {
	res := r.orm(ctx).Model(&settingsRecord{}).Where("id = ?", 1).Updates(map[string]any{
		"fee_bps": feeBps, "updated_at": time.Now(),
	})
	return missing(res, "settings not found")
}

func (r *repo) AddLedger(ctx context.Context, entry domain.LedgerEntry) error {
	row := ledgerRecord{
		ID: entry.ID, OrganizerID: entry.OrganizerID, BookingID: entry.BookingID,
		PayoutRequestID: entry.PayoutRequestID, EntryType: entry.EntryType,
		Direction: entry.Direction, AmountCents: entry.AmountCents,
	}
	return mapErr(r.orm(ctx).Create(&row).Error, "ledger entry not found")
}

func (r *repo) ListLedger(ctx context.Context, organizerID uuid.UUID, page shared.Page) ([]domain.LedgerLine, int, error) {
	return r.listLedger(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("organizer_id = ?", organizerID)
	}, page)
}

func (r *repo) ListAllLedger(ctx context.Context, page shared.Page) ([]domain.LedgerLine, int, error) {
	return r.listLedger(ctx, func(q *gorm.DB) *gorm.DB { return q }, page)
}

func (r *repo) listLedger(ctx context.Context, scope func(*gorm.DB) *gorm.DB, page shared.Page) ([]domain.LedgerLine, int, error) {
	var total int64
	if err := scope(r.orm(ctx).Model(&ledgerRecord{})).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []ledgerRecord
	err := scope(r.orm(ctx).Model(&ledgerRecord{})).Order("created_at DESC").Limit(page.Size).Offset(page.Offset()).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.LedgerLine, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.line())
	}
	return out, int(total), nil
}

func (r *repo) ListOrganizerBalances(ctx context.Context, page shared.Page) ([]domain.OrganizerBalance, int, error) {
	var total int64
	if err := r.orm(ctx).Model(&organizerRecord{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []organizerRecord
	err := r.orm(ctx).Order("display_name, id").Limit(page.Size).Offset(page.Offset()).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.OrganizerBalance, 0, len(rows))
	for _, row := range rows {
		totals, err := r.OrganizerTotals(ctx, row.ID)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, domain.OrganizerBalance{
			OrganizerID: row.ID, DisplayName: row.DisplayName, Status: row.Status, Balance: totals.Balance(),
		})
	}
	return out, int(total), nil
}

func (r *repo) OrganizerTotals(ctx context.Context, organizerID uuid.UUID) (domain.MoneyTotals, error) {
	var totals domain.MoneyTotals
	err := r.orm(ctx).Model(&ledgerRecord{}).
		Select(`COALESCE(SUM(amount_cents) FILTER (WHERE entry_type = 'sale_gross' AND direction = 'credit'), 0)
				- COALESCE(SUM(amount_cents) FILTER (WHERE entry_type = 'sale_refund' AND direction = 'debit'), 0) AS gross_cents,
			COALESCE(SUM(amount_cents) FILTER (WHERE entry_type = 'platform_fee' AND direction = 'debit'), 0)
				- COALESCE(SUM(amount_cents) FILTER (WHERE entry_type = 'fee_refund' AND direction = 'credit'), 0) AS fee_cents,
			COALESCE(SUM(amount_cents) FILTER (WHERE entry_type = 'payout' AND direction = 'debit'), 0) AS payout_cents`).
		Where("organizer_id = ?", organizerID).
		Scan(&totals).Error
	if err != nil {
		return domain.MoneyTotals{}, err
	}
	var pending struct {
		PendingCents int64
		PendingCount int64
	}
	err = r.orm(ctx).Model(&payoutRecord{}).
		Select("COALESCE(SUM(amount_cents), 0) AS pending_cents, COUNT(*) AS pending_count").
		Where("organizer_id = ? AND status = ?", organizerID, domain.PayoutPending).
		Scan(&pending).Error
	if err != nil {
		return domain.MoneyTotals{}, err
	}
	totals.PendingCents = pending.PendingCents
	totals.PendingCount = int(pending.PendingCount)
	return totals, nil
}

func (r *repo) CountLedgerForBooking(ctx context.Context, bookingID uuid.UUID) (int, error) {
	var count int64
	err := r.orm(ctx).Model(&ledgerRecord{}).Where("booking_id = ?", bookingID).Count(&count).Error
	return int(count), err
}

func (r *repo) CreatePayoutAccount(ctx context.Context, account domain.PayoutAccount) error {
	row := payoutAccountRecord{
		ID: account.ID, OrganizerID: account.OrganizerID, Label: account.Label,
		AccountName: account.AccountName, AccountNumber: account.AccountNumber, BankName: account.BankName,
	}
	return r.orm(ctx).Create(&row).Error
}

func (r *repo) ListPayoutAccounts(ctx context.Context, organizerID uuid.UUID) ([]domain.PayoutAccount, error) {
	var rows []payoutAccountRecord
	err := r.orm(ctx).Where("organizer_id = ?", organizerID).Order("created_at").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.PayoutAccount, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain())
	}
	return out, nil
}

func (r *repo) GetPayoutAccount(ctx context.Context, id uuid.UUID) (domain.PayoutAccount, error) {
	var row payoutAccountRecord
	err := r.orm(ctx).First(&row, "id = ?", id).Error
	if err != nil {
		return domain.PayoutAccount{}, mapErr(err, "payout account not found")
	}
	return row.domain(), nil
}

func (r *repo) CreatePayout(ctx context.Context, request domain.PayoutRequest) error {
	requestedAt := request.RequestedAt
	if requestedAt.IsZero() {
		requestedAt = time.Now()
	}
	row := payoutRecord{
		ID: request.ID, OrganizerID: request.OrganizerID, PayoutAccountID: request.PayoutAccountID,
		AmountCents: request.AmountCents, Status: request.Status, RequestedAt: requestedAt,
	}
	return r.orm(ctx).Create(&row).Error
}

func (r *repo) GetPayout(ctx context.Context, id uuid.UUID) (domain.PayoutRequest, error) {
	return r.findPayout(ctx, id, false)
}

func (r *repo) LockPayout(ctx context.Context, id uuid.UUID) (domain.PayoutRequest, error) {
	return r.findPayout(ctx, id, true)
}

func (r *repo) findPayout(ctx context.Context, id uuid.UUID, lock bool) (domain.PayoutRequest, error) {
	q := r.orm(ctx)
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var row payoutRecord
	if err := q.First(&row, "id = ?", id).Error; err != nil {
		return domain.PayoutRequest{}, mapErr(err, "payout request not found")
	}
	return row.domain(), nil
}

func (r *repo) ListPayouts(ctx context.Context, organizerID *uuid.UUID, page shared.Page) ([]domain.PayoutRequest, int, error) {
	scope := func(q *gorm.DB) *gorm.DB {
		if organizerID != nil {
			return q.Where("organizer_id = ?", *organizerID)
		}
		return q
	}
	var total int64
	if err := scope(r.orm(ctx).Model(&payoutRecord{})).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []payoutRecord
	err := scope(r.orm(ctx).Model(&payoutRecord{})).Order("requested_at DESC").Limit(page.Size).Offset(page.Offset()).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.PayoutRequest, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain())
	}
	return out, int(total), nil
}

func (r *repo) SetPayoutStatus(ctx context.Context, id uuid.UUID, status string, reviewer uuid.UUID, note string) error {
	now := time.Now()
	res := r.orm(ctx).Model(&payoutRecord{}).Where("id = ?", id).Updates(map[string]any{
		"status": status, "reviewed_by": reviewer, "admin_note": note, "reviewed_at": now,
	})
	return missing(res, "payout request not found")
}

func trimCurrency(value string) string {
	return strings.TrimSpace(value)
}
