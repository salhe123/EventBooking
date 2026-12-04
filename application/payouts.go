package application

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
)

type PayoutService struct {
	DB domain.Store
	TX domain.Transactor
}

type PayoutAccountInput struct {
	Label         string `json:"label"`
	AccountName   string `json:"account_name"`
	AccountNumber string `json:"account_number"`
	BankName      string `json:"bank_name"`
}

func (s *PayoutService) Balance(ctx context.Context, actor domain.Actor) (domain.Balance, error) {
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return domain.Balance{}, err
	}
	totals, err := s.DB.OrganizerTotals(ctx, orgID)
	if err != nil {
		return domain.Balance{}, err
	}
	return balanceFrom(totals), nil
}

func (s *PayoutService) CreateAccount(ctx context.Context, actor domain.Actor, in PayoutAccountInput) (domain.PayoutAccount, error) {
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return domain.PayoutAccount{}, err
	}
	in.Label = strings.TrimSpace(in.Label)
	in.AccountName = strings.TrimSpace(in.AccountName)
	in.AccountNumber = strings.TrimSpace(in.AccountNumber)
	in.BankName = strings.TrimSpace(in.BankName)
	if in.Label == "" || in.AccountName == "" || in.AccountNumber == "" || in.BankName == "" {
		return domain.PayoutAccount{}, domain.E(domain.ErrValidation, "label, account name, account number, and bank are required")
	}
	account := domain.PayoutAccount{
		ID: uuid.New(), OrganizerID: orgID, Label: in.Label, AccountName: in.AccountName,
		AccountNumber: in.AccountNumber, BankName: in.BankName,
	}
	if err := s.DB.CreatePayoutAccount(ctx, account); err != nil {
		return domain.PayoutAccount{}, err
	}
	return s.DB.GetPayoutAccount(ctx, account.ID)
}

func (s *PayoutService) ListAccounts(ctx context.Context, actor domain.Actor) ([]domain.PayoutAccount, error) {
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return nil, err
	}
	return s.DB.ListPayoutAccounts(ctx, orgID)
}

func (s *PayoutService) Request(ctx context.Context, actor domain.Actor, accountID uuid.UUID, amountCents int64) (domain.PayoutRequest, error) {
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return domain.PayoutRequest{}, err
	}
	if amountCents <= 0 {
		return domain.PayoutRequest{}, domain.E(domain.ErrValidation, "payout amount must be greater than zero")
	}
	var created domain.PayoutRequest
	err = s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		if err := st.LockOrganizer(ctx, orgID); err != nil {
			return err
		}
		account, err := st.GetPayoutAccount(ctx, accountID)
		if err != nil {
			return err
		}
		if account.OrganizerID != orgID {
			return domain.E(domain.ErrForbidden, "that payout account belongs to another organizer")
		}
		totals, err := st.OrganizerTotals(ctx, orgID)
		if err != nil {
			return err
		}
		if amountCents > totals.Available() {
			return domain.E(domain.ErrInsufficientBalance, "payout amount is higher than the available balance")
		}
		created = domain.PayoutRequest{
			ID: uuid.New(), OrganizerID: orgID, PayoutAccountID: accountID,
			AmountCents: amountCents, Status: domain.PayoutPending,
		}
		return st.CreatePayout(ctx, created)
	})
	if err != nil {
		return domain.PayoutRequest{}, err
	}
	return s.reloadPayout(ctx, created.ID)
}

func (s *PayoutService) Ledger(ctx context.Context, actor domain.Actor, page shared.Page) ([]domain.LedgerLine, int, error) {
	orgID, err := approvedOrganizerID(actor)
	if err != nil {
		return nil, 0, err
	}
	return s.DB.ListLedger(ctx, orgID, page)
}

func (s *PayoutService) List(ctx context.Context, actor domain.Actor, page shared.Page) ([]domain.PayoutRequest, int, error) {
	switch actor.Role {
	case domain.RoleAdmin:
		return s.DB.ListPayouts(ctx, nil, page)
	case domain.RoleOrganizer:
		orgID, err := approvedOrganizerID(actor)
		if err != nil {
			return nil, 0, err
		}
		return s.DB.ListPayouts(ctx, &orgID, page)
	default:
		return nil, 0, domain.E(domain.ErrForbidden, "you cannot view payout requests")
	}
}

func (s *PayoutService) Decide(ctx context.Context, actor domain.Actor, id uuid.UUID, approve bool, note string) (domain.PayoutRequest, error) {
	if actor.Role != domain.RoleAdmin {
		return domain.PayoutRequest{}, domain.E(domain.ErrForbidden, "only an administrator can review payouts")
	}
	err := s.TX.WithinTx(ctx, func(ctx context.Context, st domain.Store) error {
		preview, err := st.GetPayout(ctx, id)
		if err != nil {
			return err
		}
		if err := st.LockOrganizer(ctx, preview.OrganizerID); err != nil {
			return err
		}
		payout, err := st.LockPayout(ctx, id)
		if err != nil {
			return err
		}
		if payout.Status != domain.PayoutPending {
			return domain.E(domain.ErrConflict, "payout request is no longer pending")
		}
		status := domain.PayoutRejected
		if approve {
			status = domain.PayoutApproved
		}
		if err := st.SetPayoutStatus(ctx, id, status, actor.UserID, strings.TrimSpace(note)); err != nil {
			return err
		}
		if !approve {
			return nil
		}
		return st.AddLedger(ctx, domain.LedgerEntry{
			ID: uuid.New(), OrganizerID: payout.OrganizerID, PayoutRequestID: &payout.ID,
			EntryType: domain.LedgerPayout, Direction: domain.Debit, AmountCents: payout.AmountCents,
		})
	})
	if err != nil {
		return domain.PayoutRequest{}, err
	}
	return s.reloadPayout(ctx, id)
}

func (s *PayoutService) reloadPayout(ctx context.Context, id uuid.UUID) (domain.PayoutRequest, error) {
	return s.DB.GetPayout(ctx, id)
}

func balanceFrom(totals domain.MoneyTotals) domain.Balance {
	return domain.Balance{
		GrossSalesCents:      totals.GrossCents,
		PlatformFeesCents:    totals.FeeCents,
		NetEarningsCents:     totals.GrossCents - totals.FeeCents,
		PendingPayoutsCents:  totals.PendingCents,
		ApprovedPayoutsCents: totals.PayoutCents,
		AvailableCents:       totals.Available(),
		Currency:             domain.CurrencyETB,
	}
}
