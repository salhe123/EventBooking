package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
)

const eventCols = `
	e.id::text, e.organizer_id::text, e.title, e.description, e.category, e.venue,
	e.starts_at, e.ends_at, e.image_url, e.status, e.created_at, e.updated_at,
	COALESCE(SUM(tt.total_quantity - tt.sold_quantity), 0)::int`

const eventFrom = `
	FROM events e
	LEFT JOIN ticket_types tt ON tt.event_id = e.id`

func (r *repo) CreateEvent(ctx context.Context, event domain.Event) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO events (id, organizer_id, title, description, category, venue, starts_at, ends_at, image_url, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		event.ID.String(), event.OrganizerID.String(), event.Title, event.Description, event.Category,
		event.Venue, event.StartsAt, event.EndsAt, nullString(event.ImageURL), event.Status)
	return mapErr(err, "event not found")
}

func (r *repo) UpdateEvent(ctx context.Context, event domain.Event) error {
	tag, err := r.q.Exec(ctx, `
		UPDATE events
		SET title=$2, description=$3, category=$4, venue=$5, starts_at=$6, ends_at=$7, image_url=$8, updated_at=now()
		WHERE id=$1`,
		event.ID.String(), event.Title, event.Description, event.Category, event.Venue,
		event.StartsAt, event.EndsAt, nullString(event.ImageURL))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrNotFound, "event not found")
	}
	return nil
}

func (r *repo) GetEvent(ctx context.Context, id uuid.UUID) (domain.Event, error) {
	row := r.q.QueryRow(ctx, `SELECT `+eventCols+eventFrom+` WHERE e.id=$1 GROUP BY e.id`, id.String())
	return scanEvent(row)
}

func (r *repo) ListPublishedEvents(ctx context.Context, filter domain.EventFilter, page shared.Page) ([]domain.Event, int, error) {
	where, args := publishedWhere(filter)
	return r.listEvents(ctx, where, args, page)
}

func (r *repo) ListOrganizerEvents(ctx context.Context, organizerID uuid.UUID, page shared.Page) ([]domain.Event, int, error) {
	return r.listEvents(ctx, `WHERE e.organizer_id=$1`, []any{organizerID.String()}, page)
}

func (r *repo) ListAllEvents(ctx context.Context, page shared.Page) ([]domain.Event, int, error) {
	return r.listEvents(ctx, ``, nil, page)
}

func (r *repo) listEvents(ctx context.Context, where string, args []any, page shared.Page) ([]domain.Event, int, error) {
	var total int
	countSQL := `SELECT count(*) FROM events e ` + where
	if err := r.q.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := len(args) + 1
	offset := len(args) + 2
	query := `SELECT ` + eventCols + eventFrom + ` ` + where + ` GROUP BY e.id ORDER BY e.starts_at ASC LIMIT $` + itoa(limit) + ` OFFSET $` + itoa(offset)
	args = append(args, page.Size, page.Offset())
	rows, err := r.q.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.Event{}
	for rows.Next() {
		item, err := scanEvent(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	return out, total, rows.Err()
}

func publishedWhere(filter domain.EventFilter) (string, []any) {
	parts := []string{`e.status = 'published'`}
	args := []any{}
	if filter.Query != "" {
		args = append(args, likeContains(filter.Query))
		parts = append(parts, `e.title ILIKE $`+itoa(len(args))+` ESCAPE '\'`)
	}
	if filter.Category != "" {
		args = append(args, filter.Category)
		parts = append(parts, `e.category = $`+itoa(len(args)))
	}
	if filter.From != nil {
		args = append(args, *filter.From)
		parts = append(parts, `e.starts_at >= $`+itoa(len(args)))
	}
	if filter.To != nil {
		args = append(args, *filter.To)
		parts = append(parts, `e.starts_at <= $`+itoa(len(args)))
	}
	return `WHERE ` + strings.Join(parts, ` AND `), args
}

func (r *repo) SetEventStatus(ctx context.Context, id uuid.UUID, status string) error {
	tag, err := r.q.Exec(ctx, `UPDATE events SET status=$2, updated_at=now() WHERE id=$1`, id.String(), status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrNotFound, "event not found")
	}
	return nil
}

func scanEvent(row pgx.Row) (domain.Event, error) {
	var e domain.Event
	var id, org string
	var image *string
	err := row.Scan(&id, &org, &e.Title, &e.Description, &e.Category, &e.Venue, &e.StartsAt, &e.EndsAt,
		&image, &e.Status, &e.CreatedAt, &e.UpdatedAt, &e.TicketsRemaining)
	if err != nil {
		return domain.Event{}, mapErr(err, "event not found")
	}
	e.ID, err = uuid.Parse(id)
	if err != nil {
		return domain.Event{}, err
	}
	e.OrganizerID, err = uuid.Parse(org)
	if err != nil {
		return domain.Event{}, err
	}
	if image != nil {
		e.ImageURL = *image
	}
	return e, nil
}

func (r *repo) CreateTicketType(ctx context.Context, ticket domain.TicketType) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO ticket_types (id, event_id, name, price_cents, total_quantity, sold_quantity, sale_starts_at, sale_ends_at, max_per_purchase)
		VALUES ($1,$2,$3,$4,$5,0,$6,$7,$8)`,
		ticket.ID.String(), ticket.EventID.String(), ticket.Name, ticket.PriceCents, ticket.TotalQuantity,
		ticket.SaleStartsAt, ticket.SaleEndsAt, ticket.MaxPerPurchase)
	return mapErr(err, "ticket type not found")
}

func (r *repo) UpdateTicketType(ctx context.Context, ticket domain.TicketType) error {
	tag, err := r.q.Exec(ctx, `
		UPDATE ticket_types
		SET name=$2, price_cents=$3, total_quantity=$4, sale_starts_at=$5, sale_ends_at=$6, max_per_purchase=$7, updated_at=now()
		WHERE id=$1 AND $4 >= sold_quantity`,
		ticket.ID.String(), ticket.Name, ticket.PriceCents, ticket.TotalQuantity, ticket.SaleStartsAt, ticket.SaleEndsAt, ticket.MaxPerPurchase)
	if err != nil {
		return mapErr(err, "ticket type not found")
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrConflict, "quantity cannot be lower than the number already sold")
	}
	return nil
}

func (r *repo) GetTicketType(ctx context.Context, id uuid.UUID) (domain.TicketType, error) {
	return scanTicketType(r.q.QueryRow(ctx, ticketSelect+` WHERE id=$1`, id.String()))
}

func (r *repo) ListTicketTypes(ctx context.Context, eventID uuid.UUID) ([]domain.TicketType, error) {
	rows, err := r.q.Query(ctx, ticketSelect+` WHERE event_id=$1 ORDER BY price_cents, name`, eventID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.TicketType{}
	for rows.Next() {
		item, err := scanTicketType(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *repo) LockTicketType(ctx context.Context, id uuid.UUID) (domain.TicketType, error) {
	return scanTicketType(r.q.QueryRow(ctx, ticketSelect+` WHERE id=$1 FOR UPDATE`, id.String()))
}

func (r *repo) SetSoldQuantity(ctx context.Context, id uuid.UUID, sold int) error {
	tag, err := r.q.Exec(ctx, `
		UPDATE ticket_types
		SET sold_quantity=$2, updated_at=now()
		WHERE id=$1 AND $2 >= 0 AND $2 <= total_quantity`, id.String(), sold)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrSoldOut, "not enough tickets remain")
	}
	return nil
}

const ticketSelect = `
	SELECT id::text, event_id::text, name, price_cents, total_quantity, sold_quantity,
	       sale_starts_at, sale_ends_at, max_per_purchase
	FROM ticket_types`

func scanTicketType(row pgx.Row) (domain.TicketType, error) {
	var t domain.TicketType
	var id, eventID string
	err := row.Scan(&id, &eventID, &t.Name, &t.PriceCents, &t.TotalQuantity, &t.SoldQuantity, &t.SaleStartsAt, &t.SaleEndsAt, &t.MaxPerPurchase)
	if err != nil {
		return domain.TicketType{}, mapErr(err, "ticket type not found")
	}
	t.ID, err = uuid.Parse(id)
	if err != nil {
		return domain.TicketType{}, err
	}
	t.EventID, err = uuid.Parse(eventID)
	if err != nil {
		return domain.TicketType{}, err
	}
	t.Remaining = t.TotalQuantity - t.SoldQuantity
	return t, nil
}

func nullString(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func likeContains(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return "%" + s + "%"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
