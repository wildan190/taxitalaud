-- 0007_device_tokens.up.sql
-- Menyimpan token perangkat (FCM) milik tiap pengguna agar server dapat
-- mengirim notifikasi push untuk peristiwa perjalanan. Satu baris per token;
-- token yang sama dapat berpindah pemilik saat pengguna berganti akun pada
-- perangkat tersebut, sehingga token dijadikan kunci utama.

CREATE TABLE IF NOT EXISTS device_tokens (
    token      TEXT PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    platform   TEXT NOT NULL DEFAULT 'android',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS device_tokens_user_idx ON device_tokens (user_id);
