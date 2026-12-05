-- Unpaid online bookings can be released, and a confirmed sale can be refunded once.
-- A refund writes one sale debit and one fee credit. Those rows are unique per booking.

ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_status_check;
ALTER TABLE bookings ADD CONSTRAINT bookings_status_check
    CHECK (status IN ('pending', 'confirmed', 'failed', 'refunded'));

ALTER TABLE ledger_entries DROP CONSTRAINT IF EXISTS ledger_entries_entry_type_check;
ALTER TABLE ledger_entries ADD CONSTRAINT ledger_entries_entry_type_check
    CHECK (entry_type IN ('sale_gross', 'platform_fee', 'payout', 'sale_refund', 'fee_refund'));

CREATE UNIQUE INDEX ledger_one_sale_refund ON ledger_entries (booking_id) WHERE entry_type = 'sale_refund';
CREATE UNIQUE INDEX ledger_one_fee_refund ON ledger_entries (booking_id) WHERE entry_type = 'fee_refund';

-- Confirmations and refund notes are kept for the account. This demo does not hand them to a mail server.
CREATE TABLE notices (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id),
    booking_id UUID REFERENCES bookings (id),
    kind TEXT NOT NULL CHECK (kind IN ('ticket_confirmation', 'refund', 'reservation_expired')),
    subject TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX notices_user_idx ON notices (user_id, created_at DESC);
CREATE UNIQUE INDEX notices_one_kind_per_booking ON notices (booking_id, kind);
