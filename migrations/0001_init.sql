-- Money is stored as integer minor units (cents). ETB 500.00 is 50000.
-- Inventory and payout changes happen inside a database transaction.
-- Partial unique indexes stop a sale or a payout from being recorded twice.

CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'organizer', 'attendee', 'pos', 'scanner')),
    full_name TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_email_unique ON users (lower(email));

CREATE TABLE organizer_profiles (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL UNIQUE REFERENCES users (id),
    display_name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    reviewed_by UUID REFERENCES users (id),
    review_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE platform_settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    fee_bps INTEGER NOT NULL CHECK (fee_bps >= 0 AND fee_bps <= 10000),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO platform_settings (id, fee_bps) VALUES (1, 500);

CREATE TABLE events (
    id UUID PRIMARY KEY,
    organizer_id UUID NOT NULL REFERENCES organizer_profiles (id),
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    category TEXT NOT NULL CHECK (category IN ('concert', 'conference', 'workshop', 'sports', 'other')),
    venue TEXT NOT NULL,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    image_url TEXT,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE INDEX events_organizer_idx ON events (organizer_id);
CREATE INDEX events_published_starts_idx ON events (starts_at) WHERE status = 'published';

CREATE TABLE ticket_types (
    id UUID PRIMARY KEY,
    event_id UUID NOT NULL REFERENCES events (id),
    name TEXT NOT NULL,
    price_cents BIGINT NOT NULL CHECK (price_cents >= 0),
    total_quantity INTEGER NOT NULL CHECK (total_quantity >= 0),
    sold_quantity INTEGER NOT NULL DEFAULT 0 CHECK (sold_quantity >= 0),
    sale_starts_at TIMESTAMPTZ NOT NULL,
    sale_ends_at TIMESTAMPTZ NOT NULL,
    max_per_purchase INTEGER NOT NULL CHECK (max_per_purchase > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (sold_quantity <= total_quantity),
    CHECK (sale_ends_at > sale_starts_at),
    UNIQUE (event_id, name)
);

CREATE INDEX ticket_types_event_idx ON ticket_types (event_id);

CREATE TABLE staff_accounts (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL UNIQUE REFERENCES users (id),
    organizer_id UUID NOT NULL REFERENCES organizer_profiles (id),
    kind TEXT NOT NULL CHECK (kind IN ('pos', 'scanner')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX staff_organizer_idx ON staff_accounts (organizer_id);

CREATE TABLE staff_event_assignments (
    staff_account_id UUID NOT NULL REFERENCES staff_accounts (id) ON DELETE CASCADE,
    event_id UUID NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    PRIMARY KEY (staff_account_id, event_id)
);

CREATE TABLE bookings (
    id UUID PRIMARY KEY,
    reference TEXT NOT NULL UNIQUE,
    event_id UUID NOT NULL REFERENCES events (id),
    attendee_id UUID REFERENCES users (id),
    channel TEXT NOT NULL CHECK (channel IN ('online', 'pos')),
    pos_account_id UUID REFERENCES staff_accounts (id),
    status TEXT NOT NULL CHECK (status IN ('pending', 'confirmed', 'failed')),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',
    subtotal_cents BIGINT NOT NULL CHECK (subtotal_cents >= 0),
    fee_cents BIGINT NOT NULL CHECK (fee_cents >= 0),
    total_cents BIGINT NOT NULL CHECK (total_cents >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (channel = 'online' AND attendee_id IS NOT NULL AND pos_account_id IS NULL)
        OR
        (channel = 'pos' AND pos_account_id IS NOT NULL)
    )
);

CREATE INDEX bookings_attendee_idx ON bookings (attendee_id);
CREATE INDEX bookings_event_idx ON bookings (event_id);
CREATE INDEX bookings_pos_idx ON bookings (pos_account_id);

CREATE TABLE booking_items (
    id UUID PRIMARY KEY,
    booking_id UUID NOT NULL REFERENCES bookings (id),
    ticket_type_id UUID NOT NULL REFERENCES ticket_types (id),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price_cents BIGINT NOT NULL CHECK (unit_price_cents >= 0),
    line_total_cents BIGINT NOT NULL CHECK (line_total_cents >= 0)
);

CREATE INDEX booking_items_booking_idx ON booking_items (booking_id);

-- One payment row per booking. Status changes; a second row cannot be inserted.
CREATE TABLE payments (
    id UUID PRIMARY KEY,
    booking_id UUID NOT NULL UNIQUE REFERENCES bookings (id),
    method TEXT NOT NULL CHECK (method IN ('simulated_online', 'cash')),
    amount_cents BIGINT NOT NULL CHECK (amount_cents >= 0),
    status TEXT NOT NULL CHECK (status IN ('pending', 'succeeded', 'failed')),
    failure_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE tickets (
    id UUID PRIMARY KEY,
    ticket_number TEXT NOT NULL UNIQUE,
    public_token TEXT NOT NULL UNIQUE,
    booking_id UUID NOT NULL REFERENCES bookings (id),
    booking_item_id UUID NOT NULL REFERENCES booking_items (id),
    event_id UUID NOT NULL REFERENCES events (id),
    ticket_type_id UUID NOT NULL REFERENCES ticket_types (id),
    attendee_id UUID REFERENCES users (id),
    status TEXT NOT NULL CHECK (status IN ('valid', 'used', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX tickets_booking_idx ON tickets (booking_id);
CREATE INDEX tickets_event_idx ON tickets (event_id);
CREATE INDEX tickets_attendee_idx ON tickets (attendee_id);

-- ticket_id is unique, so two scanners cannot check the same ticket in.
CREATE TABLE check_ins (
    id UUID PRIMARY KEY,
    ticket_id UUID NOT NULL UNIQUE REFERENCES tickets (id),
    scanner_account_id UUID NOT NULL REFERENCES staff_accounts (id),
    event_id UUID NOT NULL REFERENCES events (id),
    checked_in_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX check_ins_event_idx ON check_ins (event_id);

CREATE TABLE payout_accounts (
    id UUID PRIMARY KEY,
    organizer_id UUID NOT NULL REFERENCES organizer_profiles (id),
    label TEXT NOT NULL,
    account_name TEXT NOT NULL,
    account_number TEXT NOT NULL,
    bank_name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX payout_accounts_org_idx ON payout_accounts (organizer_id);

CREATE TABLE payout_requests (
    id UUID PRIMARY KEY,
    organizer_id UUID NOT NULL REFERENCES organizer_profiles (id),
    payout_account_id UUID NOT NULL REFERENCES payout_accounts (id),
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    admin_note TEXT,
    reviewed_by UUID REFERENCES users (id),
    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_at TIMESTAMPTZ
);

CREATE INDEX payout_requests_org_idx ON payout_requests (organizer_id, status);

CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY,
    organizer_id UUID NOT NULL REFERENCES organizer_profiles (id),
    booking_id UUID REFERENCES bookings (id),
    payout_request_id UUID REFERENCES payout_requests (id),
    entry_type TEXT NOT NULL CHECK (entry_type IN ('sale_gross', 'platform_fee', 'payout')),
    direction TEXT NOT NULL CHECK (direction IN ('credit', 'debit')),
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ledger_org_idx ON ledger_entries (organizer_id);

-- These indexes are the backstop against recording the same sale or payout twice.
CREATE UNIQUE INDEX ledger_one_sale_gross ON ledger_entries (booking_id) WHERE entry_type = 'sale_gross';
CREATE UNIQUE INDEX ledger_one_fee ON ledger_entries (booking_id) WHERE entry_type = 'platform_fee';
CREATE UNIQUE INDEX ledger_one_payout ON ledger_entries (payout_request_id) WHERE entry_type = 'payout';
