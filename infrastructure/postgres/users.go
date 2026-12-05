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

func (r *repo) CreateUser(ctx context.Context, user domain.User) error {
	row := userRecord{
		ID: user.ID, Email: strings.ToLower(user.Email), PasswordHash: user.PasswordHash,
		Role: user.Role, FullName: user.FullName, IsActive: user.IsActive,
	}
	return mapErr(r.orm(ctx).Create(&row).Error, "user not found")
}

func (r *repo) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	var row userRecord
	err := r.orm(ctx).First(&row, "id = ?", id).Error
	if err != nil {
		return domain.User{}, mapErr(err, "user not found")
	}
	return row.domain(), nil
}

func (r *repo) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	var row userRecord
	err := r.orm(ctx).Where("lower(email) = lower(?)", email).First(&row).Error
	if err != nil {
		return domain.User{}, mapErr(err, "user not found")
	}
	return row.domain(), nil
}

func (r *repo) UpdateUserName(ctx context.Context, id uuid.UUID, name string) error {
	res := r.orm(ctx).Model(&userRecord{}).Where("id = ?", id).Updates(map[string]any{
		"full_name": name, "updated_at": time.Now(),
	})
	return missing(res, "user not found")
}

func (r *repo) CreateOrganizer(ctx context.Context, profile domain.OrganizerProfile) error {
	row := organizerRecord{
		ID: profile.ID, UserID: profile.UserID, DisplayName: profile.DisplayName, Status: profile.Status,
	}
	return mapErr(r.orm(ctx).Create(&row).Error, "organizer not found")
}

func (r *repo) GetOrganizerByID(ctx context.Context, id uuid.UUID) (domain.OrganizerProfile, error) {
	var row organizerRecord
	err := r.orm(ctx).First(&row, "id = ?", id).Error
	if err != nil {
		return domain.OrganizerProfile{}, mapErr(err, "organizer not found")
	}
	return row.domain(), nil
}

func (r *repo) GetOrganizerByUserID(ctx context.Context, userID uuid.UUID) (domain.OrganizerProfile, error) {
	var row organizerRecord
	err := r.orm(ctx).Where("user_id = ?", userID).First(&row).Error
	if err != nil {
		return domain.OrganizerProfile{}, mapErr(err, "organizer not found")
	}
	return row.domain(), nil
}

func (r *repo) ListOrganizers(ctx context.Context, page shared.Page) ([]domain.OrganizerProfile, int, error) {
	base := r.orm(ctx).Model(&organizerRecord{})
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []organizerRecord
	err := r.orm(ctx).Order("created_at DESC").Limit(page.Size).Offset(page.Offset()).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.OrganizerProfile, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.domain())
	}
	return out, int(total), nil
}

func (r *repo) UpdateOrganizerStatus(ctx context.Context, id uuid.UUID, status string, reviewer uuid.UUID, note string) error {
	res := r.orm(ctx).Model(&organizerRecord{}).Where("id = ?", id).Updates(map[string]any{
		"status": status, "reviewed_by": reviewer, "review_note": note, "updated_at": time.Now(),
	})
	return missing(res, "organizer not found")
}

func (r *repo) LockOrganizer(ctx context.Context, id uuid.UUID) error {
	var row organizerRecord
	err := r.orm(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, "id = ?", id).Error
	return mapErr(err, "organizer not found")
}
