# EventBooking

Go API for publishing events, selling tickets online and at a point of sale, checking guests in with a QR token, and paying organizers out of a ledger.

The React client is not in this repository yet. This service is the backend: authentication, inventory, payments, check-in, and payouts.

## Run with Docker

```bash
docker compose up --build
```

The API listens on `http://localhost:8080`. PostgreSQL is on port 5432. The Compose JWT secret is for local development only.

Open `http://localhost:8080/health` and `http://localhost:8080/api/docs/openapi.yaml`. That address is the OpenAPI 3 contract. There is no Swagger UI page.

Load the demo event after the API is up:

```bash
docker compose exec api /api seed
```

## Run locally

Go 1.23 or newer, and PostgreSQL 16.

```bash
cp .env.example .env
# start Postgres, then:
set -a && source .env && set +a
go run ./cmd/api
go run ./cmd/api seed
```

`make test` runs the unit tests. `make integration` starts a disposable PostgreSQL 16 container with Docker and checks inventory, check-in, and payout races. If Docker is Colima, point the test runner at its socket first:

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

See [docs/architecture.md](docs/architecture.md) for the layout.

## Limits

- Online reservations stay held until someone simulates success or failure. There is no expiry job yet.
- Payments and payouts are simulated. Nothing moves through a bank.
- Ticket QR codes contain only the public ticket token.
- There is no refund flow and no email delivery.
