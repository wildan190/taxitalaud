-- 0006_payment_intent.up.sql
-- Menyimpan jejak transaksi pembayaran daring (Midtrans Snap) pada perjalanan:
-- order_id, token Snap, dan status pembayaran. Trip lama dianggap belum
-- memiliki transaksi daring (status NONE).

ALTER TABLE trips ADD COLUMN IF NOT EXISTS payment_order_id TEXT NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS payment_token    TEXT NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS payment_status   TEXT NOT NULL DEFAULT 'NONE';

-- Status pembayaran hanya boleh bernilai salah satu dari daftar berikut.
ALTER TABLE trips DROP CONSTRAINT IF EXISTS trips_payment_status_chk;
ALTER TABLE trips ADD CONSTRAINT trips_payment_status_chk
    CHECK (payment_status IN ('NONE', 'PENDING', 'PAID', 'FAILED'));

-- Mempercepat pencocokan notifikasi webhook Midtrans berdasarkan order_id.
-- Hanya baris yang sudah memiliki order_id yang diindeks.
CREATE UNIQUE INDEX IF NOT EXISTS trips_payment_order_uniq
    ON trips (payment_order_id) WHERE payment_order_id <> '';
