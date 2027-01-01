-- 0004_trip_rating.up.sql
-- (a) Menutup dua celah race condition pada pembuatan/pengambilan order dengan
--     batasan unik tingkat database, dan
--     (b) menambah logika penilaian (rating) penumpang terhadap driver.

-- ---------------------------------------------------------------------------
-- 1. Rapikan data lama sebelum batasan unik dipasang.
--    Bila sudah ada lebih dari satu trip aktif untuk penumpang/driver yang
--    sama, pembuatan index di bawah akan gagal. Trip aktif terlama
--    dibatalkan otomatis agar data tetap konsisten (satu trip aktif saja).
-- ---------------------------------------------------------------------------
UPDATE trips
SET status        = 'CANCELLED',
    cancelled_at  = now(),
    cancel_reason = 'dibatalkan otomatis saat migrasi: duplikat trip aktif',
    updated_at    = now()
WHERE status IN ('REQUESTED', 'DRIVER_ASSIGNED', 'DRIVER_ARRIVING', 'IN_PROGRESS')
  AND id NOT IN (
      SELECT DISTINCT ON (passenger_id) id
      FROM trips
      WHERE status IN ('REQUESTED', 'DRIVER_ASSIGNED', 'DRIVER_ARRIVING', 'IN_PROGRESS')
      ORDER BY passenger_id, created_at DESC, id
  );

UPDATE trips
SET status        = 'CANCELLED',
    cancelled_at  = now(),
    cancel_reason = 'dibatalkan otomatis saat migrasi: duplikat trip aktif',
    updated_at    = now()
WHERE status IN ('REQUESTED', 'DRIVER_ASSIGNED', 'DRIVER_ARRIVING', 'IN_PROGRESS')
  AND driver_id IS NOT NULL
  AND id NOT IN (
      SELECT DISTINCT ON (driver_id) id
      FROM trips
      WHERE status IN ('REQUESTED', 'DRIVER_ASSIGNED', 'DRIVER_ARRIVING', 'IN_PROGRESS')
        AND driver_id IS NOT NULL
      ORDER BY driver_id, created_at DESC, id
  );

-- ---------------------------------------------------------------------------
-- 2. Satu trip aktif per penumpang (menutup race "read lalu insert" pada
--    PembuatanTrip: dua request paralel kini pasti gagal di database).
-- ---------------------------------------------------------------------------
CREATE UNIQUE INDEX IF NOT EXISTS trips_active_passenger_uniq
    ON trips (passenger_id)
    WHERE status IN ('REQUESTED', 'DRIVER_ASSIGNED', 'DRIVER_ARRIVING', 'IN_PROGRESS');

-- ---------------------------------------------------------------------------
-- 3. Satu trip aktif per driver (menutup race "driver mengambil dua order").
--    driver_id NULL tidak saling bentrok sehingga trip REQUESTED tetap aman.
-- ---------------------------------------------------------------------------
CREATE UNIQUE INDEX IF NOT EXISTS trips_active_driver_uniq
    ON trips (driver_id)
    WHERE status IN ('REQUESTED', 'DRIVER_ASSIGNED', 'DRIVER_ARRIVING', 'IN_PROGRESS')
      AND driver_id IS NOT NULL;

-- ---------------------------------------------------------------------------
-- 4. Penilaian penumpang atas satu perjalanan yang sudah selesai.
--    Satu trip hanya boleh dinilai sekali (UNIQUE pada trip_id).
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS trip_ratings (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_id      UUID        NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    passenger_id UUID        NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    driver_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    score        SMALLINT    NOT NULL,
    comment      TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT trip_ratings_trip_uniq UNIQUE (trip_id),
    CONSTRAINT trip_ratings_score_chk CHECK (score BETWEEN 1 AND 5)
);

CREATE INDEX IF NOT EXISTS trip_ratings_driver_idx ON trip_ratings (driver_id, created_at DESC);

-- ---------------------------------------------------------------------------
-- 5. Jumlah penilaian yang menyusun rata-rata drivers.rating.
-- ---------------------------------------------------------------------------
ALTER TABLE drivers ADD COLUMN IF NOT EXISTS rating_count INTEGER NOT NULL DEFAULT 0;
