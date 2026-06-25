CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS listing_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name TEXT NOT NULL UNIQUE,
    base_url TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS raw_listings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

--  prevents the deletion of a listing source if it has any raw listing
    source_id UUID NOT NULL
        REFERENCES listing_sources(id)
        ON DELETE RESTRICT,

    source_url TEXT NOT NULL,
    source_listing_key TEXT NOT NULL,

    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_raw_listing
        UNIQUE (source_id, source_listing_key)
);

CREATE TABLE IF NOT EXISTS raw_listing_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    raw_listing_id UUID NOT NULL
        REFERENCES raw_listings(id)
        ON DELETE CASCADE,

    raw_data_hash TEXT NOT NULL,
    raw_data TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_raw_listing_snapshots_listing
    ON raw_listing_snapshots(raw_listing_id);

CREATE INDEX IF NOT EXISTS idx_raw_listing_snapshots_hash
    ON raw_listing_snapshots(raw_data_hash);
