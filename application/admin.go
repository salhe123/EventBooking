package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
)

type AdminService struct {
	DB domain.Store
}

func (s *AdminService) requireAdmin(actor domain.Actor) error {
	if actor.Role != domain.RoleAdmin {
		return domain.E(domain.ErrForbidden, "administrator access is required")
	}
	return nil
}

func (s *AdminService) ListOrganizers(ctx context.Context, actor domain.Actor, page shared.Page) ([]domain.OrganizerProfile, int, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, 0, err
	}
	return s.DB.ListOrganizers(ctx, page)
}

func (s *AdminService) Balances(ctx context.Context, actor domain.Actor, page shared.Page) ([]domain.OrganizerBalance, int, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, 0, err
	}
	return s.DB.ListOrganizerBalances(ctx, page)
}

func (s *AdminService) Ledger(ctx context.Context, actor domain.Actor, organizerID *uuid.UUID, page shared.Page) ([]domain.LedgerLine, int, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, 0, err
	}
	if organizerID == nil {
		return s.DB.ListAllLedger(ctx, page)
	}
	if _, err := s.DB.GetOrganizerByID(ctx, *organizerID); err != nil {
		return nil, 0, err
	}
	return s.DB.ListLedger(ctx, *organizerID, page)
}

func (s *AdminService) ReviewOrganizer(ctx context.Context, actor domain.Actor, id uuid.UUID, approve bool, note string) (domain.OrganizerProfile, error) {
	if err := s.requireAdmin(actor); err != nil {
		return domain.OrganizerProfile{}, err
	}
	status := domain.OrganizerRejected
	if approve {
		status = domain.OrganizerApproved
	}
	if err := s.DB.UpdateOrganizerStatus(ctx, id, status, actor.UserID, note); err != nil {
		return domain.OrganizerProfile{}, err
	}
	return s.DB.GetOrganizerByID(ctx, id)
}

func (s *AdminService) GetSettings(ctx context.Context, actor domain.Actor) (domain.Settings, error) {
	if err := s.requireAdmin(actor); err != nil {
		return domain.Settings{}, err
	}
	return s.DB.GetSettings(ctx)
}

func (s *AdminService) UpdateFee(ctx context.Context, actor domain.Actor, feeBps int) (domain.Settings, error) {
	if err := s.requireAdmin(actor); err != nil {
		return domain.Settings{}, err
	}
	if feeBps < 0 || feeBps > 10000 {
		return domain.Settings{}, domain.E(domain.ErrValidation, "fee_bps must be between 0 and 10000")
	}
	if err := s.DB.UpdateFee(ctx, feeBps); err != nil {
		return domain.Settings{}, err
	}
	return s.DB.GetSettings(ctx)
}
