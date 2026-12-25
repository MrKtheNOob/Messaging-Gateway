-- Applied at startup by Repository.Migrate. Every statement must be safe to rerun.

CREATE TABLE IF NOT EXISTS notifications (
    id         text        PRIMARY KEY, -- CleanTrack's notificationId: the idempotency key
    order_id   bigint      NOT NULL CHECK (order_id > 0),
    event      text        NOT NULL,
    recipient  text        NOT NULL,
    text       text        NOT NULL,
    status     text        NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

-- One row per provider call. A fallback is a new row, never an update of the first.
CREATE TABLE IF NOT EXISTS attempts (
    id               text        PRIMARY KEY,
    notification_id  text        NOT NULL REFERENCES notifications (id),
    provider         text        NOT NULL,
    provider_account text        NOT NULL, -- WAHA session or Green API instance
    message_id       text,                 -- NULL until the provider returns one
    status           text        NOT NULL,
    error            text,
    created_at       timestamptz NOT NULL,
    updated_at       timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS attempts_notification_id_idx ON attempts (notification_id);

-- Receipts (message.ack) are matched on these three columns.
CREATE UNIQUE INDEX IF NOT EXISTS attempts_provider_message_idx
    ON attempts (provider, provider_account, message_id)
    WHERE message_id IS NOT NULL;

-- Webhook events. attempt_id stays NULL until matched, or forever for session events.
CREATE TABLE IF NOT EXISTS events (
    id                text        PRIMARY KEY,
    provider          text        NOT NULL,
    provider_account  text        NOT NULL,
    provider_event_id text        NOT NULL,
    message_id        text,
    attempt_id        text        REFERENCES attempts (id),
    kind              text        NOT NULL,
    status            text,
    occurred_at       timestamptz NOT NULL,
    received_at       timestamptz NOT NULL,
    UNIQUE (provider, provider_event_id) -- WAHA callbacks are deduplicated by envelope id
);
