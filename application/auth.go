package application

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenIssuer interface {
	Issue(userID uuid.UUID) (string, error)
	Parse(token string) (uuid.UUID, error)
}

type AuthService struct {
	DB        domain.Store
	TX        domain.Transactor
	Passwords PasswordHasher
	Tokens    TokenIssuer
}

type Session struct {
	Token string    `json:"token"`
	Me    domain.Me `json:"user"`
}

func (s *AuthService) Register(ctx context.Context, email, password, fullName, role, displayName string) (domain.Me, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	role = strings.ToLower(strings.TrimSpace(role))
	if email == "" || !strings.Contains(email, "@") {
		return domain.Me{}, domain.E(domain.ErrValidation, "a valid email is required")
	}
	if len(password) < 8 {
		return domain.Me{}, domain.E(domain.ErrValidation, "password must be at least 8 characters")
	}
	if len(fullName) < 2 {
		return domain.Me{}, domain.E(domain.ErrValidation, "full name is required")
	}
	if role != domain.RoleAttendee && role != domain.RoleOrganizer {
		return domain.Me{}, domain.E(domain.ErrValidation, "role must be attendee or organizer")
	}
	if role == domain.RoleOrganizer && strings.TrimSpace(displayName) == "" {
		displayName = fullName
	}
	hash, err := s.Passwords.Hash(password)
	if err != nil {
		return domain.Me{}, err
	}
	user := domain.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		FullName:     fullName,
		IsActive:     true,
	}
	var profile *domain.OrganizerProfile
	err = s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		if err := st.CreateUser(ctx, user); err != nil {
			if errors.Is(err, domain.ErrConflict) {
				return domain.E(domain.ErrConflict, "email is already registered")
			}
			return err
		}
		if role != domain.RoleOrganizer {
			return nil
		}
		created := domain.OrganizerProfile{
			ID:          uuid.New(),
			UserID:      user.ID,
			DisplayName: strings.TrimSpace(displayName),
			Status:      domain.OrganizerPending,
		}
		if err := st.CreateOrganizer(ctx, created); err != nil {
			return err
		}
		profile = &created
		return nil
	})
	if err != nil {
		return domain.Me{}, err
	}
	return domain.Me{User: user, Organizer: profile}, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (Session, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.DB.GetUserByEmail(ctx, email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return Session{}, err
	}
	hash := user.PasswordHash
	if err != nil {
		hash = passwordTimingHash()
	}
	if err != nil || !user.IsActive || s.Passwords.Compare(hash, password) != nil {
		return Session{}, domain.E(domain.ErrUnauthorized, "invalid email or password")
	}
	token, err := s.Tokens.Issue(user.ID)
	if err != nil {
		return Session{}, err
	}
	me, err := s.Me(ctx, user.ID)
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, Me: me}, nil
}

func (s *AuthService) Me(ctx context.Context, userID uuid.UUID) (domain.Me, error) {
	user, err := s.DB.GetUserByID(ctx, userID)
	if err != nil {
		return domain.Me{}, err
	}
	if !user.IsActive {
		return domain.Me{}, domain.E(domain.ErrUnauthorized, "account is inactive")
	}
	me := domain.Me{User: user}
	if user.Role == domain.RoleOrganizer {
		profile, err := s.DB.GetOrganizerByUserID(ctx, user.ID)
		if err != nil {
			return domain.Me{}, err
		}
		me.Organizer = &profile
	}
	if user.Role == domain.RolePOS || user.Role == domain.RoleScanner {
		staff, err := s.DB.GetStaffByUserID(ctx, user.ID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return domain.Me{}, err
		}
		if err == nil {
			me.Staff = &staff
		}
	}
	return me, nil
}

func (s *AuthService) Actor(ctx context.Context, userID uuid.UUID) (domain.Actor, error) {
	me, err := s.Me(ctx, userID)
	if err != nil {
		return domain.Actor{}, err
	}
	actor := domain.Actor{
		UserID:   me.ID,
		Email:    me.Email,
		Role:     me.Role,
		FullName: me.FullName,
	}
	if me.Organizer != nil {
		actor.OrganizerID = &me.Organizer.ID
		actor.OrganizerStatus = me.Organizer.Status
	}
	if me.Staff != nil {
		actor.StaffID = &me.Staff.ID
		actor.OrganizerID = &me.Staff.OrganizerID
	}
	return actor, nil
}

func (s *AuthService) UpdateProfile(ctx context.Context, actor domain.Actor, fullName string) (domain.Me, error) {
	fullName = strings.TrimSpace(fullName)
	if len(fullName) < 2 {
		return domain.Me{}, domain.E(domain.ErrValidation, "full name is required")
	}
	if err := s.DB.UpdateUserName(ctx, actor.UserID, fullName); err != nil {
		return domain.Me{}, err
	}
	return s.Me(ctx, actor.UserID)
}

func (s *AuthService) EnsureAdmin(ctx context.Context, email, password string) error {
	if email == "" || password == "" {
		return nil
	}
	_, err := s.DB.GetUserByEmail(ctx, email)
	if err == nil {
		return nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	if len(password) < 8 {
		return domain.E(domain.ErrValidation, "admin password must be at least 8 characters")
	}
	hash, err := s.Passwords.Hash(password)
	if err != nil {
		return err
	}
	return s.DB.CreateUser(ctx, domain.User{
		ID:           uuid.New(),
		Email:        strings.ToLower(email),
		PasswordHash: hash,
		Role:         domain.RoleAdmin,
		FullName:     "Platform Administrator",
		IsActive:     true,
	})
}
