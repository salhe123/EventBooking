package application

import (
	"strings"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
)

func canManageEvent(actor domain.Actor, event domain.Event) bool {
	if actor.Role == domain.RoleAdmin {
		return true
	}
	return actor.Role == domain.RoleOrganizer &&
		actor.OrganizerStatus == domain.OrganizerApproved &&
		actor.OrganizerID != nil &&
		*actor.OrganizerID == event.OrganizerID
}

func approvedOrganizerID(actor domain.Actor) (uuid.UUID, error) {
	if actor.Role != domain.RoleOrganizer || actor.OrganizerStatus != domain.OrganizerApproved || actor.OrganizerID == nil {
		return uuid.Nil, domain.E(domain.ErrForbidden, "an approved organizer account is required")
	}
	return *actor.OrganizerID, nil
}

var categories = map[string]struct{}{
	"concert": {}, "conference": {}, "workshop": {}, "sports": {}, "other": {},
}

func normalizeCategory(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if _, ok := categories[value]; !ok {
		return "", domain.E(domain.ErrValidation, "category must be concert, conference, workshop, sports, or other")
	}
	return value, nil
}
