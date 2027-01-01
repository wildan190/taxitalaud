-- 0001_init.up.sql
-- Skema inti Taxi Talaud (PostgreSQL 16 + PostGIS 3)

CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ---------------------------------------------------------------------------
-- users
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT UNIQUE,
    phone         TEXT UNIQUE,
    password_hash TEXT        NOT NULL,
    full_name     TEXT        NOT NULL,
    roles         TEXT[]      NOT NULL DEFAULT ARRAY['PASSENGER']::TEXT[],
    active_role   TEXT        NOT NULL DEFAULT 'PASSENGER',
    status        TEXT        NOT NULL DEFAULT 'ACTIVE',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_status_chk CHECK (status IN ('ACTIVE', 'SUSPENDED', 'BLOCKED')),
    CONSTRAINT users_identity_chk CHECK (email IS NOT NULL OR phone IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS users_roles_gin_idx ON users USING GIN (roles);

-- ---------------------------------------------------------------------------
-- drivers
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS drivers (
    user_id          UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    license_number   TEXT             NOT NULL,
    vehicle_type     TEXT             NOT NULL,
    vehicle_plate    TEXT             NOT NULL,
    vehicle_brand    TEXT             NOT NULL DEFAULT '',
    vehicle_color    TEXT             NOT NULL DEFAULT '',
    status           TEXT             NOT NULL DEFAULT 'PENDING',
    is_online        BOOLEAN          NOT NULL DEFAULT false,
    rating           NUMERIC(3, 2)    NOT NULL DEFAULT 5.00,
    total_trips      INTEGER          NOT NULL DEFAULT 0,
    last_lat         DOUBLE PRECISION,
    last_lng         DOUBLE PRECISION,
    last_location_at TIMESTAMPTZ,
    created_at       TIMESTAMPTZ      NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ      NOT NULL DEFAULT now(),
    CONSTRAINT drivers_status_chk CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'SUSPENDED')),
    CONSTRAINT drivers_vehicle_chk CHECK (vehicle_type IN ('TAXI', 'OJEK'))
);

CREATE INDEX IF NOT EXISTS drivers_status_idx ON drivers (status);
CREATE INDEX IF NOT EXISTS drivers_online_idx ON drivers (is_online) WHERE is_online;

-- ---------------------------------------------------------------------------
-- driver_documents
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS driver_documents (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id   UUID        NOT NULL REFERENCES drivers (user_id) ON DELETE CASCADE,
    doc_type    TEXT        NOT NULL,
    file_url    TEXT        NOT NULL,
    status      TEXT        NOT NULL DEFAULT 'PENDING',
    note        TEXT        NOT NULL DEFAULT '',
    reviewed_by UUID REFERENCES users (id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT driver_documents_status_chk CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED'))
);

CREATE INDEX IF NOT EXISTS driver_documents_driver_idx ON driver_documents (driver_id);

-- ---------------------------------------------------------------------------
-- pricing
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS pricing (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_type     TEXT           NOT NULL UNIQUE,
    base_fare        BIGINT         NOT NULL,
    per_km           BIGINT         NOT NULL,
    per_minute       BIGINT         NOT NULL DEFAULT 0,
    minimum_fare     BIGINT         NOT NULL,
    surge_multiplier NUMERIC(4, 2)  NOT NULL DEFAULT 1.00,
    cancel_fee       BIGINT         NOT NULL DEFAULT 0,
    active           BOOLEAN        NOT NULL DEFAULT true,
    updated_by       UUID REFERENCES users (id) ON DELETE SET NULL,
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT now(),
    CONSTRAINT pricing_vehicle_chk CHECK (vehicle_type IN ('TAXI', 'OJEK')),
    CONSTRAINT pricing_surge_chk CHECK (surge_multiplier >= 1.00 AND surge_multiplier <= 5.00)
);

-- ---------------------------------------------------------------------------
-- geofences (polygon Talaud, SRID 4326)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS geofences (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT        NOT NULL UNIQUE,
    area       geography(MULTIPOLYGON, 4326) NOT NULL,
    min_lat    DOUBLE PRECISION NOT NULL,
    min_lng    DOUBLE PRECISION NOT NULL,
    max_lat    DOUBLE PRECISION NOT NULL,
    max_lng    DOUBLE PRECISION NOT NULL,
    active     BOOLEAN     NOT NULL DEFAULT true,
    updated_by UUID REFERENCES users (id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS geofences_area_gist_idx ON geofences USING GIST (area);

-- ---------------------------------------------------------------------------
-- pois (bandara, pelabuhan, rumah sakit, pasar, dll.)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS pois (
    id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name     TEXT        NOT NULL,
    category TEXT        NOT NULL,
    island   TEXT        NOT NULL,
    address  TEXT        NOT NULL DEFAULT '',
    lat      DOUBLE PRECISION NOT NULL,
    lng      DOUBLE PRECISION NOT NULL,
    location geography(POINT, 4326) NOT NULL,
    active   BOOLEAN     NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS pois_location_gist_idx ON pois USING GIST (location);
CREATE INDEX IF NOT EXISTS pois_island_idx ON pois (island);

-- ---------------------------------------------------------------------------
-- trips
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS trips (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    passenger_id      UUID        NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    driver_id         UUID REFERENCES users (id) ON DELETE SET NULL,
    status            TEXT        NOT NULL,
    vehicle_type      TEXT        NOT NULL,
    pickup_lat        DOUBLE PRECISION NOT NULL,
    pickup_lng        DOUBLE PRECISION NOT NULL,
    pickup_address    TEXT        NOT NULL DEFAULT '',
    pickup_geog       geography(POINT, 4326) NOT NULL,
    dropoff_lat       DOUBLE PRECISION NOT NULL,
    dropoff_lng       DOUBLE PRECISION NOT NULL,
    dropoff_address   TEXT        NOT NULL DEFAULT '',
    dropoff_geog      geography(POINT, 4326) NOT NULL,
    distance_km       NUMERIC(8, 3) NOT NULL DEFAULT 0,
    duration_min      NUMERIC(8, 2) NOT NULL DEFAULT 0,
    fare_idr          BIGINT      NOT NULL DEFAULT 0,
    pricing_snapshot  JSONB       NOT NULL DEFAULT '{}'::JSONB,
    cancel_reason     TEXT        NOT NULL DEFAULT '',
    cancelled_by      UUID REFERENCES users (id) ON DELETE SET NULL,
    requested_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    assigned_at       TIMESTAMPTZ,
    arriving_at       TIMESTAMPTZ,
    started_at        TIMESTAMPTZ,
    completed_at      TIMESTAMPTZ,
    cancelled_at      TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT trips_status_chk CHECK (status IN ('REQUESTED', 'DRIVER_ASSIGNED', 'DRIVER_ARRIVING', 'IN_PROGRESS', 'COMPLETED', 'CANCELLED')),
    CONSTRAINT trips_vehicle_chk CHECK (vehicle_type IN ('TAXI', 'OJEK')),
    CONSTRAINT trips_driver_required_chk CHECK (status IN ('REQUESTED', 'CANCELLED') OR driver_id IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS trips_status_idx ON trips (status);
CREATE INDEX IF NOT EXISTS trips_passenger_idx ON trips (passenger_id, created_at DESC);
CREATE INDEX IF NOT EXISTS trips_driver_idx ON trips (driver_id, created_at DESC);
CREATE INDEX IF NOT EXISTS trips_active_idx ON trips (status) WHERE status IN ('REQUESTED', 'DRIVER_ASSIGNED', 'DRIVER_ARRIVING', 'IN_PROGRESS');

-- ---------------------------------------------------------------------------
-- trip_events (audit transisi status)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS trip_events (
    id          BIGSERIAL PRIMARY KEY,
    trip_id     UUID        NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    actor_id    UUID REFERENCES users (id) ON DELETE SET NULL,
    actor_role  TEXT        NOT NULL DEFAULT '',
    from_status TEXT        NOT NULL DEFAULT '',
    to_status   TEXT        NOT NULL,
    payload     JSONB       NOT NULL DEFAULT '{}'::JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS trip_events_trip_idx ON trip_events (trip_id, created_at);

-- ---------------------------------------------------------------------------
-- idempotency_keys (idempotent request replay)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS idempotency_keys (
    key           TEXT PRIMARY KEY,
    endpoint      TEXT        NOT NULL,
    user_id       UUID REFERENCES users (id) ON DELETE CASCADE,
    request_hash  TEXT        NOT NULL DEFAULT '',
    status_code   INTEGER     NOT NULL DEFAULT 0,
    response_body JSONB,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------
-- audit_logs
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS audit_logs (
    id         BIGSERIAL PRIMARY KEY,
    actor_id   UUID REFERENCES users (id) ON DELETE SET NULL,
    actor_role TEXT        NOT NULL DEFAULT '',
    action     TEXT        NOT NULL,
    entity     TEXT        NOT NULL DEFAULT '',
    entity_id  TEXT        NOT NULL DEFAULT '',
    before     JSONB,
    after      JSONB,
    ip         TEXT        NOT NULL DEFAULT '',
    user_agent TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS audit_logs_entity_idx ON audit_logs (entity, entity_id);
CREATE INDEX IF NOT EXISTS audit_logs_created_idx ON audit_logs (created_at DESC);

-- ---------------------------------------------------------------------------
-- announcements
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS announcements (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title        TEXT        NOT NULL,
    body         TEXT        NOT NULL,
    audience     TEXT        NOT NULL DEFAULT 'ALL',
    severity     TEXT        NOT NULL DEFAULT 'INFO',
    active       BOOLEAN     NOT NULL DEFAULT true,
    published_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by   UUID REFERENCES users (id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT announcements_audience_chk CHECK (audience IN ('ALL', 'PASSENGER', 'DRIVER')),
    CONSTRAINT announcements_severity_chk CHECK (severity IN ('INFO', 'WARNING', 'CRITICAL'))
);

-- ---------------------------------------------------------------------------
-- otp_codes (login OTP via phone)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS otp_codes (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    phone      TEXT        NOT NULL,
    code_hash  TEXT        NOT NULL,
    attempts   INTEGER     NOT NULL DEFAULT 0,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS otp_codes_phone_idx ON otp_codes (phone, created_at DESC);
