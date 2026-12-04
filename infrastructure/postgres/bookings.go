package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
)

func (r *repo) CreateBooking(ctx context.Context, booking domain.Booking, items []domain.BookingItem) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO bookings (
			id, reference, event_id, attendee_id, channel, pos_account_id, status,
			currency, subtotal_cents, fee_cents, total_cents
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		booking.ID.String(), booking.Reference, booking.EventID.String(), uuidPtr(booking.AttendeeID),
		booking.Channel, uuidPtr(booking.POSAccountID), booking.Status, booking.Currency,
		booking.SubtotalCents, booking.FeeCents, booking.TotalCents)
	if err != nil {
		return mapErr(err, "booking not found")
	}
	for _, item := range items {
		_, err := r.q.Exec(ctx, `
			INSERT INTO booking_items (id, booking_id, ticket_type_id, quantity, unit_price_cents, line_total_cents)
			VALUES ($1,$2,$3,$4,$5,$6)`,
			item.ID.String(), booking.ID.String(), item.TicketTypeID.String(), item.Quantity, item.UnitPriceCents, item.LineTotalCents)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *repo) GetBooking(ctx context.Context, id uuid.UUID) (domain.Booking, []domain.BookingItem, error) {
	booking, err := scanBooking(r.q.QueryRow(ctx, bookingSelect+` WHERE id=$1`, id.String()))
	if err != nil {
		return domain.Booking{}, nil, err
	}
	items, err := r.listItems(ctx, id)
	return booking, items, err
}

func (r *repo) listItems(ctx context.Context, bookingID uuid.UUID) ([]domain.BookingItem, error) {
	rows, err := r.q.Query(ctx, `
		SELECT id::text, booking_id::text, ticket_type_id::text, quantity, unit_price_cents, line_total_cents
		FROM booking_items WHERE booking_id=$1 ORDER BY id`, bookingID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.BookingItem{}
	for rows.Next() {
		var item domain.BookingItem
		var id, booking, ticket string
		if err := rows.Scan(&id, &booking, &ticket, &item.Quantity, &item.UnitPriceCents, &item.LineTotalCents); err != nil {
			return nil, err
		}
		item.ID = uuid.MustParse(id)
		item.BookingID = uuid.MustParse(booking)
		item.TicketTypeID = uuid.MustParse(ticket)
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *repo) ListBookings(ctx context.Context, actor domain.Actor, page shared.Page) ([]domain.Booking, int, error) {
	where, args := bookingScope(actor)
	var total int
	if err := r.q.QueryRow(ctx, `SELECT count(*) FROM bookings b `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, page.Size, page.Offset())
	query := bookingSelectAliased + ` ` + where + ` ORDER BY b.created_at DESC LIMIT $` + itoa(len(args)-1) + ` OFFSET $` + itoa(len(args))
	rows, err := r.q.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.Booking{}
	for rows.Next() {
		item, err := scanBooking(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	return out, total, rows.Err()
}

func bookingScope(actor domain.Actor) (string, []any) {
	switch actor.Role {
	case domain.RoleAdmin:
		return "", nil
	case domain.RoleOrganizer:
		if actor.OrganizerID == nil {
			return `WHERE false`, nil
		}
		return `WHERE b.event_id IN (SELECT id FROM events WHERE organizer_id=$1)`, []any{actor.OrganizerID.String()}
	case domain.RolePOS:
		if actor.StaffID == nil {
			return `WHERE false`, nil
		}
		return `WHERE b.pos_account_id=$1`, []any{actor.StaffID.String()}
	default:
		return `WHERE b.attendee_id=$1`, []any{actor.UserID.String()}
	}
}

func (r *repo) SetBookingStatus(ctx context.Context, id uuid.UUID, status string) error {
	tag, err := r.q.Exec(ctx, `UPDATE bookings SET status=$2, updated_at=now() WHERE id=$1`, id.String(), status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrNotFound, "booking not found")
	}
	return nil
}

const bookingSelect = `
	SELECT id::text, reference, event_id::text, attendee_id::text, channel, pos_account_id::text,
	       status, currency, subtotal_cents, fee_cents, total_cents, created_at
	FROM bookings`

const bookingSelectAliased = `
	SELECT b.id::text, b.reference, b.event_id::text, b.attendee_id::text, b.channel, b.pos_account_id::text,
	       b.status, b.currency, b.subtotal_cents, b.fee_cents, b.total_cents, b.created_at
	FROM bookings b`

func scanBooking(row pgx.Row) (domain.Booking, error) {
	var b domain.Booking
	var id, eventID string
	var attendee, pos *string
	err := row.Scan(&id, &b.Reference, &eventID, &attendee, &b.Channel, &pos, &b.Status, &b.Currency,
		&b.SubtotalCents, &b.FeeCents, &b.TotalCents, &b.CreatedAt)
	if err != nil {
		return domain.Booking{}, mapErr(err, "booking not found")
	}
	b.ID = uuid.MustParse(id)
	b.EventID = uuid.MustParse(eventID)
	b.AttendeeID = parseUUIDPtr(attendee)
	b.POSAccountID = parseUUIDPtr(pos)
	return b, nil
}

func (r *repo) CreatePayment(ctx context.Context, payment domain.Payment) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO payments (id, booking_id, method, amount_cents, status, failure_reason)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		payment.ID.String(), payment.BookingID.String(), payment.Method, payment.AmountCents, payment.Status, nullString(payment.FailureReason))
	return mapErr(err, "payment not found")
}

func (r *repo) GetPayment(ctx context.Context, id uuid.UUID) (domain.Payment, error) {
	return scanPayment(r.q.QueryRow(ctx, paymentSelect+` WHERE id=$1`, id.String()))
}

func (r *repo) GetPaymentByBooking(ctx context.Context, bookingID uuid.UUID) (domain.Payment, error) {
	return scanPayment(r.q.QueryRow(ctx, paymentSelect+` WHERE booking_id=$1`, bookingID.String()))
}

func (r *repo) LockPayment(ctx context.Context, id uuid.UUID) (domain.Payment, error) {
	return scanPayment(r.q.QueryRow(ctx, paymentSelect+` WHERE id=$1 FOR UPDATE`, id.String()))
}

func (r *repo) SetPaymentStatus(ctx context.Context, id uuid.UUID, status, reason string) error {
	tag, err := r.q.Exec(ctx, `
		UPDATE payments SET status=$2, failure_reason=$3, updated_at=now() WHERE id=$1`,
		id.String(), status, nullString(reason))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrNotFound, "payment not found")
	}
	return nil
}

const paymentSelect = `
	SELECT id::text, booking_id::text, method, amount_cents, status, failure_reason, created_at
	FROM payments`

func scanPayment(row pgx.Row) (domain.Payment, error) {
	var p domain.Payment
	var id, booking string
	var reason *string
	err := row.Scan(&id, &booking, &p.Method, &p.AmountCents, &p.Status, &reason, &p.CreatedAt)
	if err != nil {
		return domain.Payment{}, mapErr(err, "payment not found")
	}
	p.ID = uuid.MustParse(id)
	p.BookingID = uuid.MustParse(booking)
	if reason != nil {
		p.FailureReason = *reason
	}
	return p, nil
}

func (r *repo) CreateTickets(ctx context.Context, tickets []domain.Ticket) error {
	for _, ticket := range tickets {
		_, err := r.q.Exec(ctx, `
			INSERT INTO tickets (
				id, ticket_number, public_token, booking_id, booking_item_id, event_id, ticket_type_id, attendee_id, status
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			ticket.ID.String(), ticket.TicketNumber, ticket.PublicToken, ticket.BookingID.String(),
			ticket.BookingItemID.String(), ticket.EventID.String(), ticket.TicketTypeID.String(),
			uuidPtr(ticket.AttendeeID), ticket.Status)
		if err != nil {
			return mapErr(err, "ticket not found")
		}
	}
	return nil
}

func (r *repo) ListTickets(ctx context.Context, actor domain.Actor) ([]domain.Ticket, error) {
	where, args := ticketScope(actor)
	rows, err := r.q.Query(ctx, ticketDetailSelect+` `+where+` ORDER BY t.created_at DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectTickets(rows)
}

func (r *repo) ListTicketsByBooking(ctx context.Context, bookingID uuid.UUID) ([]domain.Ticket, error) {
	rows, err := r.q.Query(ctx, ticketDetailSelect+` WHERE t.booking_id=$1 ORDER BY t.ticket_number`, bookingID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectTickets(rows)
}

func (r *repo) GetTicket(ctx context.Context, id uuid.UUID) (domain.Ticket, error) {
	return scanTicket(r.q.QueryRow(ctx, ticketDetailSelect+` WHERE t.id=$1`, id.String()))
}

func (r *repo) LockTicketByIdentifier(ctx context.Context, identifier string) (domain.Ticket, error) {
	return scanTicket(r.q.QueryRow(ctx, ticketDetailSelect+`
		WHERE t.public_token=$1 OR t.ticket_number=$1
		FOR UPDATE OF t`, identifier))
}

func (r *repo) SetTicketStatus(ctx context.Context, id uuid.UUID, status string) error {
	tag, err := r.q.Exec(ctx, `UPDATE tickets SET status=$2 WHERE id=$1`, id.String(), status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrNotFound, "ticket not found")
	}
	return nil
}

func ticketScope(actor domain.Actor) (string, []any) {
	switch actor.Role {
	case domain.RoleAdmin:
		return "", nil
	case domain.RoleOrganizer:
		if actor.OrganizerID == nil {
			return `WHERE false`, nil
		}
		return `WHERE e.organizer_id=$1`, []any{actor.OrganizerID.String()}
	case domain.RolePOS:
		if actor.StaffID == nil {
			return `WHERE false`, nil
		}
		return `WHERE b.pos_account_id=$1`, []any{actor.StaffID.String()}
	case domain.RoleScanner:
		if actor.StaffID == nil {
			return `WHERE false`, nil
		}
		return `WHERE t.event_id IN (SELECT event_id FROM staff_event_assignments WHERE staff_account_id=$1)`, []any{actor.StaffID.String()}
	default:
		return `WHERE t.attendee_id=$1`, []any{actor.UserID.String()}
	}
}

const ticketDetailSelect = `
	SELECT t.id::text, t.ticket_number, t.public_token, t.booking_id::text, t.booking_item_id::text,
	       t.event_id::text, t.ticket_type_id::text, t.attendee_id::text, t.status, t.created_at,
	       e.title, e.venue, e.starts_at, e.ends_at, tt.name, b.reference, b.status
	FROM tickets t
	JOIN events e ON e.id = t.event_id
	JOIN ticket_types tt ON tt.id = t.ticket_type_id
	JOIN bookings b ON b.id = t.booking_id`

func collectTickets(rows pgx.Rows) ([]domain.Ticket, error) {
	out := []domain.Ticket{}
	for rows.Next() {
		item, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func scanTicket(row pgx.Row) (domain.Ticket, error) {
	var t domain.Ticket
	var id, booking, item, eventID, typeID string
	var attendee *string
	err := row.Scan(&id, &t.TicketNumber, &t.PublicToken, &booking, &item, &eventID, &typeID, &attendee, &t.Status, &t.CreatedAt,
		&t.EventTitle, &t.Venue, &t.StartsAt, &t.EndsAt, &t.TicketTypeName, &t.BookingReference, &t.BookingStatus)
	if err != nil {
		return domain.Ticket{}, mapErr(err, "ticket not found")
	}
	t.ID = uuid.MustParse(id)
	t.BookingID = uuid.MustParse(booking)
	t.BookingItemID = uuid.MustParse(item)
	t.EventID = uuid.MustParse(eventID)
	t.TicketTypeID = uuid.MustParse(typeID)
	t.AttendeeID = parseUUIDPtr(attendee)
	return t, nil
}

func (r *repo) CreateCheckIn(ctx context.Context, checkIn domain.CheckIn) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO check_ins (id, ticket_id, scanner_account_id, event_id, checked_in_at)
		VALUES ($1,$2,$3,$4,$5)`,
		checkIn.ID.String(), checkIn.TicketID.String(), checkIn.ScannerAccountID.String(), checkIn.EventID.String(), checkIn.CheckedInAt)
	if err != nil {
		mapped := mapErr(err, "check-in not found")
		if errors.Is(mapped, domain.ErrConflict) {
			return domain.E(domain.ErrConflict, "ticket was already checked in")
		}
		return mapped
	}
	return nil
}

func (r *repo) ListCheckIns(ctx context.Context, eventID uuid.UUID) ([]domain.CheckIn, error) {
	rows, err := r.q.Query(ctx, `
		SELECT id::text, ticket_id::text, scanner_account_id::text, event_id::text, checked_in_at
		FROM check_ins WHERE event_id=$1 ORDER BY checked_in_at DESC`, eventID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CheckIn{}
	for rows.Next() {
		var c domain.CheckIn
		var id, ticket, scanner, event string
		if err := rows.Scan(&id, &ticket, &scanner, &event, &c.CheckedInAt); err != nil {
			return nil, err
		}
		c.ID = uuid.MustParse(id)
		c.TicketID = uuid.MustParse(ticket)
		c.ScannerAccountID = uuid.MustParse(scanner)
		c.EventID = uuid.MustParse(event)
		out = append(out, c)
	}
	return out, rows.Err()
}

func uuidPtr(id *uuid.UUID) any {
	if id == nil {
		return nil
	}
	return id.String()
}

func parseUUIDPtr(value *string) *uuid.UUID {
	if value == nil || *value == "" {
		return nil
	}
	id := uuid.MustParse(*value)
	return &id
}
