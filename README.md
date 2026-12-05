# EventBooking

Go API for publishing events, selling tickets online and at a point of sale, checking guests in with a QR token, and paying organizers out of a ledger.

`backend/` is the Go API. `frontend/` is the React client for attendee checkout, organizer events and payouts, point of sale, QR check-in, and administration.

## Run with Docker

```bash
git clone https://github.com/salhe123/EventBooking.git
cd EventBooking
docker compose up --build
docker compose exec api /api seed
```

The API listens on `http://localhost:8080`. The React client listens on `http://localhost:3000` and proxies API calls to that service. PostgreSQL data stays in the `pgdata` volume. The Compose JWT secret is for local development only.

On startup the API applies SQL migrations and creates the administrator from `ADMIN_EMAIL` and `ADMIN_PASSWORD` when that email is new. Sample events and users come from the seed command.

Open `http://localhost:8080/swagger/` to try the API. The raw contract is `http://localhost:8080/api/docs/openapi.yaml`. Login is stateless: the client keeps the JWT and drops it to log out.

Compose starts PostgreSQL, the API, and the React client.

## Run locally

Go 1.25 or newer, and PostgreSQL 16.

```bash
cd backend
cp .env.example .env
# start Postgres, then:
set -a && source .env && set +a
go run ./cmd/api
```

In another terminal, seed the demo and start the client:

```bash
cd backend && go run ./cmd/api seed
cd frontend && npm install && npm run dev
```

The Vite dev server is `http://localhost:3000` and forwards `/api` to the API.

From `backend/`, `make test` runs the unit tests. `make integration` starts a disposable PostgreSQL 16 container with Docker and checks inventory, check-in, and payout races. If Docker is Colima, point the test runner at its socket first:

```bash
export DOCKER_HOST=unix://$HOME/.colima/default/docker.sock
export TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock
```

## Demo accounts

Every demo password is `Password123!`.

| Email | Role |
| --- | --- |
| admin@brothers.test | Administrator |
| organizer@brothers.test | Approved organizer |
| attendee@brothers.test | Attendee |
| pos@brothers.test | Point of sale, assigned to Addis Jazz Night |
| scanner@brothers.test | Scanner, assigned to Addis Jazz Night |

The seed publishes **Addis Jazz Night** with Regular tickets at 50000 cents (ETB 500.00) and VIP tickets at 150000 cents. The attendee already holds two confirmed Regular tickets. At the default 5% fee the organizer's available balance is 95000 cents.

## Money and concurrency

Prices, fees, and payouts are integer cents. The server computes the total. The fee comes out of the organizer's proceeds (`gross * fee_bps / 10000`). Customers are not charged the fee on top.

Selling a ticket locks that ticket type, then updates `sold_quantity` only while it still fits the capacity. Ticket types in one order are locked in sorted id order. Check-in locks the ticket and inserts one row; the ticket id is unique on check-ins. A successful payment posts one sale credit and one fee debit. Those ledger rows are unique per booking, and a payout debit is unique per request.

A pending payout reduces the available balance. Rejecting it does not post a ledger debit. Approving it does, and a second approval is refused.

An administrator reads every organizer balance at `GET /api/admin/balances`. `GET /api/admin/ledger` returns the same ledger, optionally filtered with `organizer_id`. Organizers still see only their own lines at `GET /api/organizer/ledger`.

See [backend/docs/architecture.md](backend/docs/architecture.md) for the layout.

## Database

Users own organizer profiles and staff accounts. An event belongs to one organizer and has many ticket types. A booking belongs to one event and stores its items, one payment, and one electronic ticket per seat. Check-ins reference a ticket and the scanner who recorded them. Payout accounts and payout requests belong to the organizer. The ledger is the financial history: sale credits, fee debits, and payout debits. Inventory is `ticket_types.sold_quantity`, changed only inside a transaction.

## Limits

- An unpaid online booking holds its seats for 15 minutes. Opening the booking list, the booking itself, or its payment releases an expired hold.
- Payments and payouts are simulated. Nothing moves through a bank.
- A confirmed booking can be refunded once, unless a ticket from it has been checked in or the organizer has already been paid out for that sale. The refund returns the ticket price and reverses the organizer ledger.
- Ticket QR codes contain only the public ticket token. A scanner can read that code with the device camera or paste the token.
- Confirmations and refund notes are stored on the account. This demo does not hand them to a mail server.
