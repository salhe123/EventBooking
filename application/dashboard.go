package application

import (
	"context"

	"github.com/salhe123/EventBooking/domain"
)

type DashboardService struct {
	DB domain.Store
}

func (s *DashboardService) For(ctx context.Context, actor domain.Actor) (any, error) {
	switch actor.Role {
	case domain.RoleAdmin:
		return s.DB.AdminDashboard(ctx)
	case domain.RoleOrganizer:
		orgID, err := approvedOrganizerID(actor)
		if err != nil {
			return nil, err
		}
		return s.DB.OrganizerDashboard(ctx, orgID)
	case domain.RoleAttendee:
		bookings, tickets, err := s.DB.AttendeeStats(ctx, actor.UserID)
		if err != nil {
			return nil, err
		}
		return domain.RoleDashboard{Role: actor.Role, Bookings: bookings, Tickets: tickets}, nil
	case domain.RolePOS:
		if actor.StaffID == nil {
			return nil, domain.E(domain.ErrForbidden, "point-of-sale account is incomplete")
		}
		sales, cents, err := s.DB.POSStats(ctx, *actor.StaffID)
		if err != nil {
			return nil, err
		}
		return domain.RoleDashboard{Role: actor.Role, Sales: sales, SalesCents: cents}, nil
	case domain.RoleScanner:
		if actor.StaffID == nil {
			return nil, domain.E(domain.ErrForbidden, "scanner account is incomplete")
		}
		n, err := s.DB.ScannerStats(ctx, *actor.StaffID)
		if err != nil {
			return nil, err
		}
		return domain.RoleDashboard{Role: actor.Role, CheckIns: n}, nil
	default:
		return nil, domain.E(domain.ErrForbidden, "unknown role")
	}
}
