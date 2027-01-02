-- 0008_vouchers.up.sql
-- Manajemen voucher: kode diskon yang dibuat admin dan dipakai penumpang saat
-- memesan. Diskon dapat berupa persen (dengan batas maksimum potongan) atau
-- nominal rupiah langsung. Kuota dan masa berlaku membatasi pemakaian.

CREATE TABLE IF NOT EXISTS vouchers (
    id             UUID        PRIMARY KEY,
    code           TEXT        NOT NULL,
    description    TEXT        NOT NULL DEFAULT '',
    discount_type  TEXT        NOT NULL,
    discount_value BIGINT      NOT NULL,
    -- Batas potongan untuk diskon persen; 0 berarti tanpa batas.
    max_discount   BIGINT      NOT NULL DEFAULT 0,
    -- Tarif minimum agar voucher dapat dipakai; 0 berarti tanpa syarat.
    min_fare       BIGINT      NOT NULL DEFAULT 0,
    -- Kuota pemakaian; 0 berarti tanpa batas.
    quota          INTEGER     NOT NULL DEFAULT 0,
    used_count     INTEGER     NOT NULL DEFAULT 0,
    starts_at      TIMESTAMPTZ,
    ends_at        TIMESTAMPTZ,
    active         BOOLEAN     NOT NULL DEFAULT TRUE,
    created_by     UUID        REFERENCES users (id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT vouchers_discount_type_chk CHECK (discount_type IN ('PERCENT', 'AMOUNT')),
    CONSTRAINT vouchers_discount_value_chk CHECK (discount_value > 0),
    CONSTRAINT vouchers_max_discount_chk CHECK (max_discount >= 0),
    CONSTRAINT vouchers_min_fare_chk CHECK (min_fare >= 0),
    CONSTRAINT vouchers_quota_chk CHECK (quota >= 0),
    CONSTRAINT vouchers_used_count_chk CHECK (used_count >= 0)
);

-- Kode voucher tidak peka huruf besar/kecil.
CREATE UNIQUE INDEX IF NOT EXISTS vouchers_code_uniq ON vouchers (UPPER(code));
CREATE INDEX IF NOT EXISTS vouchers_active_idx ON vouchers (active);

-- ---------------------------------------------------------------------------
-- Jejak voucher pada perjalanan: kode yang dipakai dan besar potongannya.
-- ---------------------------------------------------------------------------
ALTER TABLE trips ADD COLUMN IF NOT EXISTS voucher_code TEXT NOT NULL DEFAULT '';
ALTER TABLE trips ADD COLUMN IF NOT EXISTS discount_idr BIGINT NOT NULL DEFAULT 0;
