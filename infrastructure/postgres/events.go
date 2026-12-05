package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repo) CreateEvent(ctx context.Context, event domain.Event) error {
	row := newEventRecord(event)
	return mapErr(r.orm(ctx).Create(&row).Error, "event not found")
}

func (r *repo) UpdateEvent(ctx context.Context, event domain.Event) error {
	res := r.orm(ctx).Model(&eventRecord{}).Where("id = ?", event.ID).Updates(map[string]any{
		"title": event.Title, "description": event.Description, "category": event.Category,
		"venue": event.Venue, "starts_at": event.StartsAt, "ends_at": event.EndsAt,
		"image_url": optionalText(event.ImageURL), "updated_at": time.Now(),
	})
	return missing(res, "event not found")
}

func (r *repo) GetEvent(ctx context.Context, id uuid.UUID) (domain.Event, error) {
	var row eventRecord
	if err := r.orm(ctx).First(&row, "id = ?", id).Error; err != nil {
		return domain.Event{}, mapErr(err, "event not found")
	}
	remaining, err := r.remainingByEvent(ctx, []uuid.UUID{id})
	if err != nil {
		return domain.Event{}, err
	}
	return row.domain(remaining[id]), nil
}

func (r *repo) ListPublishedEvents(ctx context.Context, filter domain.EventFilter, page shared.Page) ([]domain.Event, int, error) {
	return r.listEvents(ctx, func(q *gorm.DB) *gorm.DB {
		q = q.Where("status = ?", domain.EventPublished)
		if filter.Query != "" {
			q = q.Where("title ILIKE ? ESCAPE '\\'", likeContains(filter.Query))
		}
		if filter.Category != "" {
			q = q.Where("category = ?", filter.Category)
		}
		if filter.From != nil {
			q = q.Where("starts_at >= ?", *filter.From)
		}
		if filter.To != nil {
			q = q.Where("starts_at <= ?", *filter.To)
		}
		return q
	}, page)
}

func (r *repo) ListOrganizerEvents(ctx context.Context, organizerID uuid.UUID, page shared.Page) ([]domain.Event, int, error) {
	return r.listEvents(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("organizer_id = ?", organizerID)
	}, page)
}

func (r *repo) ListAllEvents(ctx context.Context, page shared.Page) ([]domain.Event, int, error) {
	return r.listEvents(ctx, func(q *gorm.DB) *gorm.DB { return q }, page)
}

func (r *repo) listEvents(ctx context.Context, scope func(*gorm.DB) *gorm.DB, page shared.Page) ([]domain.Event, int, error) {
	base := scope(r.orm(ctx).Model(&eventRecord{}))
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []eventRecord
	if err := scope(r.orm(ctx).Model(&eventRecord{})).Order("starts_at ASC").Limit(page.Size).Offset(page.Offset()).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	remaining, err := r.remainingByEvent(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Event, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain(remaining[row.ID]))
	}
	return out, int(total), nil
}

func (r *repo) remainingByEvent(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int, error) {
	out := map[uuid.UUID]int{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		EventID   uuid.UUID
		Remaining int
	}
	err := r.orm(ctx).Model(&ticketTypeRecord{}).
		Select("event_id, COALESCE(SUM(total_quantity - sold_quantity), 0) AS remaining").
		Where("event_id IN ?", ids).
		Group("event_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.EventID] = row.Remaining
	}
	return out, nil
}

func (r *repo) SetEventStatus(ctx context.Context, id uuid.UUID, status string) error {
	res := r.orm(ctx).Model(&eventRecord{}).Where("id = ?", id).Updates(map[string]any{
		"status": status, "updated_at": time.Now(),
	})
	return missing(res, "event not found")
}

func (r *repo) CreateTicketType(ctx context.Context, ticket domain.TicketType) error {
	row := ticketTypeRecord{
		ID: ticket.ID, EventID: ticket.EventID, Name: ticket.Name, PriceCents: ticket.PriceCents,
		TotalQuantity: ticket.TotalQuantity, SaleStartsAt: ticket.SaleStartsAt, SaleEndsAt: ticket.SaleEndsAt,
		MaxPerPurchase: ticket.MaxPerPurchase,
	}
	return mapErr(r.orm(ctx).Create(&row).Error, "ticket type not found")
}

func (r *repo) UpdateTicketType(ctx context.Context, ticket domain.TicketType) error {
	res := r.orm(ctx).Model(&ticketTypeRecord{}).
		Where("id = ? AND ? >= sold_quantity", ticket.ID, ticket.TotalQuantity).
		Updates(map[string]any{
			"name": ticket.Name, "price_cents": ticket.PriceCents, "total_quantity": ticket.TotalQuantity,
			"sale_starts_at": ticket.SaleStartsAt, "sale_ends_at": ticket.SaleEndsAt,
			"max_per_purchase": ticket.MaxPerPurchase, "updated_at": time.Now(),
		})
	if res.Error != nil {
		return mapErr(res.Error, "ticket type not found")
	}
	if res.RowsAffected == 0 {
		if _, err := r.GetTicketType(ctx, ticket.ID); err != nil {
			return err
		}
		return domain.E(domain.ErrConflict, "quantity cannot be lower than the number already sold")
	}
	return nil
}

func (r *repo) GetTicketType(ctx context.Context, id uuid.UUID) (domain.TicketType, error) {
	var row ticketTypeRecord
	err := r.orm(ctx).First(&row, "id = ?", id).Error
	if err != nil {
		return domain.TicketType{}, mapErr(err, "ticket type not found")
	}
	return row.domain(), nil
}

func (r *repo) ListTicketTypes(ctx context.Context, eventID uuid.UUID) ([]domain.TicketType, error) {
	var rows []ticketTypeRecord
	err := r.orm(ctx).Where("event_id = ?", eventID).Order("price_cents, name").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.TicketType, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain())
	}
	return out, nil
}

func (r *repo) LockTicketType(ctx context.Context, id uuid.UUID) (domain.TicketType, error) {
	var row ticketTypeRecord
	err := r.orm(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, "id = ?", id).Error
	if err != nil {
		return domain.TicketType{}, mapErr(err, "ticket type not found")
	}
	return row.domain(), nil
}

func (r *repo) SetSoldQuantity(ctx context.Context, id uuid.UUID, sold int) error {
	res := r.orm(ctx).Model(&ticketTypeRecord{}).
		Where("id = ? AND ? >= 0 AND ? <= total_quantity", id, sold, sold).
		Updates(map[string]any{"sold_quantity": sold, "updated_at": time.Now()})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.E(domain.ErrSoldOut, "not enough tickets remain")
	}
	return nil
}

func likeContains(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return "%" + value + "%"
}
