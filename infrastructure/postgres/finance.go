package postgres

import (
	"context"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
)

func (r *repo) CreateStaff(ctx context.Context, staff domain.StaffAccount) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO staff_accounts (id, user_id, organizer_id, kind)
		VALUES ($1,$2,$3,$4)`,
		staff.ID.String(), staff.UserID.String(), staff.OrganizerID.String(), staff.Kind)
	return mapErr(err, "staff account not found")
}

func (r *repo) GetStaff(ctx context.Context, id uuid.UUID) (domain.StaffAccount, error) {
	staff, err := scanStaff(r.q.QueryRow(ctx, staffSelect+` WHERE s.id=$1`, id.String()))
	if err != nil {
		return domain.StaffAccount{}, err
	}
	staff.EventIDs, err = r.staffEvents(ctx, staff.ID)
	return staff, err
}

func (r *repo) GetStaffByUserID(ctx context.Context, userID uuid.UUID) (domain.StaffAccount, error) {
	staff, err := scanStaff(r.q.QueryRow(ctx, staffSelect+` WHERE s.user_id=$1`, userID.String()))
	if err != nil {
		return domain.StaffAccount{}, err
	}
	staff.EventIDs, err = r.staffEvents(ctx, staff.ID)
	return staff, err
}

func (r *repo) ListStaff(ctx context.Context, organizerID uuid.UUID) ([]domain.StaffAccount, error) {
	rows, err := r.q.Query(ctx, staffSelect+` WHERE s.organizer_id=$1 ORDER BY s.created_at`, organizerID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.StaffAccount{}
	for rows.Next() {
		item, err := scanStaff(rows)
		if err != nil {
			return nil, err
		}
		item.EventIDs, err = r.staffEvents(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *repo) staffEvents(ctx context.Context, staffID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.q.Query(ctx, `SELECT event_id::text FROM staff_event_assignments WHERE staff_account_id=$1 ORDER BY event_id`, staffID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []uuid.UUID{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, uuid.MustParse(id))
	}
	return ids, rows.Err()
}

func (r *repo) ReplaceStaffEvents(ctx context.Context, staffID uuid.UUID, eventIDs []uuid.UUID) error {
	if _, err := r.q.Exec(ctx, `DELETE FROM staff_event_assignments WHERE staff_account_id=$1`, staffID.String()); err != nil {
		return err
	}
	seen := map[uuid.UUID]struct{}{}
	for _, eventID := range eventIDs {
		if _, ok := seen[eventID]; ok {
			continue
		}
		seen[eventID] = struct{}{}
		if _, err := r.q.Exec(ctx, `INSERT INTO staff_event_assignments (staff_account_id, event_id) VALUES ($1,$2)`, staffID.String(), eventID.String()); err != nil {
			return err
		}
	}
	return nil
}

func (r *repo) StaffAssigned(ctx context.Context, staffID, eventID uuid.UUID) (bool, error) {
	var exists bool
	err := r.q.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM staff_event_assignments WHERE staff_account_id=$1 AND event_id=$2
		)`, staffID.String(), eventID.String()).Scan(&exists)
	return exists, err
}

const staffSelect = `
	SELECT s.id::text, s.user_id::text, s.organizer_id::text, s.kind, u.email, u.full_name, s.created_at
	FROM staff_accounts s
	JOIN users u ON u.id = s.user_id`

func scanStaff(row pgx.Row) (domain.StaffAccount, error) {
	var s domain.StaffAccount
	var id, userID, org string
	err := row.Scan(&id, &userID, &org, &s.Kind, &s.Email, &s.FullName, &s.CreatedAt)
	if err != nil {
		return domain.StaffAccount{}, mapErr(err, "staff account not found")
	}
	s.ID = uuid.MustParse(id)
	s.UserID = uuid.MustParse(userID)
	s.OrganizerID = uuid.MustParse(org)
	s.EventIDs = []uuid.UUID{}
	return s, nil
}

func (r *repo) GetSettings(ctx context.Context) (domain.Settings, error) {
	var s domain.Settings
	err := r.q.QueryRow(ctx, `SELECT fee_bps, currency FROM platform_settings WHERE id=1`).Scan(&s.FeeBps, &s.Currency)
	s.Currency = strings.TrimSpace(s.Currency)
	return s, mapErr(err, "settings not found")
}

func (r *repo) UpdateFee(ctx context.Context, feeBps int) error {
	tag, err := r.q.Exec(ctx, `UPDATE platform_settings SET fee_bps=$1, updated_at=now() WHERE id=1`, feeBps)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrNotFound, "settings not found")
	}
	return nil
}

func (r *repo) AddLedger(ctx context.Context, entry domain.LedgerEntry) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO ledger_entries (id, organizer_id, booking_id, payout_request_id, entry_type, direction, amount_cents)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		entry.ID.String(), entry.OrganizerID.String(), uuidPtr(entry.BookingID), uuidPtr(entry.PayoutRequestID),
		entry.EntryType, entry.Direction, entry.AmountCents)
	return mapErr(err, "ledger entry not found")
}

func (r *repo) ListLedger(ctx context.Context, organizerID uuid.UUID, page shared.Page) ([]domain.LedgerLine, int, error) {
	return r.listLedger(ctx, `WHERE organizer_id=$1`, []any{organizerID.String()}, page)
}

func (r *repo) ListAllLedger(ctx context.Context, page shared.Page) ([]domain.LedgerLine, int, error) {
	return r.listLedger(ctx, ``, nil, page)
}

func (r *repo) listLedger(ctx context.Context, where string, args []any, page shared.Page) ([]domain.LedgerLine, int, error) {
	var total int
	if err := r.q.QueryRow(ctx, `SELECT count(*) FROM ledger_entries `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := `
		SELECT id::text, organizer_id::text, entry_type, direction, amount_cents, booking_id::text, payout_request_id::text, created_at
		FROM ledger_entries ` + where + ` ORDER BY created_at DESC LIMIT $` + strconv.Itoa(len(args)+1) + ` OFFSET $` + strconv.Itoa(len(args)+2)
	rows, err := r.q.Query(ctx, query, append(args, page.Size, page.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.LedgerLine{}
	for rows.Next() {
		var line domain.LedgerLine
		var id, organizer string
		var booking, payout *string
		if err := rows.Scan(&id, &organizer, &line.EntryType, &line.Direction, &line.AmountCents, &booking, &payout, &line.CreatedAt); err != nil {
			return nil, 0, err
		}
		line.ID = uuid.MustParse(id)
		line.OrganizerID = uuid.MustParse(organizer)
		line.BookingID = parseUUIDPtr(booking)
		line.PayoutRequestID = parseUUIDPtr(payout)
		line.Currency = domain.CurrencyETB
		out = append(out, line)
	}
	return out, total, rows.Err()
}

func (r *repo) ListOrganizerBalances(ctx context.Context, page shared.Page) ([]domain.OrganizerBalance, int, error) {
	var total int
	if err := r.q.QueryRow(ctx, `SELECT count(*) FROM organizer_profiles`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.q.Query(ctx, `
		SELECT p.id::text, p.display_name, p.status,
			COALESCE(l.gross, 0), COALESCE(l.fee, 0), COALESCE(l.payout, 0), COALESCE(pend.amount, 0)
		FROM organizer_profiles p
		LEFT JOIN (
			SELECT organizer_id,
				SUM(amount_cents) FILTER (WHERE entry_type='sale_gross' AND direction='credit') AS gross,
				SUM(amount_cents) FILTER (WHERE entry_type='platform_fee' AND direction='debit') AS fee,
				SUM(amount_cents) FILTER (WHERE entry_type='payout' AND direction='debit') AS payout
			FROM ledger_entries
			GROUP BY organizer_id
		) l ON l.organizer_id = p.id
		LEFT JOIN (
			SELECT organizer_id, SUM(amount_cents) AS amount
			FROM payout_requests
			WHERE status='pending'
			GROUP BY organizer_id
		) pend ON pend.organizer_id = p.id
		ORDER BY p.display_name, p.id
		LIMIT $1 OFFSET $2`, page.Size, page.Offset())
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.OrganizerBalance{}
	for rows.Next() {
		var item domain.OrganizerBalance
		var id string
		var totals domain.MoneyTotals
		if err := rows.Scan(&id, &item.DisplayName, &item.Status, &totals.GrossCents, &totals.FeeCents, &totals.PayoutCents, &totals.PendingCents); err != nil {
			return nil, 0, err
		}
		item.OrganizerID = uuid.MustParse(id)
		item.Balance = totals.Balance()
		out = append(out, item)
	}
	return out, total, rows.Err()
}

func (r *repo) OrganizerTotals(ctx context.Context, organizerID uuid.UUID) (domain.MoneyTotals, error) {
	var totals domain.MoneyTotals
	err := r.q.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(amount_cents) FILTER (WHERE entry_type='sale_gross' AND direction='credit'), 0),
			COALESCE(SUM(amount_cents) FILTER (WHERE entry_type='platform_fee' AND direction='debit'), 0),
			COALESCE(SUM(amount_cents) FILTER (WHERE entry_type='payout' AND direction='debit'), 0)
		FROM ledger_entries WHERE organizer_id=$1`, organizerID.String()).Scan(&totals.GrossCents, &totals.FeeCents, &totals.PayoutCents)
	if err != nil {
		return domain.MoneyTotals{}, err
	}
	err = r.q.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount_cents), 0), COUNT(*)
		FROM payout_requests WHERE organizer_id=$1 AND status='pending'`, organizerID.String()).Scan(&totals.PendingCents, &totals.PendingCount)
	return totals, err
}

func (r *repo) CountLedgerForBooking(ctx context.Context, bookingID uuid.UUID) (int, error) {
	var n int
	err := r.q.QueryRow(ctx, `SELECT count(*) FROM ledger_entries WHERE booking_id=$1`, bookingID.String()).Scan(&n)
	return n, err
}

func (r *repo) CreatePayoutAccount(ctx context.Context, account domain.PayoutAccount) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO payout_accounts (id, organizer_id, label, account_name, account_number, bank_name)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		account.ID.String(), account.OrganizerID.String(), account.Label, account.AccountName, account.AccountNumber, account.BankName)
	return err
}

func (r *repo) ListPayoutAccounts(ctx context.Context, organizerID uuid.UUID) ([]domain.PayoutAccount, error) {
	rows, err := r.q.Query(ctx, payoutAccountSelect+` WHERE organizer_id=$1 ORDER BY created_at`, organizerID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectPayoutAccounts(rows)
}

func (r *repo) GetPayoutAccount(ctx context.Context, id uuid.UUID) (domain.PayoutAccount, error) {
	return scanPayoutAccount(r.q.QueryRow(ctx, payoutAccountSelect+` WHERE id=$1`, id.String()))
}

const payoutAccountSelect = `
	SELECT id::text, organizer_id::text, label, account_name, account_number, bank_name, created_at
	FROM payout_accounts`

func collectPayoutAccounts(rows pgx.Rows) ([]domain.PayoutAccount, error) {
	out := []domain.PayoutAccount{}
	for rows.Next() {
		item, err := scanPayoutAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func scanPayoutAccount(row pgx.Row) (domain.PayoutAccount, error) {
	var a domain.PayoutAccount
	var id, org string
	err := row.Scan(&id, &org, &a.Label, &a.AccountName, &a.AccountNumber, &a.BankName, &a.CreatedAt)
	if err != nil {
		return domain.PayoutAccount{}, mapErr(err, "payout account not found")
	}
	a.ID = uuid.MustParse(id)
	a.OrganizerID = uuid.MustParse(org)
	return a, nil
}

func (r *repo) CreatePayout(ctx context.Context, request domain.PayoutRequest) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO payout_requests (id, organizer_id, payout_account_id, amount_cents, status)
		VALUES ($1,$2,$3,$4,$5)`,
		request.ID.String(), request.OrganizerID.String(), request.PayoutAccountID.String(), request.AmountCents, request.Status)
	return err
}

func (r *repo) GetPayout(ctx context.Context, id uuid.UUID) (domain.PayoutRequest, error) {
	return scanPayout(r.q.QueryRow(ctx, payoutSelect+` WHERE id=$1`, id.String()))
}

func (r *repo) LockPayout(ctx context.Context, id uuid.UUID) (domain.PayoutRequest, error) {
	return scanPayout(r.q.QueryRow(ctx, payoutSelect+` WHERE id=$1 FOR UPDATE`, id.String()))
}

func (r *repo) ListPayouts(ctx context.Context, organizerID *uuid.UUID, page shared.Page) ([]domain.PayoutRequest, int, error) {
	where := ""
	args := []any{}
	if organizerID != nil {
		where = ` WHERE organizer_id=$1`
		args = append(args, organizerID.String())
	}
	var total int
	if err := r.q.QueryRow(ctx, `SELECT count(*) FROM payout_requests`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, page.Size, page.Offset())
	query := payoutSelect + where + ` ORDER BY requested_at DESC LIMIT $` + strconv.Itoa(len(args)-1) + ` OFFSET $` + strconv.Itoa(len(args))
	rows, err := r.q.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.PayoutRequest{}
	for rows.Next() {
		item, err := scanPayout(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	return out, total, rows.Err()
}

func (r *repo) SetPayoutStatus(ctx context.Context, id uuid.UUID, status string, reviewer uuid.UUID, note string) error {
	tag, err := r.q.Exec(ctx, `
		UPDATE payout_requests
		SET status=$2, reviewed_by=$3, admin_note=$4, reviewed_at=now()
		WHERE id=$1 AND status='pending'`, id.String(), status, reviewer.String(), note)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrConflict, "payout request is no longer pending")
	}
	return nil
}

const payoutSelect = `
	SELECT id::text, organizer_id::text, payout_account_id::text, amount_cents, status,
	       COALESCE(admin_note, ''), reviewed_by::text, requested_at, reviewed_at
	FROM payout_requests`

func scanPayout(row pgx.Row) (domain.PayoutRequest, error) {
	var p domain.PayoutRequest
	var id, org, account string
	var reviewer *string
	err := row.Scan(&id, &org, &account, &p.AmountCents, &p.Status, &p.AdminNote, &reviewer, &p.RequestedAt, &p.ReviewedAt)
	if err != nil {
		return domain.PayoutRequest{}, mapErr(err, "payout request not found")
	}
	p.ID = uuid.MustParse(id)
	p.OrganizerID = uuid.MustParse(org)
	p.PayoutAccountID = uuid.MustParse(account)
	p.ReviewedBy = parseUUIDPtr(reviewer)
	return p, nil
}
