CREATE TABLE IF NOT EXISTS users (
    uuid UUID PRIMARY KEY,
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    email TEXT NOT NULL CHECK (char_length(email) BETWEEN 1 AND 254)
);

CREATE TABLE IF NOT EXISTS purchases (
    uuid UUID PRIMARY KEY,
    user_uuid UUID NOT NULL CONSTRAINT purchases_user_uuid_fkey REFERENCES users(uuid),
    currency TEXT NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS purchases_user_created_idx
    ON purchases (user_uuid, created_at DESC, uuid DESC);

CREATE TABLE IF NOT EXISTS purchase_items (
    purchase_uuid UUID NOT NULL CONSTRAINT purchase_items_purchase_uuid_fkey REFERENCES purchases(uuid) ON DELETE CASCADE,
    position INTEGER NOT NULL CHECK (position BETWEEN 0 AND 99),
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    size TEXT NOT NULL CHECK (char_length(size) BETWEEN 1 AND 50),
    color TEXT NOT NULL CHECK (char_length(color) BETWEEN 1 AND 50),
    quantity INTEGER NOT NULL CHECK (quantity BETWEEN 1 AND 10000),
    unit_price_minor BIGINT NOT NULL CHECK (unit_price_minor BETWEEN 0 AND 1000000000),
    PRIMARY KEY (purchase_uuid, position)
);

