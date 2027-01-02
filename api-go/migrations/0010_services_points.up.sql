-- 0010_services_points.up.sql
-- Layanan kendaraan baru (Taksi Laut, Taksi XL, Charter Laut, GoKirim),
-- detail kargo/perahu, serta skema poin bonus per pengguna.

-- ---------------------------------------------------------------------------
-- 1. Perluas jenis kendaraan pada drivers, pricing, dan trips.
-- ---------------------------------------------------------------------------
ALTER TABLE drivers DROP CONSTRAINT IF EXISTS drivers_vehicle_chk;
ALTER TABLE drivers ADD CONSTRAINT drivers_vehicle_chk
    CHECK (vehicle_type IN ('TAXI', 'OJEK', 'TAKSI_LAUT', 'TAKSI_XL', 'CHARTER_LAUT', 'GO_KIRIM'));

ALTER TABLE pricing DROP CONSTRAINT IF EXISTS pricing_vehicle_chk;
ALTER TABLE pricing ADD CONSTRAINT pricing_vehicle_chk
    CHECK (vehicle_type IN ('TAXI', 'OJEK', 'TAKSI_LAUT', 'TAKSI_XL', 'CHARTER_LAUT', 'GO_KIRIM'));

ALTER TABLE trips DROP CONSTRAINT IF EXISTS trips_vehicle_chk;
ALTER TABLE trips ADD CONSTRAINT trips_vehicle_chk
    CHECK (vehicle_type IN ('TAXI', 'OJEK', 'TAKSI_LAUT', 'TAKSI_XL', 'CHARTER_LAUT', 'GO_KIRIM'));

-- Tarif default untuk layanan baru. Admin dapat mengubahnya lewat panel.
INSERT INTO pricing (vehicle_type, base_fare, per_km, per_minute, minimum_fare, surge_multiplier, cancel_fee)
VALUES
    ('TAKSI_LAUT', 15000, 9000, 700, 35000, 1.00, 8000),
    ('TAKSI_XL', 18000, 8000, 600, 35000, 1.00, 7000),
    ('CHARTER_LAUT', 25000, 12000, 1000, 75000, 1.00, 15000),
    ('GO_KIRIM', 9000, 4000, 200, 15000, 1.00, 4000)
ON CONFLICT (vehicle_type) DO NOTHING;

-- ---------------------------------------------------------------------------
-- 2. Detail layanan pada trips: keterangan barang (GoKirim), jenis perahu
--    (Charter Laut), dan poin bonus.
-- ---------------------------------------------------------------------------
ALTER TABLE trips ADD COLUMN IF NOT EXISTS cargo_description     TEXT   NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS cargo_recipient_name  TEXT   NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS cargo_recipient_phone TEXT   NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS boat_type             TEXT   NOT NULL DEFAULT '';

-- Poin: earned diperoleh saat perjalanan selesai; redeemed dipakai otomatis
-- saat memesan; points_discount_idr adalah potongannya. driver_fare_idr adalah
-- tarif penuh untuk driver (tidak dikurangi poin).
ALTER TABLE trips ADD COLUMN IF NOT EXISTS points_earned       BIGINT NOT NULL DEFAULT 0;
ALTER TABLE trips ADD COLUMN IF NOT EXISTS points_redeemed     BIGINT NOT NULL DEFAULT 0;
ALTER TABLE trips ADD COLUMN IF NOT EXISTS points_discount_idr BIGINT NOT NULL DEFAULT 0;
ALTER TABLE trips ADD COLUMN IF NOT EXISTS driver_fare_idr     BIGINT NOT NULL DEFAULT 0;

-- ---------------------------------------------------------------------------
-- 3. Poin bonus per pengguna: saldo + riwayat mutasi.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS point_accounts (
    user_id    UUID        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    balance    BIGINT      NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT point_accounts_balance_chk CHECK (balance >= 0)
);

CREATE TABLE IF NOT EXISTS point_entries (
    id         BIGSERIAL   PRIMARY KEY,
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    trip_id    UUID        REFERENCES trips (id) ON DELETE SET NULL,
    delta      BIGINT      NOT NULL,
    reason     TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS point_entries_user_idx ON point_entries (user_id, created_at DESC);
