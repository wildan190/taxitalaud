-- 0012_midtrans_core.up.sql
-- Migrasi Midtrans Snap → Core API. Kanal bank transfer (BRI/BNI/Permata/CIMB),
-- Mandiri e-channel, dan QRIS memakai Core API (/v2/charge) yang mengembalikan
-- nomor Virtual Account / bill key atau tautan gambar QR. Instruksi tersebut
-- disimpan agar dapat ditampilkan kembali ke penumpang.

-- ---------------------------------------------------------------------------
-- 1. Pembayaran perjalanan: simpan rincian instruksi pembayaran Core API.
-- ---------------------------------------------------------------------------
ALTER TABLE trips ADD COLUMN IF NOT EXISTS payment_channel     TEXT NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS payment_number      TEXT NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS payment_biller_code TEXT NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS payment_qr_url      TEXT NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS payment_expires_at  TIMESTAMPTZ;

-- ---------------------------------------------------------------------------
-- 2. Top-up saldo: kolom rincian instruksi pembayaran yang sama.
-- ---------------------------------------------------------------------------
ALTER TABLE topups ADD COLUMN IF NOT EXISTS payment_channel     TEXT NOT NULL DEFAULT '';
ALTER TABLE topups ADD COLUMN IF NOT EXISTS payment_number      TEXT NOT NULL DEFAULT '';
ALTER TABLE topups ADD COLUMN IF NOT EXISTS payment_biller_code TEXT NOT NULL DEFAULT '';
ALTER TABLE topups ADD COLUMN IF NOT EXISTS payment_qr_url      TEXT NOT NULL DEFAULT '';
ALTER TABLE topups ADD COLUMN IF NOT EXISTS payment_expires_at  TIMESTAMPTZ;
