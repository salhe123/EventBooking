package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
)

func (r *repo) CreateUser(ctx context.Context, user domain.User) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, role, full_name, is_active)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		user.ID.String(), strings.ToLower(user.Email), user.PasswordHash, user.Role, user.FullName, user.IsActive)
	if err != nil {
		return mapErr(err, "user not found")
	}
	return nil
}

func (r *repo) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return scanUser(r.q.QueryRow(ctx, userSelect+` WHERE id=$1`, id.String()))
}

func (r *repo) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	return scanUser(r.q.QueryRow(ctx, userSelect+` WHERE lower(email)=lower($1)`, email))
}

func (r *repo) UpdateUserName(ctx context.Context, id uuid.UUID, name string) error {
	tag, err := r.q.Exec(ctx, `UPDATE users SET full_name=$2, updated_at=now() WHERE id=$1`, id.String(), name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrNotFound, "user not found")
	}
	return nil
}

const userSelect = `SELECT id::text, email, password_hash, role, full_name, is_active, created_at FROM users`

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	var id string
	err := row.Scan(&id, &u.Email, &u.PasswordHash, &u.Role, &u.FullName, &u.IsActive, &u.CreatedAt)
	if err != nil {
		return domain.User{}, mapErr(err, "user not found")
	}
	u.ID, err = uuid.Parse(id)
	if err != nil {
		return domain.User{}, err
	}
	return u, nil
}

func (r *repo) CreateOrganizer(ctx context.Context, profile domain.OrganizerProfile) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO organizer_profiles (id, user_id, display_name, status)
		VALUES ($1, $2, $3, $4)`,
		profile.ID.String(), profile.UserID.String(), profile.DisplayName, profile.Status)
	return mapErr(err, "organizer not found")
}

func (r *repo) GetOrganizerByID(ctx context.Context, id uuid.UUID) (domain.OrganizerProfile, error) {
	return scanOrganizer(r.q.QueryRow(ctx, organizerSelect+` WHERE id=$1`, id.String()))
}

func (r *repo) GetOrganizerByUserID(ctx context.Context, userID uuid.UUID) (domain.OrganizerProfile, error) {
	return scanOrganizer(r.q.QueryRow(ctx, organizerSelect+` WHERE user_id=$1`, userID.String()))
}

func (r *repo) ListOrganizers(ctx context.Context, page shared.Page) ([]domain.OrganizerProfile, int, error) {
	var total int
	if err := r.q.QueryRow(ctx, `SELECT count(*) FROM organizer_profiles`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.q.Query(ctx, organizerSelect+` ORDER BY created_at DESC LIMIT $1 OFFSET $2`, page.Size, page.Offset())
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.OrganizerProfile{}
	for rows.Next() {
		item, err := scanOrganizer(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	return out, total, rows.Err()
}

func (r *repo) UpdateOrganizerStatus(ctx context.Context, id uuid.UUID, status string, reviewer uuid.UUID, note string) error {
	tag, err := r.q.Exec(ctx, `
		UPDATE organizer_profiles
		SET status=$2, reviewed_by=$3, review_note=$4, updated_at=now()
		WHERE id=$1`, id.String(), status, reviewer.String(), note)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.E(domain.ErrNotFound, "organizer not found")
	}
	return nil
}

func (r *repo) LockOrganizer(ctx context.Context, id uuid.UUID) error {
	var found string
	err := r.q.QueryRow(ctx, `SELECT id::text FROM organizer_profiles WHERE id=$1 FOR UPDATE`, id.String()).Scan(&found)
	return mapErr(err, "organizer not found")
}

const organizerSelect = `
	SELECT id::text, user_id::text, display_name, status, reviewed_by::text, COALESCE(review_note, ''), created_at
	FROM organizer_profiles`

func scanOrganizer(row pgx.Row) (domain.OrganizerProfile, error) {
	var p domain.OrganizerProfile
	var id, userID string
	var reviewer *string
	err := row.Scan(&id, &userID, &p.DisplayName, &p.Status, &reviewer, &p.ReviewNote, &p.CreatedAt)
	if err != nil {
		return domain.OrganizerProfile{}, mapErr(err, "organizer not found")
	}
	p.ID, err = uuid.Parse(id)
	if err != nil {
		return domain.OrganizerProfile{}, err
	}
	p.UserID, err = uuid.Parse(userID)
	if err != nil {
		return domain.OrganizerProfile{}, err
	}
	if reviewer != nil && *reviewer != "" {
		rev, err := uuid.Parse(*reviewer)
		if err != nil {
			return domain.OrganizerProfile{}, err
		}
		p.ReviewedBy = &rev
	}
	return p, nil
}
