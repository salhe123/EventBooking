package application

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
)

type EventService struct {
	DB domain.Store
	TX domain.Transactor
}

type EventInput struct {
	Title       string
	Description string
	Category    string
	Venue       string
	StartsAt    time.Time
	EndsAt      time.Time
	ImageURL    string
}

type TicketTypeInput struct {
	Name           string
	PriceCents     int64
	TotalQuantity  int
	SaleStartsAt   time.Time
	SaleEndsAt     time.Time
	MaxPerPurchase int
}

func (s *EventService) ListPublished(ctx context.Context, filter domain.EventFilter, page shared.Page) ([]domain.Event, int, error) {
	filter.Query = strings.TrimSpace(filter.Query)
	filter.Category = strings.ToLower(strings.TrimSpace(filter.Category))
	if filter.Category != "" {
		var err error
		filter.Category, err = normalizeCategory(filter.Category)
		if err != nil {
			return nil, 0, err
		}
	}
	return s.DB.ListPublishedEvents(ctx, filter, page)
}

func (s *EventService) ListMine(ctx context.Context, actor domain.Actor, page shared.Page) ([]domain.Event, int, error) {
	if actor.Role == domain.RoleAdmin {
		return s.DB.ListAllEvents(ctx, page)
	}
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return nil, 0, err
	}
	return s.DB.ListOrganizerEvents(ctx, orgID, page)
}

func (s *EventService) ListAssigned(ctx context.Context, actor domain.Actor) ([]domain.Event, error) {
	if (actor.Role != domain.RolePOS && actor.Role != domain.RoleScanner) || actor.StaffID == nil {
		return nil, domain.E(domain.ErrForbidden, "only an assigned point of sale or scanner can list these events")
	}
	staff, err := s.DB.GetStaff(ctx, *actor.StaffID)
	if err != nil {
		return nil, err
	}
	events := []domain.Event{}
	for _, id := range staff.EventIDs {
		event, err := s.DB.GetEvent(ctx, id)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (s *EventService) Get(ctx context.Context, actor *domain.Actor, id uuid.UUID) (domain.Event, error) {
	event, err := s.DB.GetEvent(ctx, id)
	if err != nil {
		return domain.Event{}, err
	}
	if event.Status == domain.EventDraft {
		if actor == nil || !canManageEvent(*actor, event) {
			return domain.Event{}, domain.E(domain.ErrNotFound, "event not found")
		}
	}
	return event, nil
}

func (s *EventService) Create(ctx context.Context, actor domain.Actor, in EventInput) (domain.Event, error) {
	if actor.Role == domain.RoleAdmin {
		return domain.Event{}, domain.E(domain.ErrValidation, "create the event as the organizer who will own it")
	}
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return domain.Event{}, err
	}
	if err := validateEvent(in); err != nil {
		return domain.Event{}, err
	}
	category, err := normalizeCategory(in.Category)
	if err != nil {
		return domain.Event{}, err
	}
	event := domain.Event{
		ID:          uuid.New(),
		OrganizerID: orgID,
		Title:       strings.TrimSpace(in.Title),
		Description: strings.TrimSpace(in.Description),
		Category:    category,
		Venue:       strings.TrimSpace(in.Venue),
		StartsAt:    in.StartsAt,
		EndsAt:      in.EndsAt,
		ImageURL:    strings.TrimSpace(in.ImageURL),
		Status:      domain.EventDraft,
	}
	if err := s.DB.CreateEvent(ctx, event); err != nil {
		return domain.Event{}, err
	}
	return s.DB.GetEvent(ctx, event.ID)
}

func (s *EventService) Update(ctx context.Context, actor domain.Actor, id uuid.UUID, in EventInput) (domain.Event, error) {
	event, err := s.DB.GetEvent(ctx, id)
	if err != nil {
		return domain.Event{}, err
	}
	if !canManageEvent(actor, event) {
		return domain.Event{}, domain.E(domain.ErrForbidden, "you cannot modify this event")
	}
	if event.Status == domain.EventCancelled {
		return domain.Event{}, domain.E(domain.ErrConflict, "a cancelled event cannot be edited")
	}
	if err := validateEvent(in); err != nil {
		return domain.Event{}, err
	}
	category, err := normalizeCategory(in.Category)
	if err != nil {
		return domain.Event{}, err
	}
	event.Title = strings.TrimSpace(in.Title)
	event.Description = strings.TrimSpace(in.Description)
	event.Category = category
	event.Venue = strings.TrimSpace(in.Venue)
	event.StartsAt = in.StartsAt
	event.EndsAt = in.EndsAt
	event.ImageURL = strings.TrimSpace(in.ImageURL)
	if err := s.DB.UpdateEvent(ctx, event); err != nil {
		return domain.Event{}, err
	}
	return s.DB.GetEvent(ctx, id)
}

func (s *EventService) Publish(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Event, error) {
	err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		event, err := st.GetEvent(ctx, id)
		if err != nil {
			return err
		}
		if !canManageEvent(actor, event) {
			return domain.E(domain.ErrForbidden, "you cannot publish this event")
		}
		if event.Status != domain.EventDraft {
			return domain.E(domain.ErrConflict, "only a draft event can be published")
		}
		types, err := st.ListTicketTypes(ctx, id)
		if err != nil {
			return err
		}
		if len(types) == 0 {
			return domain.E(domain.ErrValidation, "add a ticket type before publishing")
		}
		return st.SetEventStatus(ctx, id, domain.EventPublished)
	})
	if err != nil {
		return domain.Event{}, err
	}
	return s.DB.GetEvent(ctx, id)
}

func (s *EventService) Cancel(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Event, error) {
	event, err := s.DB.GetEvent(ctx, id)
	if err != nil {
		return domain.Event{}, err
	}
	if !canManageEvent(actor, event) {
		return domain.Event{}, domain.E(domain.ErrForbidden, "you cannot cancel this event")
	}
	if event.Status == domain.EventCancelled {
		return event, nil
	}
	if err := s.DB.SetEventStatus(ctx, id, domain.EventCancelled); err != nil {
		return domain.Event{}, err
	}
	return s.DB.GetEvent(ctx, id)
}

func (s *EventService) ListTicketTypes(ctx context.Context, eventID uuid.UUID) ([]domain.TicketType, error) {
	if _, err := s.DB.GetEvent(ctx, eventID); err != nil {
		return nil, err
	}
	return s.DB.ListTicketTypes(ctx, eventID)
}

func (s *EventService) CreateTicketType(ctx context.Context, actor domain.Actor, eventID uuid.UUID, in TicketTypeInput) (domain.TicketType, error) {
	event, err := s.DB.GetEvent(ctx, eventID)
	if err != nil {
		return domain.TicketType{}, err
	}
	if !canManageEvent(actor, event) {
		return domain.TicketType{}, domain.E(domain.ErrForbidden, "you cannot add tickets to this event")
	}
	if event.Status == domain.EventCancelled {
		return domain.TicketType{}, domain.E(domain.ErrConflict, "a cancelled event cannot gain ticket types")
	}
	if err := validateTicketType(in); err != nil {
		return domain.TicketType{}, err
	}
	ticket := domain.TicketType{
		ID:             uuid.New(),
		EventID:        eventID,
		Name:           strings.TrimSpace(in.Name),
		PriceCents:     in.PriceCents,
		TotalQuantity:  in.TotalQuantity,
		SaleStartsAt:   in.SaleStartsAt,
		SaleEndsAt:     in.SaleEndsAt,
		MaxPerPurchase: in.MaxPerPurchase,
	}
	if err := s.DB.CreateTicketType(ctx, ticket); err != nil {
		if errorsIsConflict(err) {
			return domain.TicketType{}, domain.E(domain.ErrConflict, "this event already has a ticket type with that name")
		}
		return domain.TicketType{}, err
	}
	return s.DB.GetTicketType(ctx, ticket.ID)
}

func (s *EventService) UpdateTicketType(ctx context.Context, actor domain.Actor, id uuid.UUID, in TicketTypeInput) (domain.TicketType, error) {
	current, err := s.DB.GetTicketType(ctx, id)
	if err != nil {
		return domain.TicketType{}, err
	}
	event, err := s.DB.GetEvent(ctx, current.EventID)
	if err != nil {
		return domain.TicketType{}, err
	}
	if !canManageEvent(actor, event) {
		return domain.TicketType{}, domain.E(domain.ErrForbidden, "you cannot change this ticket type")
	}
	if err := validateTicketType(in); err != nil {
		return domain.TicketType{}, err
	}
	if in.TotalQuantity < current.SoldQuantity {
		return domain.TicketType{}, domain.E(domain.ErrConflict, "quantity cannot be lower than the number already sold")
	}
	current.Name = strings.TrimSpace(in.Name)
	current.PriceCents = in.PriceCents
	current.TotalQuantity = in.TotalQuantity
	current.SaleStartsAt = in.SaleStartsAt
	current.SaleEndsAt = in.SaleEndsAt
	current.MaxPerPurchase = in.MaxPerPurchase
	if err := s.DB.UpdateTicketType(ctx, current); err != nil {
		return domain.TicketType{}, err
	}
	return s.DB.GetTicketType(ctx, id)
}

func (s *EventService) CreateStaff(ctx context.Context, actor domain.Actor, kind, email, password, fullName string, eventIDs []uuid.UUID) (domain.StaffAccount, error) {
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return domain.StaffAccount{}, err
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind != domain.RolePOS && kind != domain.RoleScanner {
		return domain.StaffAccount{}, domain.E(domain.ErrValidation, "kind must be pos or scanner")
	}
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	if email == "" || len(password) < 8 || len(fullName) < 2 {
		return domain.StaffAccount{}, domain.E(domain.ErrValidation, "email, password of 8 characters, and full name are required")
	}
	hash, err := bcryptHash(password)
	if err != nil {
		return domain.StaffAccount{}, err
	}
	var created domain.StaffAccount
	err = s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		if err := s.eventsBelongTo(ctx, st, orgID, eventIDs); err != nil {
			return err
		}
		user := domain.User{
			ID: uuid.New(), Email: email, PasswordHash: hash, Role: kind, FullName: fullName, IsActive: true,
		}
		if err := st.CreateUser(ctx, user); err != nil {
			if errorsIsConflict(err) {
				return domain.E(domain.ErrConflict, "email is already registered")
			}
			return err
		}
		created = domain.StaffAccount{
			ID: uuid.New(), UserID: user.ID, OrganizerID: orgID, Kind: kind, Email: email, FullName: fullName, EventIDs: eventIDs,
		}
		if err := st.CreateStaff(ctx, created); err != nil {
			return err
		}
		return st.ReplaceStaffEvents(ctx, created.ID, eventIDs)
	})
	if err != nil {
		return domain.StaffAccount{}, err
	}
	return s.DB.GetStaff(ctx, created.ID)
}

func (s *EventService) ListStaff(ctx context.Context, actor domain.Actor) ([]domain.StaffAccount, error) {
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return nil, err
	}
	return s.DB.ListStaff(ctx, orgID)
}

func (s *EventService) AssignStaff(ctx context.Context, actor domain.Actor, staffID uuid.UUID, eventIDs []uuid.UUID) (domain.StaffAccount, error) {
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return domain.StaffAccount{}, err
	}
	err = s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		staff, err := st.GetStaff(ctx, staffID)
		if err != nil {
			return err
		}
		if staff.OrganizerID != orgID {
			return domain.E(domain.ErrForbidden, "you cannot manage this account")
		}
		if err := s.eventsBelongTo(ctx, st, orgID, eventIDs); err != nil {
			return err
		}
		return st.ReplaceStaffEvents(ctx, staffID, eventIDs)
	})
	if err != nil {
		return domain.StaffAccount{}, err
	}
	return s.DB.GetStaff(ctx, staffID)
}

func (s *EventService) eventsBelongTo(ctx context.Context, st domain.Store, orgID uuid.UUID, eventIDs []uuid.UUID) error {
	seen := map[uuid.UUID]struct{}{}
	for _, id := range eventIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		event, err := st.GetEvent(ctx, id)
		if err != nil {
			return err
		}
		if event.OrganizerID != orgID {
			return domain.E(domain.ErrForbidden, "a staff account can only be assigned to your events")
		}
	}
	return nil
}

func validateEvent(in EventInput) error {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Description) == "" || strings.TrimSpace(in.Venue) == "" {
		return domain.E(domain.ErrValidation, "title, description, and venue are required")
	}
	if _, err := normalizeCategory(in.Category); err != nil {
		return err
	}
	if !in.EndsAt.After(in.StartsAt) {
		return domain.E(domain.ErrValidation, "end time must be after start time")
	}
	return nil
}

func validateTicketType(in TicketTypeInput) error {
	if strings.TrimSpace(in.Name) == "" {
		return domain.E(domain.ErrValidation, "ticket name is required")
	}
	if in.PriceCents < 0 {
		return domain.E(domain.ErrValidation, "price cannot be negative")
	}
	if in.TotalQuantity < 0 {
		return domain.E(domain.ErrValidation, "quantity cannot be negative")
	}
	if in.MaxPerPurchase <= 0 {
		return domain.E(domain.ErrValidation, "maximum per purchase must be at least 1")
	}
	if !in.SaleEndsAt.After(in.SaleStartsAt) {
		return domain.E(domain.ErrValidation, "sale end must be after sale start")
	}
	return nil
}
