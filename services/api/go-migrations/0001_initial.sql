CREATE TABLE IF NOT EXISTS forms (
    id          TEXT PRIMARY KEY,
    owner_id    TEXT,
    name        TEXT NOT NULL,
    domain      TEXT NOT NULL,
    amount_sats INTEGER NOT NULL,
    created_at  DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS messages (
    id           TEXT PRIMARY KEY,
    form_id      TEXT NOT NULL,
    sender_name  TEXT NOT NULL,
    sender_email TEXT NOT NULL,
    body         TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending',
    payment_hash TEXT,
    created_at   DATETIME NOT NULL,
    paid_at      DATETIME
);

CREATE TABLE IF NOT EXISTS invoices (
    id              TEXT PRIMARY KEY,
    message_id      TEXT NOT NULL,
    amount_sats     INTEGER NOT NULL,
    payment_request TEXT NOT NULL,
    payment_hash    TEXT,
    status          TEXT NOT NULL DEFAULT 'pending',
    preimage        TEXT,
    created_at      DATETIME NOT NULL,
    paid_at         DATETIME,
    expires_at      DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS webhook_events (
    id         TEXT PRIMARY KEY,
    invoice_id TEXT NOT NULL,
    payload    TEXT NOT NULL,
    created_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_forms_owner_id ON forms(owner_id);
