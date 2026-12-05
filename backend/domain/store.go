package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/shared"
)

// Store is the persistence surface used by application services.
// A transaction-scoped Store sees only that transaction.
type Store interface {
	CreateUser(ctx context.Context, user User) error
	GetUserByID(ctx context.Context, id uuid.UUID) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	UpdateUserName(ctx context.Context, id uuid.UUID, name string) error

	CreateOrganizer(ctx context.Context, profile OrganizerProfile) error
	GetOrganizerByID(ctx context.Context, id uuid.UUID) (OrganizerProfile, error)
	GetOrganizerByUserID(ctx context.Context, userID uuid.UUID) (OrganizerProfile, error)
	ListOrganizers(ctx context.Context, page shared.Page) ([]OrganizerProfile, int, error)
	UpdateOrganizerStatus(ctx context.Context, id uuid.UUID, status string, reviewer uuid.UUID, note string) error
	LockOrganizer(ctx context.Context, id uuid.UUID) error

	CreateEvent(ctx context.Context, event Event) error
	UpdateEvent(ctx context.Context, event Event) error
	GetEvent(ctx context.Context, id uuid.UUID) (Event, error)
	ListPublishedEvents(ctx context.Context, filter EventFilter, page shared.Page) ([]Event, int, error)
	ListOrganizerEvents(ctx context.Context, organizerID uuid.UUID, page shared.Page) ([]Event, int, error)
	ListAllEvents(ctx context.Context, page shared.Page) ([]Event, int, error)
	SetEventStatus(ctx context.Context, id uuid.UUID, status string) error

	CreateTicketType(ctx context.Context, ticket TicketType) error
	UpdateTicketType(ctx context.Context, ticket TicketType) error
	GetTicketType(ctx context.Context, id uuid.UUID) (TicketType, error)
	ListTicketTypes(ctx context.Context, eventID uuid.UUID) ([]TicketType, error)
	LockTicketType(ctx context.Context, id uuid.UUID) (TicketType, error)
	SetSoldQuantity(ctx context.Context, id uuid.UUID, sold int) error

	CreateBooking(ctx context.Context, booking Booking, items []BookingItem) error
	GetBooking(ctx context.Context, id uuid.UUID) (Booking, []BookingItem, error)
	ListBookings(ctx context.Context, actor Actor, page shared.Page) ([]Booking, int, error)
	SetBookingStatus(ctx context.Context, id uuid.UUID, status string) error
	ListStaleReservations(ctx context.Context, before time.Time) ([]Booking, error)
	BookingHasCheckIn(ctx context.Context, bookingID uuid.UUID) (bool, error)

	CreateNotice(ctx context.Context, notice Notice) error
	ListNotices(ctx context.Context, userID uuid.UUID) ([]Notice, error)

	CreatePayment(ctx context.Context, payment Payment) error
	GetPaymentByBooking(ctx context.Context, bookingID uuid.UUID) (Payment, error)
	LockPayment(ctx context.Context, id uuid.UUID) (Payment, error)
	SetPaymentStatus(ctx context.Context, id uuid.UUID, status, reason string) error

	CreateTickets(ctx context.Context, tickets []Ticket) error
	ListTickets(ctx context.Context, actor Actor) ([]Ticket, error)
	ListTicketsByBooking(ctx context.Context, bookingID uuid.UUID) ([]Ticket, error)
	GetTicket(ctx context.Context, id uuid.UUID) (Ticket, error)
	LockTicketByIdentifier(ctx context.Context, identifier string) (Ticket, error)
	SetTicketStatus(ctx context.Context, id uuid.UUID, status string) error
	LockTicketsByBooking(ctx context.Context, bookingID uuid.UUID) error

	CreateCheckIn(ctx context.Context, checkIn CheckIn) error
	ListCheckIns(ctx context.Context, eventID uuid.UUID) ([]CheckIn, error)

	CreateStaff(ctx context.Context, staff StaffAccount) error
	GetStaff(ctx context.Context, id uuid.UUID) (StaffAccount, error)
	GetStaffByUserID(ctx context.Context, userID uuid.UUID) (StaffAccount, error)
	ListStaff(ctx context.Context, organizerID uuid.UUID) ([]StaffAccount, error)
	ReplaceStaffEvents(ctx context.Context, staffID uuid.UUID, eventIDs []uuid.UUID) error
	StaffAssigned(ctx context.Context, staffID, eventID uuid.UUID) (bool, error)

	GetSettings(ctx context.Context) (Settings, error)
	UpdateFee(ctx context.Context, feeBps int) error

	AddLedger(ctx context.Context, entry LedgerEntry) error
	ListLedger(ctx context.Context, organizerID uuid.UUID, page shared.Page) ([]LedgerLine, int, error)
	ListAllLedger(ctx context.Context, page shared.Page) ([]LedgerLine, int, error)
	ListOrganizerBalances(ctx context.Context, page shared.Page) ([]OrganizerBalance, int, error)
	OrganizerTotals(ctx context.Context, organizerID uuid.UUID) (MoneyTotals, error)
	CountLedgerForBooking(ctx context.Context, bookingID uuid.UUID) (int, error)

	CreatePayoutAccount(ctx context.Context, account PayoutAccount) error
	ListPayoutAccounts(ctx context.Context, organizerID uuid.UUID) ([]PayoutAccount, error)
	GetPayoutAccount(ctx context.Context, id uuid.UUID) (PayoutAccount, error)

	CreatePayout(ctx context.Context, request PayoutRequest) error
	GetPayout(ctx context.Context, id uuid.UUID) (PayoutRequest, error)
	LockPayout(ctx context.Context, id uuid.UUID) (PayoutRequest, error)
	ListPayouts(ctx context.Context, organizerID *uuid.UUID, page shared.Page) ([]PayoutRequest, int, error)
	SetPayoutStatus(ctx context.Context, id uuid.UUID, status string, reviewer uuid.UUID, note string) error

	OrganizerDashboard(ctx context.Context, organizerID uuid.UUID) (OrganizerDashboard, error)
	AdminDashboard(ctx context.Context) (AdminDashboard, error)
	AttendeeStats(ctx context.Context, userID uuid.UUID) (bookings, tickets int, err error)
	POSStats(ctx context.Context, staffID uuid.UUID) (sales int, cents int64, err error)
	ScannerStats(ctx context.Context, staffID uuid.UUID) (int, error)
}

// Transactor runs a function inside one database transaction.
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context, store Store) error) error
}
