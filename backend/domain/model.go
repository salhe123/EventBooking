package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleAdmin     = "admin"
	RoleOrganizer = "organizer"
	RoleAttendee  = "attendee"
	RolePOS       = "pos"
	RoleScanner   = "scanner"

	OrganizerPending  = "pending"
	OrganizerApproved = "approved"
	OrganizerRejected = "rejected"

	EventDraft     = "draft"
	EventPublished = "published"
	EventCancelled = "cancelled"

	ChannelOnline = "online"
	ChannelPOS    = "pos"

	BookingPending   = "pending"
	BookingConfirmed = "confirmed"
	BookingFailed    = "failed"
	BookingRefunded  = "refunded"

	PaySimulated = "simulated_online"
	PayCash      = "cash"

	PaymentPending   = "pending"
	PaymentSucceeded = "succeeded"
	PaymentFailed    = "failed"

	TicketValid     = "valid"
	TicketUsed      = "used"
	TicketCancelled = "cancelled"

	PayoutPending  = "pending"
	PayoutApproved = "approved"
	PayoutRejected = "rejected"

	LedgerSale       = "sale_gross"
	LedgerFee        = "platform_fee"
	LedgerPayout     = "payout"
	LedgerSaleRefund = "sale_refund"
	LedgerFeeRefund  = "fee_refund"

	NoticeConfirmation = "ticket_confirmation"
	NoticeRefund       = "refund"
	NoticeExpired      = "reservation_expired"

	Credit = "credit"
	Debit  = "debit"

	CurrencyETB = "ETB"
)

type Actor struct {
	UserID          uuid.UUID
	Email           string
	Role            string
	FullName        string
	OrganizerID     *uuid.UUID
	OrganizerStatus string
	StaffID         *uuid.UUID
}

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	FullName     string    `json:"full_name"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}

type OrganizerProfile struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	DisplayName string     `json:"display_name"`
	Status      string     `json:"status"`
	ReviewedBy  *uuid.UUID `json:"reviewed_by,omitempty"`
	ReviewNote  string     `json:"review_note,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Me struct {
	User
	Organizer *OrganizerProfile `json:"organizer,omitempty"`
	Staff     *StaffAccount     `json:"staff,omitempty"`
}

type Event struct {
	ID               uuid.UUID `json:"id"`
	OrganizerID      uuid.UUID `json:"organizer_id"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	Category         string    `json:"category"`
	Venue            string    `json:"venue"`
	StartsAt         time.Time `json:"starts_at"`
	EndsAt           time.Time `json:"ends_at"`
	ImageURL         string    `json:"image_url,omitempty"`
	Status           string    `json:"status"`
	TicketsRemaining int       `json:"tickets_remaining"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type EventFilter struct {
	Query    string
	Category string
	From     *time.Time
	To       *time.Time
}

type TicketType struct {
	ID             uuid.UUID `json:"id"`
	EventID        uuid.UUID `json:"event_id"`
	Name           string    `json:"name"`
	PriceCents     int64     `json:"price_cents"`
	TotalQuantity  int       `json:"total_quantity"`
	SoldQuantity   int       `json:"sold_quantity"`
	Remaining      int       `json:"remaining"`
	SaleStartsAt   time.Time `json:"sale_starts_at"`
	SaleEndsAt     time.Time `json:"sale_ends_at"`
	MaxPerPurchase int       `json:"max_per_purchase"`
}

type SaleLine struct {
	TicketTypeID uuid.UUID
	Quantity     int
}

type Booking struct {
	ID            uuid.UUID  `json:"id"`
	Reference     string     `json:"reference"`
	EventID       uuid.UUID  `json:"event_id"`
	AttendeeID    *uuid.UUID `json:"attendee_id,omitempty"`
	Channel       string     `json:"channel"`
	POSAccountID  *uuid.UUID `json:"pos_account_id,omitempty"`
	Status        string     `json:"status"`
	Currency      string     `json:"currency"`
	SubtotalCents int64      `json:"subtotal_cents"`
	FeeCents      int64      `json:"fee_cents"`
	TotalCents    int64      `json:"total_cents"`
	CreatedAt     time.Time  `json:"created_at"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
}

type Notice struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	BookingID *uuid.UUID `json:"booking_id,omitempty"`
	Kind      string     `json:"kind"`
	Subject   string     `json:"subject"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
}

type BookingItem struct {
	ID             uuid.UUID `json:"id"`
	BookingID      uuid.UUID `json:"booking_id"`
	TicketTypeID   uuid.UUID `json:"ticket_type_id"`
	Quantity       int       `json:"quantity"`
	UnitPriceCents int64     `json:"unit_price_cents"`
	LineTotalCents int64     `json:"line_total_cents"`
}

type Payment struct {
	ID            uuid.UUID `json:"id"`
	BookingID     uuid.UUID `json:"booking_id"`
	Method        string    `json:"method"`
	AmountCents   int64     `json:"amount_cents"`
	Status        string    `json:"status"`
	FailureReason string    `json:"failure_reason,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type Ticket struct {
	ID               uuid.UUID  `json:"id"`
	TicketNumber     string     `json:"ticket_number"`
	PublicToken      string     `json:"public_token"`
	BookingID        uuid.UUID  `json:"booking_id"`
	BookingItemID    uuid.UUID  `json:"booking_item_id"`
	EventID          uuid.UUID  `json:"event_id"`
	TicketTypeID     uuid.UUID  `json:"ticket_type_id"`
	AttendeeID       *uuid.UUID `json:"attendee_id,omitempty"`
	Status           string     `json:"status"`
	EventTitle       string     `json:"event_title"`
	Venue            string     `json:"venue"`
	StartsAt         time.Time  `json:"starts_at"`
	EndsAt           time.Time  `json:"ends_at"`
	TicketTypeName   string     `json:"ticket_type"`
	BookingReference string     `json:"booking_reference"`
	BookingStatus    string     `json:"booking_status"`
	CreatedAt        time.Time  `json:"created_at"`
}

type CheckIn struct {
	ID               uuid.UUID `json:"id"`
	TicketID         uuid.UUID `json:"ticket_id"`
	TicketNumber     string    `json:"ticket_number,omitempty"`
	ScannerAccountID uuid.UUID `json:"scanner_account_id"`
	EventID          uuid.UUID `json:"event_id"`
	CheckedInAt      time.Time `json:"checked_in_at"`
}

type ValidationResult struct {
	Valid  bool    `json:"valid"`
	Reason string  `json:"reason,omitempty"`
	Ticket *Ticket `json:"ticket,omitempty"`
}

type StaffAccount struct {
	ID          uuid.UUID   `json:"id"`
	UserID      uuid.UUID   `json:"user_id"`
	OrganizerID uuid.UUID   `json:"organizer_id"`
	Kind        string      `json:"kind"`
	Email       string      `json:"email"`
	FullName    string      `json:"full_name"`
	EventIDs    []uuid.UUID `json:"event_ids"`
	CreatedAt   time.Time   `json:"created_at"`
}

type Settings struct {
	FeeBps   int    `json:"fee_bps"`
	Currency string `json:"currency"`
}

type PayoutAccount struct {
	ID            uuid.UUID `json:"id"`
	OrganizerID   uuid.UUID `json:"organizer_id"`
	Label         string    `json:"label"`
	AccountName   string    `json:"account_name"`
	AccountNumber string    `json:"account_number"`
	BankName      string    `json:"bank_name"`
	CreatedAt     time.Time `json:"created_at"`
}

type PayoutRequest struct {
	ID              uuid.UUID  `json:"id"`
	OrganizerID     uuid.UUID  `json:"organizer_id"`
	PayoutAccountID uuid.UUID  `json:"payout_account_id"`
	AmountCents     int64      `json:"amount_cents"`
	Status          string     `json:"status"`
	AdminNote       string     `json:"admin_note,omitempty"`
	ReviewedBy      *uuid.UUID `json:"reviewed_by,omitempty"`
	RequestedAt     time.Time  `json:"requested_at"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
}

type LedgerEntry struct {
	ID              uuid.UUID
	OrganizerID     uuid.UUID
	BookingID       *uuid.UUID
	PayoutRequestID *uuid.UUID
	EntryType       string
	Direction       string
	AmountCents     int64
}

type LedgerLine struct {
	ID              uuid.UUID  `json:"id"`
	OrganizerID     uuid.UUID  `json:"organizer_id"`
	EntryType       string     `json:"entry_type"`
	Direction       string     `json:"direction"`
	AmountCents     int64      `json:"amount_cents"`
	Currency        string     `json:"currency"`
	BookingID       *uuid.UUID `json:"booking_id,omitempty"`
	PayoutRequestID *uuid.UUID `json:"payout_request_id,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// OrganizerBalance is one organizer's ledger position, as an administrator sees it.
type OrganizerBalance struct {
	OrganizerID uuid.UUID `json:"organizer_id"`
	DisplayName string    `json:"display_name"`
	Status      string    `json:"status"`
	Balance
}

type MoneyTotals struct {
	GrossCents   int64
	FeeCents     int64
	PayoutCents  int64
	PendingCents int64
	PendingCount int
}

func (m MoneyTotals) Available() int64 {
	return m.GrossCents - m.FeeCents - m.PayoutCents - m.PendingCents
}

func (m MoneyTotals) Balance() Balance {
	return Balance{
		GrossSalesCents:      m.GrossCents,
		PlatformFeesCents:    m.FeeCents,
		NetEarningsCents:     m.GrossCents - m.FeeCents,
		PendingPayoutsCents:  m.PendingCents,
		ApprovedPayoutsCents: m.PayoutCents,
		AvailableCents:       m.Available(),
		Currency:             CurrencyETB,
	}
}

type OrganizerDashboard struct {
	TotalEvents           int    `json:"total_events"`
	TotalTicketsSold      int    `json:"total_tickets_sold"`
	OnlineSalesCents      int64  `json:"online_sales_cents"`
	POSSalesCents         int64  `json:"pos_sales_cents"`
	GrossRevenueCents     int64  `json:"gross_ticket_revenue_cents"`
	PlatformFeesCents     int64  `json:"platform_fees_cents"`
	NetPayableCents       int64  `json:"net_payable_income_cents"`
	PendingPayoutRequests int    `json:"pending_payout_requests"`
	PendingPayoutCents    int64  `json:"pending_payout_cents"`
	ApprovedPayoutsCents  int64  `json:"approved_payouts_cents"`
	AvailableBalanceCents int64  `json:"available_balance_cents"`
	Currency              string `json:"currency"`
}

type AdminDashboard struct {
	TotalOrganizers   int    `json:"total_organizers"`
	TotalEvents       int    `json:"total_events"`
	TotalTicketsSold  int    `json:"total_tickets_sold"`
	OnlineSalesCents  int64  `json:"online_sales_cents"`
	POSSalesCents     int64  `json:"pos_sales_cents"`
	GrossRevenueCents int64  `json:"total_ticket_revenue_cents"`
	PlatformFeesCents int64  `json:"total_platform_fees_cents"`
	PendingPayouts    int    `json:"pending_payout_requests"`
	ApprovedPayouts   int    `json:"approved_payouts"`
	RejectedPayouts   int    `json:"rejected_payouts"`
	Currency          string `json:"currency"`
}

type RoleDashboard struct {
	Role       string `json:"role"`
	Bookings   int    `json:"bookings,omitempty"`
	Tickets    int    `json:"tickets,omitempty"`
	Sales      int    `json:"sales,omitempty"`
	SalesCents int64  `json:"sales_cents,omitempty"`
	CheckIns   int    `json:"check_ins,omitempty"`
}

type BookingDetail struct {
	Booking Booking       `json:"booking"`
	Items   []BookingItem `json:"items"`
	Payment *Payment      `json:"payment,omitempty"`
	Tickets []Ticket      `json:"tickets"`
}

type Balance struct {
	GrossSalesCents      int64  `json:"gross_sales_cents"`
	PlatformFeesCents    int64  `json:"platform_fees_cents"`
	NetEarningsCents     int64  `json:"net_earnings_cents"`
	PendingPayoutsCents  int64  `json:"pending_payouts_cents"`
	ApprovedPayoutsCents int64  `json:"approved_payouts_cents"`
	AvailableCents       int64  `json:"available_cents"`
	Currency             string `json:"currency"`
}
