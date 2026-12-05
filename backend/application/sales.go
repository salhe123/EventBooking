package application

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
)

const ReservationHold = 15 * time.Minute

type SalesService struct {
	DB  domain.Store
	TX  domain.Transactor
	Now func() time.Time
}

func (s *SalesService) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *SalesService) CreateBooking(ctx context.Context, actor domain.Actor, eventID uuid.UUID, lines []domain.SaleLine) (domain.BookingDetail, error) {
	if actor.Role != domain.RoleAttendee {
		return domain.BookingDetail{}, domain.E(domain.ErrForbidden, "only an attendee can book online")
	}
	var booking domain.Booking
	err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		if err := s.expireReservations(ctx, st); err != nil {
			return err
		}
		event, err := st.GetEvent(ctx, eventID)
		if err != nil {
			return err
		}
		items, subtotal, fee, err := s.reserve(ctx, st, event, lines, s.now())
		if err != nil {
			return err
		}
		booking = domain.Booking{
			ID:            uuid.New(),
			Reference:     mustCode("BK-", 5),
			EventID:       event.ID,
			AttendeeID:    &actor.UserID,
			Channel:       domain.ChannelOnline,
			Status:        domain.BookingPending,
			Currency:      domain.CurrencyETB,
			SubtotalCents: subtotal,
			FeeCents:      fee,
			TotalCents:    subtotal,
		}
		return st.CreateBooking(ctx, booking, items)
	})
	if err != nil {
		return domain.BookingDetail{}, err
	}
	return s.GetBooking(ctx, actor, booking.ID)
}

func (s *SalesService) GetBooking(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.BookingDetail, error) {
	if err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		return s.expireReservations(ctx, st)
	}); err != nil {
		return domain.BookingDetail{}, err
	}
	booking, items, err := s.DB.GetBooking(ctx, id)
	if err != nil {
		return domain.BookingDetail{}, err
	}
	if err := s.canReadBooking(ctx, actor, booking); err != nil {
		return domain.BookingDetail{}, err
	}
	booking = withHold(booking)
	detail := domain.BookingDetail{Booking: booking, Items: items, Tickets: []domain.Ticket{}}
	payment, err := s.DB.GetPaymentByBooking(ctx, id)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return domain.BookingDetail{}, err
	}
	if err == nil {
		detail.Payment = &payment
	}
	tickets, err := s.DB.ListTicketsByBooking(ctx, id)
	if err != nil {
		return domain.BookingDetail{}, err
	}
	detail.Tickets = tickets
	return detail, nil
}

func (s *SalesService) ListBookings(ctx context.Context, actor domain.Actor, page shared.Page) ([]domain.Booking, int, error) {
	switch actor.Role {
	case domain.RoleAdmin, domain.RoleAttendee, domain.RolePOS:
	case domain.RoleOrganizer:
		if _, err := approvedOrganizerID(actor); err != nil {
			return nil, 0, err
		}
	default:
		return nil, 0, domain.E(domain.ErrForbidden, "you cannot list bookings")
	}
	if err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		return s.expireReservations(ctx, st)
	}); err != nil {
		return nil, 0, err
	}
	rows, total, err := s.DB.ListBookings(ctx, actor, page)
	if err != nil {
		return nil, 0, err
	}
	for i := range rows {
		rows[i] = withHold(rows[i])
	}
	return rows, total, nil
}

func (s *SalesService) InitiatePayment(ctx context.Context, actor domain.Actor, bookingID uuid.UUID) (domain.Payment, error) {
	if err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		return s.expireReservations(ctx, st)
	}); err != nil {
		return domain.Payment{}, err
	}
	booking, _, err := s.DB.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.Payment{}, err
	}
	if actor.Role != domain.RoleAdmin && (booking.AttendeeID == nil || *booking.AttendeeID != actor.UserID) {
		return domain.Payment{}, domain.E(domain.ErrForbidden, "you cannot pay for this booking")
	}
	if booking.Channel != domain.ChannelOnline {
		return domain.Payment{}, domain.E(domain.ErrConflict, "point-of-sale sales are paid in cash when the sale is recorded")
	}
	if booking.Status != domain.BookingPending {
		return domain.Payment{}, domain.E(domain.ErrConflict, "this booking is not awaiting payment")
	}
	existing, err := s.DB.GetPaymentByBooking(ctx, bookingID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.Payment{}, err
	}
	payment := domain.Payment{
		ID:          uuid.New(),
		BookingID:   bookingID,
		Method:      domain.PaySimulated,
		AmountCents: booking.TotalCents,
		Status:      domain.PaymentPending,
	}
	if err := s.DB.CreatePayment(ctx, payment); err != nil {
		if errorsIsConflict(err) {
			return s.DB.GetPaymentByBooking(ctx, bookingID)
		}
		return domain.Payment{}, err
	}
	return payment, nil
}

func (s *SalesService) SimulatePayment(ctx context.Context, actor domain.Actor, paymentID uuid.UUID, success bool) (domain.BookingDetail, error) {
	var bookingID uuid.UUID
	var blocked string
	err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		if err := s.expireReservations(ctx, st); err != nil {
			return err
		}
		payment, err := st.LockPayment(ctx, paymentID)
		if err != nil {
			return err
		}
		bookingID = payment.BookingID
		booking, items, err := st.GetBooking(ctx, payment.BookingID)
		if err != nil {
			return err
		}
		if actor.Role != domain.RoleAdmin && (booking.AttendeeID == nil || *booking.AttendeeID != actor.UserID) {
			return domain.E(domain.ErrForbidden, "you cannot complete this payment")
		}
		if payment.Status == domain.PaymentSucceeded {
			if success {
				return nil
			}
			return domain.E(domain.ErrConflict, "this payment has already succeeded")
		}
		if payment.Status != domain.PaymentPending {
			if payment.FailureReason == "reservation expired" {
				return domain.E(domain.ErrConflict, "this reservation expired and the seats were released")
			}
			return domain.E(domain.ErrConflict, "this payment is already finished")
		}
		var event domain.Event
		if success {
			event, err = st.GetEvent(ctx, booking.EventID)
			if err != nil {
				return err
			}
			if event.Status != domain.EventPublished {
				blocked = "tickets cannot be sold for an event that is not published"
			} else {
				organizer, err := st.GetOrganizerByID(ctx, event.OrganizerID)
				if err != nil {
					return err
				}
				if organizer.Status != domain.OrganizerApproved {
					blocked = "this organizer is not approved to sell tickets"
				}
			}
			if blocked == "" {
				message, err := saleWindowBlock(ctx, st, items, s.now())
				if err != nil {
					return err
				}
				blocked = message
			}
		}
		if !success || blocked != "" {
			reason := "simulated failure"
			if blocked != "" {
				reason = blocked
			}
			if err := st.SetPaymentStatus(ctx, payment.ID, domain.PaymentFailed, reason); err != nil {
				return err
			}
			if err := st.SetBookingStatus(ctx, booking.ID, domain.BookingFailed); err != nil {
				return err
			}
			return release(ctx, st, items)
		}
		if err := st.SetPaymentStatus(ctx, payment.ID, domain.PaymentSucceeded, ""); err != nil {
			return err
		}
		if err := st.SetBookingStatus(ctx, booking.ID, domain.BookingConfirmed); err != nil {
			return err
		}
		tickets, err := buildTickets(booking, items)
		if err != nil {
			return err
		}
		if err := st.CreateTickets(ctx, tickets); err != nil {
			return err
		}
		if err := postSale(ctx, st, event.OrganizerID, booking); err != nil {
			return err
		}
		return confirmationNotice(ctx, st, event, booking, len(tickets))
	})
	if err != nil {
		return domain.BookingDetail{}, err
	}
	if blocked != "" {
		return domain.BookingDetail{}, domain.E(domain.ErrConflict, blocked)
	}
	return s.GetBooking(ctx, actor, bookingID)
}

func (s *SalesService) POSSale(ctx context.Context, actor domain.Actor, eventID uuid.UUID, lines []domain.SaleLine) (domain.BookingDetail, error) {
	if actor.Role != domain.RolePOS || actor.StaffID == nil {
		return domain.BookingDetail{}, domain.E(domain.ErrForbidden, "only a point-of-sale account can record a cash sale")
	}
	var bookingID uuid.UUID
	err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		assigned, err := st.StaffAssigned(ctx, *actor.StaffID, eventID)
		if err != nil {
			return err
		}
		if !assigned {
			return domain.E(domain.ErrForbidden, "this point of sale is not assigned to the event")
		}
		event, err := st.GetEvent(ctx, eventID)
		if err != nil {
			return err
		}
		if actor.OrganizerID == nil || event.OrganizerID != *actor.OrganizerID {
			return domain.E(domain.ErrForbidden, "this point of sale cannot sell tickets for another organizer")
		}
		items, subtotal, fee, err := s.reserve(ctx, st, event, lines, s.now())
		if err != nil {
			return err
		}
		booking := domain.Booking{
			ID:            uuid.New(),
			Reference:     mustCode("PS-", 5),
			EventID:       event.ID,
			Channel:       domain.ChannelPOS,
			POSAccountID:  actor.StaffID,
			Status:        domain.BookingConfirmed,
			Currency:      domain.CurrencyETB,
			SubtotalCents: subtotal,
			FeeCents:      fee,
			TotalCents:    subtotal,
		}
		if err := st.CreateBooking(ctx, booking, items); err != nil {
			return err
		}
		payment := domain.Payment{
			ID: uuid.New(), BookingID: booking.ID, Method: domain.PayCash, AmountCents: subtotal, Status: domain.PaymentSucceeded,
		}
		if err := st.CreatePayment(ctx, payment); err != nil {
			return err
		}
		tickets, err := buildTickets(booking, items)
		if err != nil {
			return err
		}
		if err := st.CreateTickets(ctx, tickets); err != nil {
			return err
		}
		bookingID = booking.ID
		return postSale(ctx, st, event.OrganizerID, booking)
	})
	if err != nil {
		return domain.BookingDetail{}, err
	}
	return s.GetBooking(ctx, actor, bookingID)
}

func (s *SalesService) ListPOSSales(ctx context.Context, actor domain.Actor, page shared.Page) ([]domain.Booking, int, error) {
	if actor.Role != domain.RolePOS || actor.StaffID == nil {
		return nil, 0, domain.E(domain.ErrForbidden, "only a point-of-sale account can list its sales")
	}
	return s.DB.ListBookings(ctx, actor, page)
}

func (s *SalesService) ListTickets(ctx context.Context, actor domain.Actor) ([]domain.Ticket, error) {
	switch actor.Role {
	case domain.RoleAdmin, domain.RoleAttendee, domain.RoleOrganizer, domain.RolePOS:
	default:
		return nil, domain.E(domain.ErrForbidden, "you cannot list tickets")
	}
	if actor.Role == domain.RoleOrganizer {
		if _, err := approvedOrganizerID(actor); err != nil {
			return nil, err
		}
	}
	tickets, err := s.DB.ListTickets(ctx, actor)
	if err != nil {
		return nil, err
	}
	if tickets == nil {
		return []domain.Ticket{}, nil
	}
	return tickets, nil
}

func (s *SalesService) GetTicket(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Ticket, error) {
	ticket, err := s.DB.GetTicket(ctx, id)
	if err != nil {
		return domain.Ticket{}, err
	}
	if err := s.canReadTicket(ctx, actor, ticket); err != nil {
		return domain.Ticket{}, err
	}
	return ticket, nil
}

func (s *SalesService) Validate(ctx context.Context, actor domain.Actor, identifier string) (domain.ValidationResult, error) {
	if actor.Role != domain.RoleScanner || actor.StaffID == nil {
		return domain.ValidationResult{}, domain.E(domain.ErrForbidden, "only a scanner can validate tickets")
	}
	if identifier == "" {
		return domain.ValidationResult{}, domain.E(domain.ErrValidation, "ticket identifier is required")
	}
	var result domain.ValidationResult
	err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		ticket, err := st.LockTicketByIdentifier(ctx, identifier)
		if err != nil {
			return err
		}
		assigned, err := st.StaffAssigned(ctx, *actor.StaffID, ticket.EventID)
		if err != nil {
			return err
		}
		if !assigned {
			return domain.E(domain.ErrForbidden, "this scanner is not assigned to the ticket's event")
		}
		result.Ticket = &ticket
		event, err := st.GetEvent(ctx, ticket.EventID)
		if err != nil {
			return err
		}
		switch {
		case event.Status == domain.EventCancelled:
			result.Reason = "event_cancelled"
		case ticket.BookingStatus != domain.BookingConfirmed:
			result.Reason = "booking_not_confirmed"
		case ticket.Status == domain.TicketUsed:
			result.Reason = "already_used"
		case ticket.Status != domain.TicketValid:
			result.Reason = "ticket_not_valid"
		default:
			checkIn := domain.CheckIn{
				ID: uuid.New(), TicketID: ticket.ID, ScannerAccountID: *actor.StaffID, EventID: ticket.EventID, CheckedInAt: time.Now(),
			}
			if err := st.CreateCheckIn(ctx, checkIn); err != nil {
				if errorsIsConflict(err) {
					result.Reason = "already_used"
					return nil
				}
				return err
			}
			if err := st.SetTicketStatus(ctx, ticket.ID, domain.TicketUsed); err != nil {
				return err
			}
			ticket.Status = domain.TicketUsed
			result.Ticket = &ticket
			result.Valid = true
			result.Reason = "checked_in"
		}
		return nil
	})
	return result, err
}

func (s *SalesService) ListAttendance(ctx context.Context, actor domain.Actor, eventID uuid.UUID) ([]domain.CheckIn, error) {
	event, err := s.DB.GetEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}
	switch actor.Role {
	case domain.RoleAdmin:
	case domain.RoleOrganizer:
		if !canManageEvent(actor, event) {
			return nil, domain.E(domain.ErrForbidden, "you cannot view attendance for this event")
		}
	case domain.RoleScanner:
		if actor.StaffID == nil {
			return nil, domain.E(domain.ErrForbidden, "scanner account is incomplete")
		}
		ok, err := s.DB.StaffAssigned(ctx, *actor.StaffID, eventID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, domain.E(domain.ErrForbidden, "this scanner is not assigned to the event")
		}
	default:
		return nil, domain.E(domain.ErrForbidden, "you cannot view attendance")
	}
	return s.DB.ListCheckIns(ctx, eventID)
}

func (s *SalesService) reserve(ctx context.Context, st domain.Store, event domain.Event, lines []domain.SaleLine, now time.Time) ([]domain.BookingItem, int64, int64, error) {
	if event.Status != domain.EventPublished {
		return nil, 0, 0, domain.E(domain.ErrConflict, "tickets can only be sold for a published event")
	}
	organizer, err := st.GetOrganizerByID(ctx, event.OrganizerID)
	if err != nil {
		return nil, 0, 0, err
	}
	if organizer.Status != domain.OrganizerApproved {
		return nil, 0, 0, domain.E(domain.ErrConflict, "this organizer is not approved to sell tickets")
	}
	if len(lines) == 0 {
		return nil, 0, 0, domain.E(domain.ErrValidation, "select at least one ticket")
	}
	ordered := append([]domain.SaleLine(nil), lines...)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].TicketTypeID.String() < ordered[j].TicketTypeID.String()
	})
	seen := map[uuid.UUID]struct{}{}
	var subtotal int64
	items := make([]domain.BookingItem, 0, len(ordered))
	for _, line := range ordered {
		if line.Quantity <= 0 {
			return nil, 0, 0, domain.E(domain.ErrValidation, "quantity must be at least 1")
		}
		if _, ok := seen[line.TicketTypeID]; ok {
			return nil, 0, 0, domain.E(domain.ErrValidation, "each ticket type can appear once in a sale")
		}
		seen[line.TicketTypeID] = struct{}{}
		ticket, err := st.LockTicketType(ctx, line.TicketTypeID)
		if err != nil {
			return nil, 0, 0, err
		}
		if ticket.EventID != event.ID {
			return nil, 0, 0, domain.E(domain.ErrValidation, "ticket type does not belong to this event")
		}
		if now.Before(ticket.SaleStartsAt) || now.After(ticket.SaleEndsAt) {
			return nil, 0, 0, domain.E(domain.ErrConflict, "ticket sales are not open")
		}
		if line.Quantity > ticket.MaxPerPurchase {
			return nil, 0, 0, domain.E(domain.ErrValidation, "quantity exceeds the maximum per purchase")
		}
		if ticket.SoldQuantity+line.Quantity > ticket.TotalQuantity {
			return nil, 0, 0, domain.E(domain.ErrSoldOut, "not enough tickets remain")
		}
		lineTotal, err := shared.LineTotal(ticket.PriceCents, line.Quantity)
		if err != nil {
			return nil, 0, 0, domain.E(domain.ErrValidation, "ticket total is too large")
		}
		subtotal, err = shared.Add(subtotal, lineTotal)
		if err != nil {
			return nil, 0, 0, domain.E(domain.ErrValidation, "ticket total is too large")
		}
		if err := st.SetSoldQuantity(ctx, ticket.ID, ticket.SoldQuantity+line.Quantity); err != nil {
			return nil, 0, 0, err
		}
		items = append(items, domain.BookingItem{
			ID: uuid.New(), TicketTypeID: ticket.ID, Quantity: line.Quantity,
			UnitPriceCents: ticket.PriceCents, LineTotalCents: lineTotal,
		})
	}
	settings, err := st.GetSettings(ctx)
	if err != nil {
		return nil, 0, 0, err
	}
	fee, err := shared.PlatformFee(subtotal, settings.FeeBps)
	if err != nil {
		return nil, 0, 0, domain.E(domain.ErrValidation, "platform fee could not be calculated")
	}
	return items, subtotal, fee, nil
}

func saleWindowBlock(ctx context.Context, st domain.Store, items []domain.BookingItem, now time.Time) (string, error) {
	for _, item := range items {
		ticket, err := st.GetTicketType(ctx, item.TicketTypeID)
		if err != nil {
			return "", err
		}
		if now.Before(ticket.SaleStartsAt) || now.After(ticket.SaleEndsAt) {
			return "ticket sales are not open", nil
		}
	}
	return "", nil
}

func release(ctx context.Context, st domain.Store, items []domain.BookingItem) error {
	ordered := append([]domain.BookingItem(nil), items...)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].TicketTypeID.String() < ordered[j].TicketTypeID.String()
	})
	for _, item := range ordered {
		ticket, err := st.LockTicketType(ctx, item.TicketTypeID)
		if err != nil {
			return err
		}
		if err := st.SetSoldQuantity(ctx, ticket.ID, ticket.SoldQuantity-item.Quantity); err != nil {
			return err
		}
	}
	return nil
}

func (s *SalesService) ListNotices(ctx context.Context, actor domain.Actor) ([]domain.Notice, error) {
	if actor.UserID == uuid.Nil {
		return nil, domain.E(domain.ErrForbidden, "you cannot read these notices")
	}
	rows, err := s.DB.ListNotices(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []domain.Notice{}, nil
	}
	return rows, nil
}

func (s *SalesService) Refund(ctx context.Context, actor domain.Actor, bookingID uuid.UUID) (domain.BookingDetail, error) {
	err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		booking, items, err := st.GetBooking(ctx, bookingID)
		if err != nil {
			return err
		}
		event, err := st.GetEvent(ctx, booking.EventID)
		if err != nil {
			return err
		}
		if err := refundAllowed(actor, booking, event); err != nil {
			return err
		}
		if booking.Status != domain.BookingConfirmed {
			return domain.E(domain.ErrConflict, "only a confirmed booking can be refunded")
		}
		if err := st.LockTicketsByBooking(ctx, booking.ID); err != nil {
			return err
		}
		used, err := st.BookingHasCheckIn(ctx, booking.ID)
		if err != nil {
			return err
		}
		if used {
			return domain.E(domain.ErrConflict, "a ticket from this booking has already been checked in")
		}
		tickets, err := st.ListTicketsByBooking(ctx, booking.ID)
		if err != nil {
			return err
		}
		for _, ticket := range tickets {
			if ticket.Status == domain.TicketUsed {
				return domain.E(domain.ErrConflict, "a ticket from this booking has already been checked in")
			}
		}
		if err := st.LockOrganizer(ctx, event.OrganizerID); err != nil {
			return err
		}
		totals, err := st.OrganizerTotals(ctx, event.OrganizerID)
		if err != nil {
			return err
		}
		if totals.Available() < booking.SubtotalCents-booking.FeeCents {
			return domain.E(domain.ErrConflict, "this sale has already been paid out")
		}
		if err := release(ctx, st, items); err != nil {
			return err
		}
		for _, ticket := range tickets {
			if err := st.SetTicketStatus(ctx, ticket.ID, domain.TicketCancelled); err != nil {
				return err
			}
		}
		if err := st.SetBookingStatus(ctx, booking.ID, domain.BookingRefunded); err != nil {
			return err
		}
		if err := postRefund(ctx, st, event.OrganizerID, booking); err != nil {
			return err
		}
		if booking.AttendeeID == nil {
			return nil
		}
		user, err := st.GetUserByID(ctx, *booking.AttendeeID)
		if err != nil {
			return err
		}
		return st.CreateNotice(ctx, domain.Notice{
			ID: uuid.New(), UserID: user.ID, BookingID: &booking.ID, Kind: domain.NoticeRefund,
			Subject: "Refund for " + booking.Reference,
			Body:    fmt.Sprintf("%s was refunded to %s. The ticket price was %s and the organizer ledger was reversed.", booking.Reference, user.Email, centsLabel(booking.TotalCents)),
		})
	})
	if err != nil {
		return domain.BookingDetail{}, err
	}
	return s.GetBooking(ctx, actor, bookingID)
}

func (s *SalesService) expireReservations(ctx context.Context, st domain.Store) error {
	stale, err := st.ListStaleReservations(ctx, s.now().Add(-ReservationHold))
	if err != nil {
		return err
	}
	for _, booking := range stale {
		_, items, err := st.GetBooking(ctx, booking.ID)
		if err != nil {
			return err
		}
		payment, err := st.GetPaymentByBooking(ctx, booking.ID)
		if err == nil {
			if payment.Status == domain.PaymentSucceeded {
				continue
			}
			if payment.Status == domain.PaymentPending {
				if err := st.SetPaymentStatus(ctx, payment.ID, domain.PaymentFailed, "reservation expired"); err != nil {
					return err
				}
			}
		} else if !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		if err := st.SetBookingStatus(ctx, booking.ID, domain.BookingFailed); err != nil {
			return err
		}
		if err := release(ctx, st, items); err != nil {
			return err
		}
		if booking.AttendeeID == nil {
			continue
		}
		err = st.CreateNotice(ctx, domain.Notice{
			ID: uuid.New(), UserID: *booking.AttendeeID, BookingID: &booking.ID, Kind: domain.NoticeExpired,
			Subject: "Hold released for " + booking.Reference,
			Body:    "The unpaid seats for " + booking.Reference + " were released after 15 minutes.",
		})
		if err != nil && !errorsIsConflict(err) {
			return err
		}
	}
	return nil
}

func refundAllowed(actor domain.Actor, booking domain.Booking, event domain.Event) error {
	switch actor.Role {
	case domain.RoleAdmin:
		return nil
	case domain.RoleAttendee:
		if booking.AttendeeID != nil && *booking.AttendeeID == actor.UserID {
			return nil
		}
	case domain.RoleOrganizer:
		if canManageEvent(actor, event) {
			return nil
		}
	}
	return domain.E(domain.ErrForbidden, "you cannot refund this booking")
}

func confirmationNotice(ctx context.Context, st domain.Store, event domain.Event, booking domain.Booking, count int) error {
	if booking.Channel != domain.ChannelOnline || booking.AttendeeID == nil {
		return nil
	}
	user, err := st.GetUserByID(ctx, *booking.AttendeeID)
	if err != nil {
		return err
	}
	return st.CreateNotice(ctx, domain.Notice{
		ID: uuid.New(), UserID: user.ID, BookingID: &booking.ID, Kind: domain.NoticeConfirmation,
		Subject: "Tickets for " + event.Title,
		Body:    fmt.Sprintf("%s is confirmed for %s. %d ticket(s) are on this account.", booking.Reference, user.Email, count),
	})
}

func postRefund(ctx context.Context, st domain.Store, organizerID uuid.UUID, booking domain.Booking) error {
	if booking.SubtotalCents > 0 {
		if err := st.AddLedger(ctx, domain.LedgerEntry{
			ID: uuid.New(), OrganizerID: organizerID, BookingID: &booking.ID,
			EntryType: domain.LedgerSaleRefund, Direction: domain.Debit, AmountCents: booking.SubtotalCents,
		}); err != nil {
			return err
		}
	}
	if booking.FeeCents > 0 {
		if err := st.AddLedger(ctx, domain.LedgerEntry{
			ID: uuid.New(), OrganizerID: organizerID, BookingID: &booking.ID,
			EntryType: domain.LedgerFeeRefund, Direction: domain.Credit, AmountCents: booking.FeeCents,
		}); err != nil {
			return err
		}
	}
	return nil
}

func withHold(booking domain.Booking) domain.Booking {
	if booking.Status == domain.BookingPending && booking.Channel == domain.ChannelOnline && !booking.CreatedAt.IsZero() {
		expires := booking.CreatedAt.Add(ReservationHold)
		booking.ExpiresAt = &expires
	}
	return booking
}

func centsLabel(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%sETB %d.%02d", sign, cents/100, cents%100)
}

func postSale(ctx context.Context, st domain.Store, organizerID uuid.UUID, booking domain.Booking) error {
	if booking.SubtotalCents > 0 {
		if err := st.AddLedger(ctx, domain.LedgerEntry{
			ID: uuid.New(), OrganizerID: organizerID, BookingID: &booking.ID,
			EntryType: domain.LedgerSale, Direction: domain.Credit, AmountCents: booking.SubtotalCents,
		}); err != nil {
			return err
		}
	}
	if booking.FeeCents > 0 {
		if err := st.AddLedger(ctx, domain.LedgerEntry{
			ID: uuid.New(), OrganizerID: organizerID, BookingID: &booking.ID,
			EntryType: domain.LedgerFee, Direction: domain.Debit, AmountCents: booking.FeeCents,
		}); err != nil {
			return err
		}
	}
	return nil
}

func buildTickets(booking domain.Booking, items []domain.BookingItem) ([]domain.Ticket, error) {
	tickets := []domain.Ticket{}
	for _, item := range items {
		for i := 0; i < item.Quantity; i++ {
			number, err := randomCode("TKT-", 5)
			if err != nil {
				return nil, err
			}
			token, err := randomToken()
			if err != nil {
				return nil, err
			}
			tickets = append(tickets, domain.Ticket{
				ID: uuid.New(), TicketNumber: number, PublicToken: token,
				BookingID: booking.ID, BookingItemID: item.ID, EventID: booking.EventID,
				TicketTypeID: item.TicketTypeID, AttendeeID: booking.AttendeeID, Status: domain.TicketValid,
			})
		}
	}
	return tickets, nil
}

func (s *SalesService) canReadBooking(ctx context.Context, actor domain.Actor, booking domain.Booking) error {
	switch actor.Role {
	case domain.RoleAdmin:
		return nil
	case domain.RoleAttendee:
		if booking.AttendeeID != nil && *booking.AttendeeID == actor.UserID {
			return nil
		}
	case domain.RolePOS:
		if actor.StaffID != nil && booking.POSAccountID != nil && *booking.POSAccountID == *actor.StaffID {
			return nil
		}
	case domain.RoleOrganizer:
		event, err := s.DB.GetEvent(ctx, booking.EventID)
		if err != nil {
			return err
		}
		if canManageEvent(actor, event) {
			return nil
		}
	}
	return domain.E(domain.ErrForbidden, "you cannot view this booking")
}

func (s *SalesService) canReadTicket(ctx context.Context, actor domain.Actor, ticket domain.Ticket) error {
	switch actor.Role {
	case domain.RoleAdmin:
		return nil
	case domain.RoleAttendee:
		if ticket.AttendeeID != nil && *ticket.AttendeeID == actor.UserID {
			return nil
		}
	case domain.RoleOrganizer:
		event, err := s.DB.GetEvent(ctx, ticket.EventID)
		if err != nil {
			return err
		}
		if canManageEvent(actor, event) {
			return nil
		}
	case domain.RolePOS:
		booking, _, err := s.DB.GetBooking(ctx, ticket.BookingID)
		if err != nil {
			return err
		}
		if actor.StaffID != nil && booking.POSAccountID != nil && *booking.POSAccountID == *actor.StaffID {
			return nil
		}
	}
	return domain.E(domain.ErrForbidden, "you cannot view this ticket")
}

func mustCode(prefix string, n int) string {
	code, err := randomCode(prefix, n)
	if err != nil {
		return prefix + uuid.NewString()[:8]
	}
	return code
}
