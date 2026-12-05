package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/application"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/infrastructure/postgres"
	"github.com/salhe123/EventBooking/shared"
)

const demoPassword = "Password123!"

func seedDemo(ctx context.Context, db *postgres.DB, authSvc *application.AuthService, events *application.EventService, sales *application.SalesService, adminSvc *application.AdminService) error {
	if err := authSvc.EnsureAdmin(ctx, "admin@brothers.test", demoPassword); err != nil {
		return err
	}
	adminUser, err := db.GetUserByEmail(ctx, "admin@brothers.test")
	if err != nil {
		return err
	}
	admin := domain.Actor{UserID: adminUser.ID, Role: domain.RoleAdmin, Email: adminUser.Email, FullName: adminUser.FullName}

	organizerUser, err := ensureUser(ctx, authSvc, "organizer@brothers.test", "Abel Organizer", domain.RoleOrganizer, "Brothers Live")
	if err != nil {
		return err
	}
	profile, err := db.GetOrganizerByUserID(ctx, organizerUser.ID)
	if err != nil {
		return err
	}
	if profile.Status != domain.OrganizerApproved {
		if _, err := adminSvc.ReviewOrganizer(ctx, admin, profile.ID, true, "seed approval"); err != nil {
			return err
		}
		profile.Status = domain.OrganizerApproved
	}
	organizer := domain.Actor{
		UserID: organizerUser.ID, Role: domain.RoleOrganizer, Email: organizerUser.Email,
		FullName: organizerUser.FullName, OrganizerID: &profile.ID, OrganizerStatus: domain.OrganizerApproved,
	}

	if _, err := ensureUser(ctx, authSvc, "attendee@brothers.test", "Sara Attendee", domain.RoleAttendee, ""); err != nil {
		return err
	}

	event, err := findOrCreateEvent(ctx, db, events, organizer)
	if err != nil {
		return err
	}
	types, err := db.ListTicketTypes(ctx, event.ID)
	if err != nil {
		return err
	}
	regularID, vipID := ticketIDs(types)
	if regularID == uuid.Nil || vipID == uuid.Nil {
		regularID, vipID, err = createTicketTypes(ctx, events, organizer, event.ID)
		if err != nil {
			return err
		}
	}
	if event.Status == domain.EventDraft {
		if _, err := events.Publish(ctx, organizer, event.ID); err != nil {
			return err
		}
	}

	if _, err := ensureStaff(ctx, events, organizer, domain.RolePOS, "pos@brothers.test", "POS Counter", event.ID); err != nil {
		return err
	}
	if _, err := ensureStaff(ctx, events, organizer, domain.RoleScanner, "scanner@brothers.test", "Gate Scanner", event.ID); err != nil {
		return err
	}

	attendeeUser, err := db.GetUserByEmail(ctx, "attendee@brothers.test")
	if err != nil {
		return err
	}
	attendee := domain.Actor{UserID: attendeeUser.ID, Role: domain.RoleAttendee, Email: attendeeUser.Email, FullName: attendeeUser.FullName}
	return ensureDemoSale(ctx, db, sales, attendee, event.ID, regularID)
}

func ensureUser(ctx context.Context, authSvc *application.AuthService, email, name, role, display string) (domain.User, error) {
	user, err := authSvc.DB.GetUserByEmail(ctx, email)
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, err
	}
	if _, err := authSvc.Register(ctx, email, demoPassword, name, role, display); err != nil {
		return domain.User{}, err
	}
	return authSvc.DB.GetUserByEmail(ctx, email)
}

func findOrCreateEvent(ctx context.Context, db *postgres.DB, events *application.EventService, organizer domain.Actor) (domain.Event, error) {
	listed, _, err := db.ListOrganizerEvents(ctx, *organizer.OrganizerID, shared.NewPage(1, 100))
	if err != nil {
		return domain.Event{}, err
	}
	for _, event := range listed {
		if event.Title == "Addis Jazz Night" {
			return event, nil
		}
	}
	now := time.Now().UTC()
	return events.Create(ctx, organizer, application.EventInput{
		Title: "Addis Jazz Night", Description: "An evening of live jazz at the Hyatt Regency.",
		Category: "concert", Venue: "Hyatt Regency Addis Ababa",
		StartsAt: now.Add(7 * 24 * time.Hour), EndsAt: now.Add(7*24*time.Hour + 3*time.Hour),
		ImageURL: "https://images.example.com/addis-jazz-night.jpg",
	})
}

func createTicketTypes(ctx context.Context, events *application.EventService, organizer domain.Actor, eventID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	now := time.Now().UTC()
	regular, err := events.CreateTicketType(ctx, organizer, eventID, application.TicketTypeInput{
		Name: "Regular", PriceCents: 50000, TotalQuantity: 100,
		SaleStartsAt: now.Add(-time.Hour), SaleEndsAt: now.Add(30 * 24 * time.Hour), MaxPerPurchase: 6,
	})
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	vip, err := events.CreateTicketType(ctx, organizer, eventID, application.TicketTypeInput{
		Name: "VIP", PriceCents: 150000, TotalQuantity: 20,
		SaleStartsAt: now.Add(-time.Hour), SaleEndsAt: now.Add(30 * 24 * time.Hour), MaxPerPurchase: 4,
	})
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return regular.ID, vip.ID, nil
}

func ticketIDs(types []domain.TicketType) (uuid.UUID, uuid.UUID) {
	var regular, vip uuid.UUID
	for _, ticket := range types {
		switch ticket.Name {
		case "Regular":
			regular = ticket.ID
		case "VIP":
			vip = ticket.ID
		}
	}
	return regular, vip
}

func ensureStaff(ctx context.Context, events *application.EventService, organizer domain.Actor, kind, email, name string, eventID uuid.UUID) (domain.StaffAccount, error) {
	staff, err := events.ListStaff(ctx, organizer)
	if err != nil {
		return domain.StaffAccount{}, err
	}
	for _, account := range staff {
		if account.Email == email {
			return events.AssignStaff(ctx, organizer, account.ID, []uuid.UUID{eventID})
		}
	}
	return events.CreateStaff(ctx, organizer, kind, email, demoPassword, name, []uuid.UUID{eventID})
}

func ensureDemoSale(ctx context.Context, db *postgres.DB, sales *application.SalesService, attendee domain.Actor, eventID, regularID uuid.UUID) error {
	bookings, _, err := db.ListBookings(ctx, attendee, shared.NewPage(1, 100))
	if err != nil {
		return err
	}
	for _, booking := range bookings {
		if booking.EventID == eventID && booking.Status == domain.BookingConfirmed {
			log.Print("demo sale already exists")
			return nil
		}
	}
	detail, err := sales.CreateBooking(ctx, attendee, eventID, []domain.SaleLine{{TicketTypeID: regularID, Quantity: 2}})
	if err != nil {
		return err
	}
	payment, err := sales.InitiatePayment(ctx, attendee, detail.Booking.ID)
	if err != nil {
		return err
	}
	_, err = sales.SimulatePayment(ctx, attendee, payment.ID, true)
	return err
}
