# Architecture

The API is a Go service. HTTP handlers do not talk to PostgreSQL. They call application services, and those services call a store interface. The store uses [GORM](https://gorm.io) against PostgreSQL. Schema changes stay in SQL migrations so the inventory checks, foreign keys, and ledger uniqueness rules remain explicit. Swagger UI is served at `/swagger/` from the OpenAPI file.

```
backend/cmd/api            process startup, migrations, demo seed
backend/delivery/http      Gin routes split by auth, events, sales, payouts, and admin
backend/application        booking, payment, check-in, and payout rules
backend/domain             entities and the store interface
backend/infrastructure     PostgreSQL, bcrypt, JWT, QR PNG
backend/migrations         SQL applied in filename order
frontend                   React client for the five roles
```

## Money

Amounts are `int64` cents. ETB 500.00 is `50000`. There are no floating-point money fields.

The platform fee is `gross * fee_bps / 10000`, rounded down. The default is 500 basis points (5%). The customer pays the ticket price. The fee is a debit against the organizer.

A confirmed sale writes two ledger rows when both amounts are positive: a `sale_gross` credit and a `platform_fee` debit. Partial unique indexes allow only one of each per booking, and only one `payout` debit per payout request.

Available balance is gross credits minus fees, approved payouts, and pending payout requests. A pending request reserves the money. Rejection writes nothing to the ledger. Approval writes one debit.

## Inventory and check-in

An online booking locks the ticket-type rows (`SELECT … FOR UPDATE`) in sorted id order, then increments `sold_quantity` only when the new sold count still fits. The seats stay reserved until payment succeeds or fails. Success issues one ticket per seat. Failure decrements `sold_quantity`. If the event is cancelled, the organizer is no longer approved, or the ticket sale window has closed before payment succeeds, the success is refused and the reserved seats are released. New sales are refused in those same cases.

A point-of-sale sale does the same reservation and then confirms the booking, records cash, issues tickets, and posts the ledger in that same transaction.

Check-in locks the ticket row, then inserts a check-in. `check_ins.ticket_id` is unique, so a second scanner cannot record a second entry.

Payment simulation locks the payment row. A second success returns the booking that was already confirmed. A success after a failure is rejected because the reservation has been released.

## Auth

Passwords are bcrypt hashes. Login returns an HS256 JWT that expires after 24 hours. Every request reloads the user from the database, so a rejected organizer or inactive account loses access without waiting for the token to expire.

Administrators are not created by public registration. Set `ADMIN_EMAIL` and `ADMIN_PASSWORD` and the process creates that user on startup if the email is new. Organizers register as pending and cannot publish or sell until an administrator approves them. POS and scanner accounts are created by an approved organizer and can act only on assigned events.
