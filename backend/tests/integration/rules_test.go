//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/application"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/infrastructure/auth"
	"github.com/salhe123/EventBooking/infrastructure/postgres"
	"github.com/salhe123/EventBooking/infrastructure/qrcode"
	"github.com/salhe123/EventBooking/shared"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

var testDB *postgres.DB

func TestMain(m *testing.M) {
	ctx := context.Background()
	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("eventbooking"),
		tcpostgres.WithUsername("event"),
		tcpostgres.WithPassword("event"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "postgres container: %v\n", err)
		os.Exit(1)
	}
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "connection string: %v\n", err)
		os.Exit(1)
	}
	db, err := postgres.Connect(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect: %v\n", err)
		os.Exit(1)
	}
	if err := db.Migrate(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
	testDB = db
	code := m.Run()
	db.Close()
	_ = container.Terminate(ctx)
	os.Exit(code)
}

type env struct {
	db      *postgres.DB
	auth    *application.AuthService
	events  *application.EventService
	sales   *application.SalesService
	payouts *application.PayoutService
	admin   *application.AdminService
}

func newEnv() *env {
	tokens := auth.TokenIssuer{Secret: []byte("integration-test-secret"), TTL: time.Hour}
	passwords := auth.PasswordHasher{}
	return &env{
		db:      testDB,
		auth:    &application.AuthService{DB: testDB, TX: testDB, Passwords: passwords, Tokens: tokens},
		events:  &application.EventService{DB: testDB, TX: testDB},
		sales:   &application.SalesService{DB: testDB, TX: testDB},
		payouts: &application.PayoutService{DB: testDB, TX: testDB},
		admin:   &application.AdminService{DB: testDB},
	}
}

func (e *env) adminActor(t *testing.T) domain.Actor {
	t.Helper()
	email := "admin-" + uuid.NewString() + "@test.local"
	if err := e.auth.EnsureAdmin(context.Background(), email, "Password123!"); err != nil {
		t.Fatal(err)
	}
	user, err := e.db.GetUserByEmail(context.Background(), email)
	if err != nil {
		t.Fatal(err)
	}
	return domain.Actor{UserID: user.ID, Role: domain.RoleAdmin, Email: user.Email, FullName: user.FullName}
}

func (e *env) organizer(t *testing.T, admin domain.Actor) domain.Actor {
	t.Helper()
	email := "org-" + uuid.NewString() + "@test.local"
	me, err := e.auth.Register(context.Background(), email, "Password123!", "Organizer", domain.RoleOrganizer, "Org")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.ReviewOrganizer(context.Background(), admin, me.Organizer.ID, true, "ok"); err != nil {
		t.Fatal(err)
	}
	actor, err := e.auth.Actor(context.Background(), me.ID)
	if err != nil {
		t.Fatal(err)
	}
	return actor
}

func (e *env) attendee(t *testing.T) domain.Actor {
	t.Helper()
	email := "att-" + uuid.NewString() + "@test.local"
	me, err := e.auth.Register(context.Background(), email, "Password123!", "Attendee", domain.RoleAttendee, "")
	if err != nil {
		t.Fatal(err)
	}
	actor, err := e.auth.Actor(context.Background(), me.ID)
	if err != nil {
		t.Fatal(err)
	}
	return actor
}

func (e *env) publish(t *testing.T, organizer domain.Actor, quantity int, price int64) (domain.Event, domain.TicketType) {
	t.Helper()
	now := time.Now().UTC()
	event, err := e.events.Create(context.Background(), organizer, application.EventInput{
		Title: "Show " + uuid.NewString()[:8], Description: "A test show", Category: "concert", Venue: "Hall",
		StartsAt: now.Add(24 * time.Hour), EndsAt: now.Add(26 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	ticket, err := e.events.CreateTicketType(context.Background(), organizer, event.ID, application.TicketTypeInput{
		Name: "General", PriceCents: price, TotalQuantity: quantity,
		SaleStartsAt: now.Add(-time.Hour), SaleEndsAt: now.Add(12 * time.Hour), MaxPerPurchase: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.events.Publish(context.Background(), organizer, event.ID); err != nil {
		t.Fatal(err)
	}
	return event, ticket
}

func TestLastTicketGoesToOneBuyer(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticket := e.publish(t, org, 1, 10000)
	first := e.attendee(t)
	second := e.attendee(t)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	buyers := []domain.Actor{first, second}
	wg.Add(2)
	for i := range buyers {
		go func(i int) {
			defer wg.Done()
			_, errs[i] = e.sales.CreateBooking(context.Background(), buyers[i], event.ID, []domain.SaleLine{{TicketTypeID: ticket.ID, Quantity: 1}})
		}(i)
	}
	wg.Wait()
	wins, soldOut := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			wins++
		case errors.Is(err, domain.ErrSoldOut):
			soldOut++
		default:
			t.Fatal(err)
		}
	}
	if wins != 1 || soldOut != 1 {
		t.Fatalf("wins=%d soldOut=%d", wins, soldOut)
	}
	saved, err := e.db.GetTicketType(context.Background(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.SoldQuantity != 1 {
		t.Fatalf("sold = %d", saved.SoldQuantity)
	}
}

func TestConcurrentCheckIn(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 5, 10000)
	buyer := e.attendee(t)
	detail := e.confirm(t, buyer, event.ID, ticketType.ID, 1)
	scanner := e.staff(t, org, domain.RoleScanner, event.ID)
	token := detail.Tickets[0].PublicToken
	var wg sync.WaitGroup
	results := make([]domain.ValidationResult, 2)
	errs := make([]error, 2)
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func(i int) {
			defer wg.Done()
			results[i], errs[i] = e.sales.Validate(context.Background(), scanner, token)
		}(i)
	}
	wg.Wait()
	ok := 0
	for i, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
		if results[i].Valid {
			ok++
		} else if results[i].Reason != "already_used" {
			t.Fatalf("reason %s", results[i].Reason)
		}
	}
	if ok != 1 {
		t.Fatalf("successful check-ins = %d", ok)
	}
	rows, err := e.db.ListCheckIns(context.Background(), event.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("check-in rows = %d", len(rows))
	}
}

func TestSimulateSuccessIsIdempotent(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 5, 10000)
	buyer := e.attendee(t)
	booking, err := e.sales.CreateBooking(context.Background(), buyer, event.ID, []domain.SaleLine{{TicketTypeID: ticketType.ID, Quantity: 1}})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := e.sales.InitiatePayment(context.Background(), buyer, booking.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func(i int) {
			defer wg.Done()
			_, errs[i] = e.sales.SimulatePayment(context.Background(), buyer, payment.ID, true)
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	tickets, err := e.db.ListTicketsByBooking(context.Background(), booking.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tickets) != 1 {
		t.Fatalf("tickets = %d", len(tickets))
	}
	ledger, err := e.db.CountLedgerForBooking(context.Background(), booking.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ledger != 2 {
		t.Fatalf("ledger rows = %d", ledger)
	}
}

func TestPayoutCannotExceedOrDoubleSpend(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 5, 10000)
	buyer := e.attendee(t)
	e.confirm(t, buyer, event.ID, ticketType.ID, 1)
	account, err := e.payouts.CreateAccount(context.Background(), org, application.PayoutAccountInput{
		Label: "Main", AccountName: "Org", AccountNumber: "1000", BankName: "Awash",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.payouts.Request(context.Background(), org, account.ID, 9501); !errors.Is(err, domain.ErrInsufficientBalance) {
		t.Fatalf("expected insufficient balance, got %v", err)
	}
	pending, err := e.payouts.Request(context.Background(), org, account.ID, 9500)
	if err != nil {
		t.Fatal(err)
	}
	balance, err := e.payouts.Balance(context.Background(), org)
	if err != nil {
		t.Fatal(err)
	}
	if balance.AvailableCents != 0 {
		t.Fatalf("available while pending = %d", balance.AvailableCents)
	}
	if _, err := e.payouts.Decide(context.Background(), admin, pending.ID, false, "no"); err != nil {
		t.Fatal(err)
	}
	balance, err = e.payouts.Balance(context.Background(), org)
	if err != nil {
		t.Fatal(err)
	}
	if balance.AvailableCents != 9500 {
		t.Fatalf("available after reject = %d", balance.AvailableCents)
	}
	again, err := e.payouts.Request(context.Background(), org, account.ID, 9500)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.payouts.Decide(context.Background(), admin, again.ID, true, "yes"); err != nil {
		t.Fatal(err)
	}
	balance, err = e.payouts.Balance(context.Background(), org)
	if err != nil {
		t.Fatal(err)
	}
	if balance.AvailableCents != 0 || balance.ApprovedPayoutsCents != 9500 {
		t.Fatalf("balance after approve = %+v", balance)
	}
	if _, err := e.payouts.Decide(context.Background(), admin, again.ID, true, "again"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestRegisterLoginPOSSaleAndQR(t *testing.T) {
	e := newEnv()
	email := "buyer-" + uuid.NewString() + "@test.local"
	if _, err := e.auth.Register(context.Background(), email, "Password123!", "Buyer", domain.RoleAttendee, ""); err != nil {
		t.Fatal(err)
	}
	session, err := e.auth.Login(context.Background(), email, "Password123!")
	if err != nil || session.Token == "" || session.Me.Email != email {
		t.Fatalf("login: token=%q err=%v", session.Token, err)
	}
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 5, 20000)
	pos := e.staff(t, org, domain.RolePOS, event.ID)
	assigned, err := e.events.ListAssigned(context.Background(), pos)
	if err != nil || len(assigned) != 1 || assigned[0].ID != event.ID {
		t.Fatalf("assigned events: %+v err=%v", assigned, err)
	}
	detail, err := e.sales.POSSale(context.Background(), pos, event.ID, []domain.SaleLine{{TicketTypeID: ticketType.ID, Quantity: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if detail.Payment == nil || detail.Payment.Method != domain.PayCash || detail.Payment.Status != domain.PaymentSucceeded {
		t.Fatalf("payment %+v", detail.Payment)
	}
	if len(detail.Tickets) != 1 || detail.Tickets[0].PublicToken == "" || len(detail.Tickets[0].PublicToken) < 32 {
		t.Fatalf("ticket %+v", detail.Tickets)
	}
	png, err := qrcode.PNG(detail.Tickets[0].PublicToken)
	if err != nil || len(png) < 8 || string(png[:4]) != "\x89PNG" {
		t.Fatalf("qr len=%d err=%v", len(png), err)
	}
	lines, total, err := e.payouts.Ledger(context.Background(), org, shared.NewPage(1, 20))
	if err != nil || total != 2 || len(lines) != 2 {
		t.Fatalf("ledger total=%d lines=%d err=%v", total, len(lines), err)
	}
}

func TestClosedSaleWindowReleasesUnpaidSeats(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 3, 10000)
	buyer := e.attendee(t)
	booking, err := e.sales.CreateBooking(context.Background(), buyer, event.ID, []domain.SaleLine{{TicketTypeID: ticketType.ID, Quantity: 2}})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := e.sales.InitiatePayment(context.Background(), buyer, booking.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := e.events.UpdateTicketType(context.Background(), org, ticketType.ID, application.TicketTypeInput{
		Name: "General", PriceCents: 10000, TotalQuantity: 3,
		SaleStartsAt: now.Add(-2 * time.Hour), SaleEndsAt: now.Add(-time.Minute), MaxPerPurchase: 10,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.sales.SimulatePayment(context.Background(), buyer, payment.ID, true); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("simulate after sale end: %v", err)
	}
	current, err := e.db.GetTicketType(context.Background(), ticketType.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.SoldQuantity != 0 {
		t.Fatalf("sold quantity %d", current.SoldQuantity)
	}
}

func TestRejectedOrganizerCannotSell(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 4, 10000)
	pos := e.staff(t, org, domain.RolePOS, event.ID)
	buyer := e.attendee(t)
	booking, err := e.sales.CreateBooking(context.Background(), buyer, event.ID, []domain.SaleLine{{TicketTypeID: ticketType.ID, Quantity: 1}})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := e.sales.InitiatePayment(context.Background(), buyer, booking.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.ReviewOrganizer(context.Background(), admin, *org.OrganizerID, false, "revoked"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.sales.SimulatePayment(context.Background(), buyer, payment.ID, true); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("simulate after rejection: %v", err)
	}
	if _, err := e.sales.CreateBooking(context.Background(), buyer, event.ID, []domain.SaleLine{{TicketTypeID: ticketType.ID, Quantity: 1}}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("booking after rejection: %v", err)
	}
	if _, err := e.sales.POSSale(context.Background(), pos, event.ID, []domain.SaleLine{{TicketTypeID: ticketType.ID, Quantity: 1}}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("pos sale after rejection: %v", err)
	}
	current, err := e.db.GetTicketType(context.Background(), ticketType.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.SoldQuantity != 0 {
		t.Fatalf("sold quantity %d", current.SoldQuantity)
	}
}

func TestCancelledEventReleasesUnpaidSeats(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 2, 10000)
	buyer := e.attendee(t)
	booking, err := e.sales.CreateBooking(context.Background(), buyer, event.ID, []domain.SaleLine{{TicketTypeID: ticketType.ID, Quantity: 2}})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := e.sales.InitiatePayment(context.Background(), buyer, booking.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.events.Cancel(context.Background(), org, event.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.sales.SimulatePayment(context.Background(), buyer, payment.ID, true); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("simulate after cancel: %v", err)
	}
	saved, _, err := e.db.GetBooking(context.Background(), booking.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Status != domain.BookingFailed {
		t.Fatalf("booking status %s", saved.Status)
	}
	current, err := e.db.GetTicketType(context.Background(), ticketType.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.SoldQuantity != 0 {
		t.Fatalf("sold quantity %d", current.SoldQuantity)
	}
	if _, err := e.sales.SimulatePayment(context.Background(), buyer, payment.ID, true); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("second simulate: %v", err)
	}
}

func TestAdminReadsEveryOrganizerBalance(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 5, 10000)
	buyer := e.attendee(t)
	e.confirm(t, buyer, event.ID, ticketType.ID, 1)

	if _, _, err := e.admin.Balances(context.Background(), org, shared.NewPage(1, 20)); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("organizer balances: %v", err)
	}
	if _, _, err := e.admin.Ledger(context.Background(), org, org.OrganizerID, shared.NewPage(1, 20)); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("organizer ledger: %v", err)
	}

	rows, _, err := e.admin.Balances(context.Background(), admin, shared.NewPage(1, 200))
	if err != nil {
		t.Fatal(err)
	}
	var found *domain.OrganizerBalance
	for i := range rows {
		if rows[i].OrganizerID == *org.OrganizerID {
			found = &rows[i]
			break
		}
	}
	if found == nil || found.AvailableCents != 9500 || found.PlatformFeesCents != 500 || found.GrossSalesCents != 10000 {
		t.Fatalf("balance row %+v", found)
	}

	lines, total, err := e.admin.Ledger(context.Background(), admin, org.OrganizerID, shared.NewPage(1, 20))
	if err != nil || total != 2 || len(lines) != 2 {
		t.Fatalf("ledger total=%d lines=%d err=%v", total, len(lines), err)
	}
	for _, line := range lines {
		if line.OrganizerID != *org.OrganizerID {
			t.Fatalf("line organizer %s", line.OrganizerID)
		}
	}
	missing := uuid.New()
	if _, _, err := e.admin.Ledger(context.Background(), admin, &missing, shared.NewPage(1, 20)); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing organizer: %v", err)
	}
}

func TestAccessBoundaries(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	owner := e.organizer(t, admin)
	other := e.organizer(t, admin)
	event, ticketType := e.publish(t, owner, 5, 10000)
	now := time.Now().UTC()
	_, err := e.events.Update(context.Background(), other, event.ID, application.EventInput{
		Title: "Stolen", Description: "No", Category: "concert", Venue: "Hall",
		StartsAt: now.Add(24 * time.Hour), EndsAt: now.Add(26 * time.Hour),
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("organizer update: %v", err)
	}
	buyer := e.attendee(t)
	stranger := e.attendee(t)
	detail := e.confirm(t, buyer, event.ID, ticketType.ID, 1)
	if _, err := e.sales.GetBooking(context.Background(), stranger, detail.Booking.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("booking read: %v", err)
	}
	pos := e.staff(t, owner, domain.RolePOS, event.ID)
	if _, err := e.payouts.Balance(context.Background(), pos); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("pos balance: %v", err)
	}
	page := shared.NewPage(1, 20)
	if _, _, err := e.sales.ListBookings(context.Background(), pos, page); err != nil {
		t.Fatal(err)
	}
}

func TestUnpaidReservationExpires(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 2, 10000)
	buyer := e.attendee(t)
	booking, err := e.sales.CreateBooking(context.Background(), buyer, event.ID, []domain.SaleLine{{TicketTypeID: ticketType.ID, Quantity: 1}})
	if err != nil {
		t.Fatal(err)
	}
	e.sales.Now = func() time.Time { return time.Now().Add(16 * time.Minute) }
	listed, _, err := e.sales.ListBookings(context.Background(), buyer, shared.NewPage(1, 20))
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Status != domain.BookingFailed {
		t.Fatalf("status = %s", listed[0].Status)
	}
	saved, err := e.db.GetTicketType(context.Background(), ticketType.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.SoldQuantity != 0 {
		t.Fatalf("sold = %d", saved.SoldQuantity)
	}
	if booking.Booking.ExpiresAt == nil {
		t.Fatal("pending booking did not report an expiry")
	}
}

func TestRefundReversesLedgerOnce(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 4, 10000)
	buyer := e.attendee(t)
	detail := e.confirm(t, buyer, event.ID, ticketType.ID, 1)
	refunded, err := e.sales.Refund(context.Background(), buyer, detail.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	if refunded.Booking.Status != domain.BookingRefunded {
		t.Fatalf("status = %s", refunded.Booking.Status)
	}
	if refunded.Tickets[0].Status != domain.TicketCancelled {
		t.Fatalf("ticket = %s", refunded.Tickets[0].Status)
	}
	saved, err := e.db.GetTicketType(context.Background(), ticketType.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.SoldQuantity != 0 {
		t.Fatalf("sold = %d", saved.SoldQuantity)
	}
	balance, err := e.payouts.Balance(context.Background(), org)
	if err != nil {
		t.Fatal(err)
	}
	if balance.AvailableCents != 0 || balance.GrossSalesCents != 0 {
		t.Fatalf("balance = %+v", balance)
	}
	if _, err := e.sales.Refund(context.Background(), buyer, detail.Booking.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("second refund: %v", err)
	}
	notices, err := e.sales.ListNotices(context.Background(), buyer)
	if err != nil {
		t.Fatal(err)
	}
	if len(notices) != 2 {
		t.Fatalf("notices = %d", len(notices))
	}
}

func TestCheckedInTicketCannotBeRefunded(t *testing.T) {
	e := newEnv()
	admin := e.adminActor(t)
	org := e.organizer(t, admin)
	event, ticketType := e.publish(t, org, 4, 10000)
	buyer := e.attendee(t)
	detail := e.confirm(t, buyer, event.ID, ticketType.ID, 1)
	scanner := e.staff(t, org, domain.RoleScanner, event.ID)
	if _, err := e.sales.Validate(context.Background(), scanner, detail.Tickets[0].PublicToken); err != nil {
		t.Fatal(err)
	}
	if _, err := e.sales.Refund(context.Background(), org, detail.Booking.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("refund after check-in: %v", err)
	}
}

func (e *env) confirm(t *testing.T, buyer domain.Actor, eventID, ticketTypeID uuid.UUID, qty int) domain.BookingDetail {
	t.Helper()
	booking, err := e.sales.CreateBooking(context.Background(), buyer, eventID, []domain.SaleLine{{TicketTypeID: ticketTypeID, Quantity: qty}})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := e.sales.InitiatePayment(context.Background(), buyer, booking.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	detail, err := e.sales.SimulatePayment(context.Background(), buyer, payment.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	return detail
}

func (e *env) staff(t *testing.T, organizer domain.Actor, kind string, eventID uuid.UUID) domain.Actor {
	t.Helper()
	email := kind + "-" + uuid.NewString() + "@test.local"
	account, err := e.events.CreateStaff(context.Background(), organizer, kind, email, "Password123!", "Staff", []uuid.UUID{eventID})
	if err != nil {
		t.Fatal(err)
	}
	actor, err := e.auth.Actor(context.Background(), account.UserID)
	if err != nil {
		t.Fatal(err)
	}
	return actor
}
