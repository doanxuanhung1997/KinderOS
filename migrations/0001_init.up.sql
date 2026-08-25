-- 0001_init — foundation tables needed by the running skeleton.
-- Scope: identity + tenant core (schools, users, school_users). Remaining
-- business tables from 06-database.md land in later migrations after the
-- schema reconcile (adds ADR-012 timezone, ADR-014 username, ADR-015 unique
-- rules, and the notification model from review gap B6).

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- schools: tenant root (06-database.md §4.1) + timezone (ADR-012 layer 2).
CREATE TABLE schools (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                    TEXT NOT NULL,
    logo_url                TEXT,
    address                 TEXT,
    hotline                 TEXT,
    website_url             TEXT,
    facebook_url            TEXT,
    bank_name               TEXT,
    bank_account_name       TEXT,
    bank_account_number     TEXT,
    transfer_note_template  TEXT,
    timezone                TEXT NOT NULL DEFAULT 'Asia/Ho_Chi_Minh',
    status                  TEXT NOT NULL DEFAULT 'active',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- users: global login identity (06-database.md §4.2)
--   + username (ADR-014), timezone for timestamp display (ADR-012 layer 1).
CREATE TABLE users (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name      TEXT NOT NULL,
    username       TEXT,
    phone          TEXT,
    email          TEXT,
    password_hash  TEXT,
    avatar_url     TEXT,
    timezone       TEXT NOT NULL DEFAULT 'Asia/Ho_Chi_Minh',
    status         TEXT NOT NULL DEFAULT 'active',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ADR-015: login identifiers unique at the users level (username, phone).
-- guardians.phone may repeat — that is a separate table (later migration).
CREATE UNIQUE INDEX users_username_key ON users (username) WHERE username IS NOT NULL;
CREATE UNIQUE INDEX users_phone_key    ON users (phone)    WHERE phone IS NOT NULL;

-- school_users: membership + role = source of truth (ADR-013).
CREATE TABLE school_users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id   UUID NOT NULL REFERENCES schools (id),
    user_id     UUID NOT NULL REFERENCES users (id),
    role        TEXT NOT NULL CHECK (role IN ('owner', 'admin', 'teacher', 'parent')),
    status      TEXT NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (school_id, user_id, role)
);

CREATE INDEX school_users_lookup ON school_users (school_id, user_id, status);
