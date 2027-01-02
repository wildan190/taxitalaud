-- 0009_topup.up.sql
-- Dompet (wallet) penumpang dan top-up saldo melalui Midtrans.
-- Saldo dompet dapat dipakai sebagai metode pembayaran perjalanan (WALLET).

-- ---------------------------------------------------------------------------
-- 1. Dompet per pengguna (penumpang). Satu baris per pengguna.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS wallets (
    user_id     UUID        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    balance_idr BIGINT      NOT NULL DEFAULT 0,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT wallets_balance_chk CHECK (balance_idr >= 0)
);

-- ---------------------------------------------------------------------------
-- 2. Riwayat top-up saldo. Setiap top-up memakai order_id Midtrans tersendiri
--    (berawalan "TOPUP-") yang dipakai untuk mencocokkan notifikasi webhook.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS topups (
    id               UUID        PRIMARY KEY,
    user_id          UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    order_id         TEXT        NOT NULL,
    gross_amount_idr BIGINT      NOT NULL,
    status           TEXT        NOT NULL DEFAULT 'PENDING',
    payment_token    TEXT        NOT NULL DEFAULT '',
    payment_type     TEXT        NOT NULL DEFAULT '',
    paid_at          TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT topups_amount_chk CHECK (gross_amount_idr > 0),
    CONSTRAINT topups_status_chk CHECK (status IN ('PENDING', 'PAID', 'FAILED'))
);

-- Mencocokkan notifikasi webhook Midtrans berdasarkan order_id.
CREATE UNIQUE INDEX IF NOT EXISTS topups_order_uniq ON topups (order_id);
CREATE INDEX IF NOT EXISTS topups_user_idx ON topups (user_id, created_at DESC);

-- ---------------------------------------------------------------------------
-- 3. Konfigurasi pembayaran: tambah metode dompet (wallet). Minimal satu
--    metode harus tetap aktif.
-- ---------------------------------------------------------------------------
ALTER TABLE payment_settings ADD COLUMN IF NOT EXISTS wallet_active BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE payment_settings DROP CONSTRAINT IF EXISTS payment_settings_method_chk;
ALTER TABLE payment_settings ADD CONSTRAINT payment_settings_method_chk
    CHECK (cash_active OR midtrans_active OR wallet_active);

-- ---------------------------------------------------------------------------
-- 4. Metode pembayaran perjalanan: tambah WALLET (saldo dompet).
-- ---------------------------------------------------------------------------
ALTER TABLE trips DROP CONSTRAINT IF EXISTS trips_payment_method_chk;
ALTER TABLE trips ADD CONSTRAINT trips_payment_method_chk
    CHECK (payment_method IN ('CASH', 'MIDTRANS', 'WALLET'));
