# EventBooking reference

## Roles

`admin`, `organizer`, `attendee`, `pos`, `scanner`.

An organizer can publish, sell, and request payouts only after an admin approves the profile. POS and scanner accounts are created by that organizer and act only on assigned events. The actor is reloaded from the database on every request.

## Sale

Online booking is attendee-only. The event must be published, the organizer must still be approved, and the sale window must be open. The service locks each ticket type, checks remaining quantity and `max_per_purchase`, then increments `sold_quantity`. The booking stays `pending` until payment simulation. A success after the event is cancelled, the organizer is rejected, or the sale window has closed releases the reserved seats.

`outcome=success` confirms the booking, issues one ticket per seat, and posts `sale_gross` (credit) and `platform_fee` (debit) when those amounts are positive. Repeating success returns the same booking. `outcome=failure` marks the payment and booking failed and releases the reserved quantity. Success after failure conflicts. An unpaid online booking older than 15 minutes is failed and its seats are released the next time bookings or that payment are read.

A confirmed booking can be refunded once by its attendee, its organizer, or an administrator. A checked-in ticket blocks the refund. The organizer is locked first. If the available balance cannot cover the net of that sale, the refund is refused. Otherwise the seats are released, the tickets are cancelled, one `sale_refund` debit and one `fee_refund` credit are written, and a second refund conflicts.

A POS sale does reserve, confirm, cash payment, tickets, and ledger in one transaction. The staff account must be assigned to the event and belong to that event's organizer.

## Check-in

Scanner only. The ticket row is locked, then one `check_ins` row is inserted. `ticket_id` is unique. A second scan returns `valid=false` and `reason=already_used`.

## Payout

Available balance is gross credits minus fees, approved payouts, and pending requests. A request at or under that balance becomes pending. Approve inserts one `payout` debit. Reject does not.

## Run

```bash
docker compose up --build
docker compose exec api /api seed
```

Swagger: `http://localhost:8080/swagger/`

Assigned events for a point of sale or scanner: `GET /api/staff/events`. Organizer ledger history: `GET /api/organizer/ledger`. Administrator balances for every organizer: `GET /api/admin/balances`. Administrator ledger, optionally `?organizer_id=`: `GET /api/admin/ledger`.

Demo password for every seeded account: `Password123!`

| Email | Role |
| --- | --- |
| admin@brothers.test | admin |
| organizer@brothers.test | approved organizer |
| attendee@brothers.test | attendee |
| pos@brothers.test | pos |
| scanner@brothers.test | scanner |

From `backend/`, `make test` runs unit tests. `make integration` needs Docker and checks the last ticket, double check-in, repeated payment success, and payout limits.
