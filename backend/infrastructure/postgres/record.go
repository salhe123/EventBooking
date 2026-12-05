package postgres

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
)

type userRecord struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email        string
	PasswordHash string
	Role         string
	FullName     string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (userRecord) TableName() string { return "users" }

func (row userRecord) domain() domain.User {
	return domain.User{
		ID: row.ID, Email: row.Email, PasswordHash: row.PasswordHash, Role: row.Role,
		FullName: row.FullName, IsActive: row.IsActive, CreatedAt: row.CreatedAt,
	}
}

type organizerRecord struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid"`
	DisplayName string
	Status      string
	ReviewedBy  *uuid.UUID `gorm:"type:uuid"`
	ReviewNote  string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (organizerRecord) TableName() string { return "organizer_profiles" }

func (row organizerRecord) domain() domain.OrganizerProfile {
	return domain.OrganizerProfile{
		ID: row.ID, UserID: row.UserID, DisplayName: row.DisplayName, Status: row.Status,
		ReviewedBy: row.ReviewedBy, ReviewNote: row.ReviewNote, CreatedAt: row.CreatedAt,
	}
}

type settingsRecord struct {
	ID        int `gorm:"primaryKey"`
	FeeBps    int
	Currency  string
	UpdatedAt time.Time
}

func (settingsRecord) TableName() string { return "platform_settings" }

type eventRecord struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	OrganizerID uuid.UUID `gorm:"type:uuid"`
	Title       string
	Description string
	Category    string
	Venue       string
	StartsAt    time.Time
	EndsAt      time.Time
	ImageURL    *string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (eventRecord) TableName() string { return "events" }

func (row eventRecord) domain(remaining int) domain.Event {
	event := domain.Event{
		ID: row.ID, OrganizerID: row.OrganizerID, Title: row.Title, Description: row.Description,
		Category: row.Category, Venue: row.Venue, StartsAt: row.StartsAt, EndsAt: row.EndsAt,
		Status: row.Status, TicketsRemaining: remaining, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if row.ImageURL != nil {
		event.ImageURL = *row.ImageURL
	}
	return event
}

func newEventRecord(event domain.Event) eventRecord {
	row := eventRecord{
		ID: event.ID, OrganizerID: event.OrganizerID, Title: event.Title, Description: event.Description,
		Category: event.Category, Venue: event.Venue, StartsAt: event.StartsAt, EndsAt: event.EndsAt,
		Status: event.Status,
	}
	if event.ImageURL != "" {
		row.ImageURL = &event.ImageURL
	}
	return row
}

type ticketTypeRecord struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	EventID        uuid.UUID `gorm:"type:uuid"`
	Name           string
	PriceCents     int64
	TotalQuantity  int
	SoldQuantity   int
	SaleStartsAt   time.Time
	SaleEndsAt     time.Time
	MaxPerPurchase int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (ticketTypeRecord) TableName() string { return "ticket_types" }

func (row ticketTypeRecord) domain() domain.TicketType {
	return domain.TicketType{
		ID: row.ID, EventID: row.EventID, Name: row.Name, PriceCents: row.PriceCents,
		TotalQuantity: row.TotalQuantity, SoldQuantity: row.SoldQuantity,
		Remaining: row.TotalQuantity - row.SoldQuantity, SaleStartsAt: row.SaleStartsAt,
		SaleEndsAt: row.SaleEndsAt, MaxPerPurchase: row.MaxPerPurchase,
	}
}

type staffRecord struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid"`
	OrganizerID uuid.UUID `gorm:"type:uuid"`
	Kind        string
	CreatedAt   time.Time
}

func (staffRecord) TableName() string { return "staff_accounts" }

type assignmentRecord struct {
	StaffAccountID uuid.UUID `gorm:"type:uuid;primaryKey"`
	EventID        uuid.UUID `gorm:"type:uuid;primaryKey"`
}

func (assignmentRecord) TableName() string { return "staff_event_assignments" }

type bookingRecord struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	Reference     string
	EventID       uuid.UUID  `gorm:"type:uuid"`
	AttendeeID    *uuid.UUID `gorm:"type:uuid"`
	Channel       string
	POSAccountID  *uuid.UUID `gorm:"column:pos_account_id;type:uuid"`
	Status        string
	Currency      string
	SubtotalCents int64
	FeeCents      int64
	TotalCents    int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (bookingRecord) TableName() string { return "bookings" }

type noticeRecord struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID  `gorm:"type:uuid"`
	BookingID *uuid.UUID `gorm:"type:uuid"`
	Kind      string
	Subject   string
	Body      string
	CreatedAt time.Time
}

func (noticeRecord) TableName() string { return "notices" }

func (row noticeRecord) domain() domain.Notice {
	return domain.Notice{
		ID: row.ID, UserID: row.UserID, BookingID: row.BookingID,
		Kind: row.Kind, Subject: row.Subject, Body: row.Body, CreatedAt: row.CreatedAt,
	}
}

func (row bookingRecord) domain() domain.Booking {
	return domain.Booking{
		ID: row.ID, Reference: row.Reference, EventID: row.EventID, AttendeeID: row.AttendeeID,
		Channel: row.Channel, POSAccountID: row.POSAccountID, Status: row.Status,
		Currency: strings.TrimSpace(row.Currency), SubtotalCents: row.SubtotalCents,
		FeeCents: row.FeeCents, TotalCents: row.TotalCents, CreatedAt: row.CreatedAt,
	}
}

func newBookingRecord(booking domain.Booking) bookingRecord {
	return bookingRecord{
		ID: booking.ID, Reference: booking.Reference, EventID: booking.EventID, AttendeeID: booking.AttendeeID,
		Channel: booking.Channel, POSAccountID: booking.POSAccountID, Status: booking.Status,
		Currency: booking.Currency, SubtotalCents: booking.SubtotalCents, FeeCents: booking.FeeCents,
		TotalCents: booking.TotalCents,
	}
}

type bookingItemRecord struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	BookingID      uuid.UUID `gorm:"type:uuid"`
	TicketTypeID   uuid.UUID `gorm:"type:uuid"`
	Quantity       int
	UnitPriceCents int64
	LineTotalCents int64
}

func (bookingItemRecord) TableName() string { return "booking_items" }

func (row bookingItemRecord) domain() domain.BookingItem {
	return domain.BookingItem{
		ID: row.ID, BookingID: row.BookingID, TicketTypeID: row.TicketTypeID, Quantity: row.Quantity,
		UnitPriceCents: row.UnitPriceCents, LineTotalCents: row.LineTotalCents,
	}
}

type paymentRecord struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	BookingID     uuid.UUID `gorm:"type:uuid"`
	Method        string
	AmountCents   int64
	Status        string
	FailureReason *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (paymentRecord) TableName() string { return "payments" }

func (row paymentRecord) domain() domain.Payment {
	payment := domain.Payment{
		ID: row.ID, BookingID: row.BookingID, Method: row.Method, AmountCents: row.AmountCents,
		Status: row.Status, CreatedAt: row.CreatedAt,
	}
	if row.FailureReason != nil {
		payment.FailureReason = *row.FailureReason
	}
	return payment
}

type ticketRecord struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	TicketNumber  string
	PublicToken   string
	BookingID     uuid.UUID  `gorm:"type:uuid"`
	BookingItemID uuid.UUID  `gorm:"type:uuid"`
	EventID       uuid.UUID  `gorm:"type:uuid"`
	TicketTypeID  uuid.UUID  `gorm:"type:uuid"`
	AttendeeID    *uuid.UUID `gorm:"type:uuid"`
	Status        string
	CreatedAt     time.Time
}

func (ticketRecord) TableName() string { return "tickets" }

type checkInRecord struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey"`
	TicketID         uuid.UUID `gorm:"type:uuid"`
	ScannerAccountID uuid.UUID `gorm:"type:uuid"`
	EventID          uuid.UUID `gorm:"type:uuid"`
	CheckedInAt      time.Time
}

func (checkInRecord) TableName() string { return "check_ins" }

func (row checkInRecord) domain() domain.CheckIn {
	return domain.CheckIn{
		ID: row.ID, TicketID: row.TicketID, ScannerAccountID: row.ScannerAccountID,
		EventID: row.EventID, CheckedInAt: row.CheckedInAt,
	}
}

type payoutAccountRecord struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	OrganizerID   uuid.UUID `gorm:"type:uuid"`
	Label         string
	AccountName   string
	AccountNumber string
	BankName      string
	CreatedAt     time.Time
}

func (payoutAccountRecord) TableName() string { return "payout_accounts" }

func (row payoutAccountRecord) domain() domain.PayoutAccount {
	return domain.PayoutAccount{
		ID: row.ID, OrganizerID: row.OrganizerID, Label: row.Label, AccountName: row.AccountName,
		AccountNumber: row.AccountNumber, BankName: row.BankName, CreatedAt: row.CreatedAt,
	}
}

type payoutRecord struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	OrganizerID     uuid.UUID `gorm:"type:uuid"`
	PayoutAccountID uuid.UUID `gorm:"type:uuid"`
	AmountCents     int64
	Status          string
	AdminNote       string
	ReviewedBy      *uuid.UUID `gorm:"type:uuid"`
	RequestedAt     time.Time
	ReviewedAt      *time.Time
}

func (payoutRecord) TableName() string { return "payout_requests" }

func (row payoutRecord) domain() domain.PayoutRequest {
	return domain.PayoutRequest{
		ID: row.ID, OrganizerID: row.OrganizerID, PayoutAccountID: row.PayoutAccountID,
		AmountCents: row.AmountCents, Status: row.Status, AdminNote: row.AdminNote,
		ReviewedBy: row.ReviewedBy, RequestedAt: row.RequestedAt, ReviewedAt: row.ReviewedAt,
	}
}

type ledgerRecord struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey"`
	OrganizerID     uuid.UUID  `gorm:"type:uuid"`
	BookingID       *uuid.UUID `gorm:"type:uuid"`
	PayoutRequestID *uuid.UUID `gorm:"type:uuid"`
	EntryType       string
	Direction       string
	AmountCents     int64
	CreatedAt       time.Time
}

func (ledgerRecord) TableName() string { return "ledger_entries" }

func (row ledgerRecord) line() domain.LedgerLine {
	return domain.LedgerLine{
		ID: row.ID, OrganizerID: row.OrganizerID, EntryType: row.EntryType, Direction: row.Direction,
		AmountCents: row.AmountCents, Currency: domain.CurrencyETB, BookingID: row.BookingID,
		PayoutRequestID: row.PayoutRequestID, CreatedAt: row.CreatedAt,
	}
}

func optionalText(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
