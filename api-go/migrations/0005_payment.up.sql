-- 0005_payment.up.sql
-- Menambah metode pembayaran (tunai / Midtrans) pada perjalanan dan
-- konfigurasi pembayaran yang dapat diisi admin dari panel.

-- ---------------------------------------------------------------------------
-- 1. Metode pembayaran per perjalanan. Trip lama dianggap tunai karena
--    pembayaran daring belum pernah tersedia sebelum migrasi ini.
-- ---------------------------------------------------------------------------
ALTER TABLE trips ADD COLUMN IF NOT EXISTS payment_method TEXT NOT NULL DEFAULT 'CASH';

ALTER TABLE trips DROP CONSTRAINT IF EXISTS trips_payment_method_chk;
ALTER TABLE trips ADD CONSTRAINT trips_payment_method_chk
    CHECK (payment_method IN ('CASH', 'MIDTRANS'));

-- ---------------------------------------------------------------------------
-- 2. Konfigurasi pembayaran (hanya satu baris). Admin dapat mengaktifkan
--    tunai dan/atau Midtrans, serta menyimpan kredensial Midtrans.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS payment_settings (
    id                   BOOLEAN     PRIMARY KEY DEFAULT TRUE,
    cash_active          BOOLEAN     NOT NULL DEFAULT TRUE,
    midtrans_active      BOOLEAN     NOT NULL DEFAULT FALSE,
    midtrans_server_key  TEXT        NOT NULL DEFAULT '',
    midtrans_client_key  TEXT        NOT NULL DEFAULT '',
    midtrans_merchant_id TEXT        NOT NULL DEFAULT '',
    midtrans_mode        TEXT        NOT NULL DEFAULT 'SANDBOX',
    updated_by           UUID REFERENCES users (id) ON DELETE SET NULL,
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT payment_settings_singleton_chk CHECK (id),
    CONSTRAINT payment_settings_mode_chk CHECK (midtrans_mode IN ('SANDBOX', 'PRODUCTION')),
    CONSTRAINT payment_settings_method_chk CHECK (cash_active OR midtrans_active)
);

-- Seed baris tunggal: hanya tunai yang aktif sampai admin mengaktifkan Midtrans.
INSERT INTO payment_settings (id) VALUES (TRUE) ON CONFLICT (id) DO NOTHING;
