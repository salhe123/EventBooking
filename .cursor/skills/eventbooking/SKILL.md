---
name: eventbooking
description: >-
  Work on the EventBooking Go API: events, ticket inventory, simulated payments,
  QR check-in, and organizer payouts. Use when changing this repository, its
  HTTP routes, PostgreSQL schema, money fields, Swagger contract, or demo seed.
---

# EventBooking API

Money is integer cents. ETB 500.00 is `50000`. Never use floating point for prices, fees, or payouts.

The Go API is in `backend/`. Repositories in `backend/infrastructure/postgres` use GORM. HTTP handlers call application services. Services call the `domain.Store` interface. Schema changes stay in `backend/migrations`; do not switch those constraints to AutoMigrate. The React client lives in `frontend/` and calls the HTTP API. Money on that client stays in integer cents until it is shown as birr.

## Where to change things

| Change | Place |
| --- | --- |
| Request or response shape | `backend/delivery/http` and `backend/docs/openapi.yaml` |
| Who may do something | `backend/application` |
| Tables, locks, ledger rows | `backend/migrations` and the GORM repositories in `backend/infrastructure/postgres` |
| Fee math | `backend/shared/money.go` |

Swagger UI is `http://localhost:8080/swagger/`. It loads `/api/docs/openapi.yaml`. Update that file when a route or body changes.

## Rules that are easy to break

- The customer pays the ticket price. The platform fee is deducted from the organizer: `gross * fee_bps / 10000`.
- Lock ticket types in sorted id order before changing `sold_quantity`.
- One payment row per booking. A second successful simulation must not create more tickets or ledger rows.
- Pending payouts reduce available balance. Rejection writes no ledger debit. Approval writes one debit. A second approval conflicts.
- Lock the organizer before the payout request when reviewing a payout.
- QR content is only the ticket public token.
- Public registration cannot create an admin. Organizers start pending.
- Commit messages name the repository author only. Do not add a co-author trailer.

Read [reference.md](reference.md) before changing sales, check-in, or payouts.
