package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repo) CreateBooking(ctx context.Context, booking domain.Booking, items []domain.BookingItem) error {
	row := newBookingRecord(booking)
	if err := r.orm(ctx).Create(&row).Error; err != nil {
		return mapErr(err, "booking not found")
	}
	records := make([]bookingItemRecord, 0, len(items))
	for _, item := range items {
		records = append(records, bookingItemRecord{
			ID: item.ID, BookingID: booking.ID, TicketTypeID: item.TicketTypeID, Quantity: item.Quantity,
			UnitPriceCents: item.UnitPriceCents, LineTotalCents: item.LineTotalCents,
		})
	}
	if len(records) == 0 {
		return nil
	}
	return mapErr(r.orm(ctx).Create(&records).Error, "booking not found")
}

func (r *repo) GetBooking(ctx context.Context, id uuid.UUID) (domain.Booking, []domain.BookingItem, error) {
	var row bookingRecord
	if err := r.orm(ctx).First(&row, "id = ?", id).Error; err != nil {
		return domain.Booking{}, nil, mapErr(err, "booking not found")
	}
	items, err := r.listItems(ctx, id)
	return row.domain(), items, err
}

func (r *repo) listItems(ctx context.Context, bookingID uuid.UUID) ([]domain.BookingItem, error) {
	var rows []bookingItemRecord
	err := r.orm(ctx).Where("booking_id = ?", bookingID).Order("id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.BookingItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain())
	}
	return out, nil
}

func (r *repo) ListBookings(ctx context.Context, actor domain.Actor, page shared.Page) ([]domain.Booking, int, error) {
	scope := bookingScope(actor)
	var total int64
	if err := scope(r.orm(ctx).Model(&bookingRecord{})).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []bookingRecord
	err := scope(r.orm(ctx).Model(&bookingRecord{})).Order("created_at DESC").Limit(page.Size).Offset(page.Offset()).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Booking, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain())
	}
	return out, int(total), nil
}

func bookingScope(actor domain.Actor) func(*gorm.DB) *gorm.DB {
	return func(q *gorm.DB) *gorm.DB {
		switch actor.Role {
		case domain.RoleAdmin:
			return q
		case domain.RoleOrganizer:
			if actor.OrganizerID == nil {
				return q.Where("1 = 0")
			}
			return q.Where("event_id IN (SELECT id FROM events WHERE organizer_id = ?)", *actor.OrganizerID)
		case domain.RolePOS:
			if actor.StaffID == nil {
				return q.Where("1 = 0")
			}
			return q.Where("pos_account_id = ?", *actor.StaffID)
		default:
			return q.Where("attendee_id = ?", actor.UserID)
		}
	}
}

func (r *repo) ListStaleReservations(ctx context.Context, before time.Time) ([]domain.Booking, error) {
	var rows []bookingRecord
	err := r.orm(ctx).
		Where("status = ? AND channel = ? AND created_at < ?", domain.BookingPending, domain.ChannelOnline, before).
		Order("id").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.Booking, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain())
	}
	return out, nil
}

func (r *repo) BookingHasCheckIn(ctx context.Context, bookingID uuid.UUID) (bool, error) {
	var count int64
	err := r.orm(ctx).Table("check_ins AS c").
		Joins("JOIN tickets t ON t.id = c.ticket_id").
		Where("t.booking_id = ?", bookingID).
		Count(&count).Error
	return count > 0, err
}

func (r *repo) CreateNotice(ctx context.Context, notice domain.Notice) error {
	row := noticeRecord{
		ID: notice.ID, UserID: notice.UserID, BookingID: notice.BookingID,
		Kind: notice.Kind, Subject: notice.Subject, Body: notice.Body,
	}
	return mapErr(r.orm(ctx).Create(&row).Error, "notice not found")
}

func (r *repo) ListNotices(ctx context.Context, userID uuid.UUID) ([]domain.Notice, error) {
	var rows []noticeRecord
	err := r.orm(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.Notice, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain())
	}
	return out, nil
}

func (r *repo) SetBookingStatus(ctx context.Context, id uuid.UUID, status string) error {
	res := r.orm(ctx).Model(&bookingRecord{}).Where("id = ?", id).Updates(map[string]any{
		"status": status, "updated_at": gorm.Expr("now()"),
	})
	return missing(res, "booking not found")
}

func (r *repo) CreatePayment(ctx context.Context, payment domain.Payment) error {
	row := paymentRecord{
		ID: payment.ID, BookingID: payment.BookingID, Method: payment.Method,
		AmountCents: payment.AmountCents, Status: payment.Status, FailureReason: optionalText(payment.FailureReason),
	}
	return mapErr(r.orm(ctx).Create(&row).Error, "payment not found")
}

func (r *repo) GetPaymentByBooking(ctx context.Context, bookingID uuid.UUID) (domain.Payment, error) {
	var row paymentRecord
	err := r.orm(ctx).Where("booking_id = ?", bookingID).First(&row).Error
	if err != nil {
		return domain.Payment{}, mapErr(err, "payment not found")
	}
	return row.domain(), nil
}

func (r *repo) LockPayment(ctx context.Context, id uuid.UUID) (domain.Payment, error) {
	var row paymentRecord
	err := r.orm(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, "id = ?", id).Error
	if err != nil {
		return domain.Payment{}, mapErr(err, "payment not found")
	}
	return row.domain(), nil
}

func (r *repo) SetPaymentStatus(ctx context.Context, id uuid.UUID, status, reason string) error {
	res := r.orm(ctx).Model(&paymentRecord{}).Where("id = ?", id).Updates(map[string]any{
		"status": status, "failure_reason": optionalText(reason), "updated_at": gorm.Expr("now()"),
	})
	return missing(res, "payment not found")
}

func (r *repo) CreateTickets(ctx context.Context, tickets []domain.Ticket) error {
	if len(tickets) == 0 {
		return nil
	}
	rows := make([]ticketRecord, 0, len(tickets))
	for _, ticket := range tickets {
		rows = append(rows, ticketRecord{
			ID: ticket.ID, TicketNumber: ticket.TicketNumber, PublicToken: ticket.PublicToken,
			BookingID: ticket.BookingID, BookingItemID: ticket.BookingItemID, EventID: ticket.EventID,
			TicketTypeID: ticket.TicketTypeID, AttendeeID: ticket.AttendeeID, Status: ticket.Status,
		})
	}
	return mapErr(r.orm(ctx).Create(&rows).Error, "ticket not found")
}

func (r *repo) ListTickets(ctx context.Context, actor domain.Actor) ([]domain.Ticket, error) {
	var rows []ticketDetail
	err := ticketScope(r.ticketQuery(ctx), actor).Order("t.created_at DESC").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return ticketDetails(rows), nil
}

func (r *repo) ListTicketsByBooking(ctx context.Context, bookingID uuid.UUID) ([]domain.Ticket, error) {
	var rows []ticketDetail
	err := r.ticketQuery(ctx).Where("t.booking_id = ?", bookingID).Order("t.ticket_number").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return ticketDetails(rows), nil
}

func (r *repo) GetTicket(ctx context.Context, id uuid.UUID) (domain.Ticket, error) {
	var row ticketDetail
	err := r.ticketQuery(ctx).Where("t.id = ?", id).Take(&row).Error
	if err != nil {
		return domain.Ticket{}, mapErr(err, "ticket not found")
	}
	return row.domain(), nil
}

func (r *repo) LockTicketByIdentifier(ctx context.Context, identifier string) (domain.Ticket, error) {
	var locked ticketRecord
	err := r.orm(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("public_token = ? OR ticket_number = ?", identifier, identifier).
		First(&locked).Error
	if err != nil {
		return domain.Ticket{}, mapErr(err, "ticket not found")
	}
	return r.GetTicket(ctx, locked.ID)
}

func (r *repo) LockTicketsByBooking(ctx context.Context, bookingID uuid.UUID) error {
	var ids []uuid.UUID
	return r.orm(ctx).Model(&ticketRecord{}).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("booking_id = ?", bookingID).
		Order("id").
		Pluck("id", &ids).Error
}

func (r *repo) SetTicketStatus(ctx context.Context, id uuid.UUID, status string) error {
	res := r.orm(ctx).Model(&ticketRecord{}).Where("id = ?", id).Update("status", status)
	return missing(res, "ticket not found")
}

type ticketDetail struct {
	ID               uuid.UUID
	TicketNumber     string
	PublicToken      string
	BookingID        uuid.UUID
	BookingItemID    uuid.UUID
	EventID          uuid.UUID
	TicketTypeID     uuid.UUID
	AttendeeID       *uuid.UUID
	Status           string
	CreatedAt        time.Time
	EventTitle       string
	Venue            string
	StartsAt         time.Time
	EndsAt           time.Time
	TicketTypeName   string
	BookingReference string
	BookingStatus    string
}

func (r *repo) ticketQuery(ctx context.Context) *gorm.DB {
	return r.orm(ctx).Table("tickets AS t").
		Select(`t.id, t.ticket_number, t.public_token, t.booking_id, t.booking_item_id, t.event_id, t.ticket_type_id, t.attendee_id, t.status, t.created_at,
			e.title AS event_title, e.venue, e.starts_at, e.ends_at, tt.name AS ticket_type_name, b.reference AS booking_reference, b.status AS booking_status`).
		Joins("JOIN events e ON e.id = t.event_id").
		Joins("JOIN ticket_types tt ON tt.id = t.ticket_type_id").
		Joins("JOIN bookings b ON b.id = t.booking_id")
}

func (row ticketDetail) domain() domain.Ticket {
	return domain.Ticket{
		ID: row.ID, TicketNumber: row.TicketNumber, PublicToken: row.PublicToken, BookingID: row.BookingID,
		BookingItemID: row.BookingItemID, EventID: row.EventID, TicketTypeID: row.TicketTypeID,
		AttendeeID: row.AttendeeID, Status: row.Status, CreatedAt: row.CreatedAt,
		EventTitle: row.EventTitle, Venue: row.Venue, StartsAt: row.StartsAt, EndsAt: row.EndsAt,
		TicketTypeName:   row.TicketTypeName,
		BookingReference: row.BookingReference, BookingStatus: row.BookingStatus,
	}
}

func ticketDetails(rows []ticketDetail) []domain.Ticket {
	out := make([]domain.Ticket, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain())
	}
	return out
}

func ticketScope(q *gorm.DB, actor domain.Actor) *gorm.DB {
	switch actor.Role {
	case domain.RoleAdmin:
		return q
	case domain.RoleOrganizer:
		if actor.OrganizerID == nil {
			return q.Where("1 = 0")
		}
		return q.Where("e.organizer_id = ?", *actor.OrganizerID)
	case domain.RolePOS:
		if actor.StaffID == nil {
			return q.Where("1 = 0")
		}
		return q.Where("b.pos_account_id = ?", *actor.StaffID)
	case domain.RoleScanner:
		if actor.StaffID == nil {
			return q.Where("1 = 0")
		}
		return q.Where("t.event_id IN (SELECT event_id FROM staff_event_assignments WHERE staff_account_id = ?)", *actor.StaffID)
	default:
		return q.Where("t.attendee_id = ?", actor.UserID)
	}
}

func (r *repo) CreateCheckIn(ctx context.Context, checkIn domain.CheckIn) error {
	row := checkInRecord{
		ID: checkIn.ID, TicketID: checkIn.TicketID, ScannerAccountID: checkIn.ScannerAccountID,
		EventID: checkIn.EventID, CheckedInAt: checkIn.CheckedInAt,
	}
	err := mapErr(r.orm(ctx).Create(&row).Error, "check-in not found")
	if errors.Is(err, domain.ErrConflict) {
		return domain.E(domain.ErrConflict, "ticket was already checked in")
	}
	return err
}

func (r *repo) ListCheckIns(ctx context.Context, eventID uuid.UUID) ([]domain.CheckIn, error) {
	var rows []struct {
		ID               uuid.UUID
		TicketID         uuid.UUID
		TicketNumber     string
		ScannerAccountID uuid.UUID
		EventID          uuid.UUID
		CheckedInAt      time.Time
	}
	err := r.orm(ctx).Table("check_ins AS c").
		Select("c.id, c.ticket_id, t.ticket_number, c.scanner_account_id, c.event_id, c.checked_in_at").
		Joins("JOIN tickets t ON t.id = c.ticket_id").
		Where("c.event_id = ?", eventID).
		Order("c.checked_in_at DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.CheckIn, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.CheckIn{
			ID: row.ID, TicketID: row.TicketID, TicketNumber: row.TicketNumber,
			ScannerAccountID: row.ScannerAccountID, EventID: row.EventID, CheckedInAt: row.CheckedInAt,
		})
	}
	return out, nil
}
