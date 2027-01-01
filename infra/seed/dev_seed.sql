-- infra/seed/dev_seed.sql
-- Seed data uji untuk stack pengembangan (spec §6.2: `make seed` mereset data uji).
--
-- Idempoten: aman dijalankan berulang. Kata sandi di-hash dengan bcrypt
-- (pgcrypto `crypt(..., gen_salt('bf', 12))`) sehingga kompatibel dengan
-- verifikasi `golang.org/x/crypto/bcrypt` di API.
--
-- Akun contoh (semua password minimal 8 karakter):
--   passenger@taxitalaud.test / Passenger#2026  (PASSENGER)
--   driver1@taxitalaud.test   / Driver#2026     (DRIVER, TAXI, APPROVED)
--   driver2@taxitalaud.test   / Driver#2026     (DRIVER, OJEK, APPROVED)
--   admin@taxitalaud.test     / Admin#2026      (ADMIN)
--
-- CATATAN: hanya untuk pengembangan. JANGAN muat berkas ini di produksi.

BEGIN;

-- ---------------------------------------------------------------------------
-- Akun dasar
-- ---------------------------------------------------------------------------
INSERT INTO users (id, email, phone, password_hash, full_name, roles, active_role, status)
VALUES
    ('11111111-1111-1111-1111-111111111111', 'passenger@taxitalaud.test', '+6281200000001',
     crypt('Passenger#2026', gen_salt('bf', 12)), 'Penumpang Contoh',
     ARRAY['PASSENGER']::TEXT[], 'PASSENGER', 'ACTIVE'),

    ('22222222-2222-2222-2222-222222222221', 'driver1@taxitalaud.test', '+6281200000002',
     crypt('Driver#2026', gen_salt('bf', 12)), 'Driver Taksi Contoh',
     ARRAY['PASSENGER', 'DRIVER']::TEXT[], 'DRIVER', 'ACTIVE'),

    ('22222222-2222-2222-2222-222222222222', 'driver2@taxitalaud.test', '+6281200000003',
     crypt('Driver#2026', gen_salt('bf', 12)), 'Driver Ojek Contoh',
     ARRAY['PASSENGER', 'DRIVER']::TEXT[], 'DRIVER', 'ACTIVE'),

    ('33333333-3333-3333-3333-333333333333', 'admin@taxitalaud.test', '+6281200000004',
     crypt('Admin#2026', gen_salt('bf', 12)), 'Administrator Contoh',
     ARRAY['ADMIN']::TEXT[], 'ADMIN', 'ACTIVE')
ON CONFLICT (email) DO UPDATE SET
    phone         = EXCLUDED.phone,
    password_hash = EXCLUDED.password_hash,
    full_name     = EXCLUDED.full_name,
    roles         = EXCLUDED.roles,
    active_role   = EXCLUDED.active_role,
    status        = EXCLUDED.status,
    updated_at    = now();

-- ---------------------------------------------------------------------------
-- Profil driver
-- ---------------------------------------------------------------------------
INSERT INTO drivers (user_id, license_number, vehicle_type, vehicle_plate, vehicle_brand, vehicle_color, status, is_online, rating, total_trips)
VALUES
    ('22222222-2222-2222-2222-222222222221', 'TALAUD-DRV-0001', 'TAXI', 'DB 1234 TA', 'Toyota Avanza', 'Putih', 'APPROVED', false, 4.90, 12),
    ('22222222-2222-2222-2222-222222222222', 'TALAUD-DRV-0002', 'OJEK', 'DB 5678 TA', 'Honda Vario',  'Hitam', 'APPROVED', false, 4.75, 30)
ON CONFLICT (user_id) DO UPDATE SET
    license_number = EXCLUDED.license_number,
    vehicle_type   = EXCLUDED.vehicle_type,
    vehicle_plate  = EXCLUDED.vehicle_plate,
    vehicle_brand  = EXCLUDED.vehicle_brand,
    vehicle_color  = EXCLUDED.vehicle_color,
    status         = EXCLUDED.status,
    is_online      = EXCLUDED.is_online,
    rating         = EXCLUDED.rating,
    total_trips    = EXCLUDED.total_trips,
    updated_at     = now();

-- ---------------------------------------------------------------------------
-- Reset trip milik akun contoh, lalu isi riwayat contoh yang sudah selesai.
-- ---------------------------------------------------------------------------
DELETE FROM trips
WHERE passenger_id IN ('11111111-1111-1111-1111-111111111111',
                       '22222222-2222-2222-2222-222222222221',
                       '22222222-2222-2222-2222-222222222222')
   OR driver_id IN ('22222222-2222-2222-2222-222222222221',
                    '22222222-2222-2222-2222-222222222222');

-- Riwayat 1: Melonguane (Bandara) -> Beo (Pelabuhan), TAXI, selesai.
INSERT INTO trips (
    id, passenger_id, driver_id, status, vehicle_type,
    pickup_lat, pickup_lng, pickup_address, pickup_geog,
    dropoff_lat, dropoff_lng, dropoff_address, dropoff_geog,
    distance_km, duration_min, fare_idr, pricing_snapshot,
    requested_at, assigned_at, arriving_at, started_at, completed_at
) VALUES (
    'aaaaaaaa-0000-0000-0000-000000000001',
    '11111111-1111-1111-1111-111111111111',
    '22222222-2222-2222-2222-222222222221',
    'COMPLETED', 'TAXI',
    4.0068, 126.6729, 'Bandara Melonguane', ST_SetSRID(ST_MakePoint(126.6729, 4.0068), 4326)::geography,
    4.2215, 126.7966, 'Pelabuhan Beo',      ST_SetSRID(ST_MakePoint(126.7966, 4.2215), 4326)::geography,
    26.500, 42.00, 171000, '{"vehicle_type":"TAXI","base_fare":12000,"per_km":6000,"minimum_fare":20000}'::JSONB,
    now() - interval '2 days', now() - interval '2 days', now() - interval '2 days',
    now() - interval '2 days', now() - interval '2 days' + interval '42 minutes'
);

-- Riwayat 2: Pasar Lirung -> Pelabuhan Lirung, OJEK, selesai.
INSERT INTO trips (
    id, passenger_id, driver_id, status, vehicle_type,
    pickup_lat, pickup_lng, pickup_address, pickup_geog,
    dropoff_lat, dropoff_lng, dropoff_address, dropoff_geog,
    distance_km, duration_min, fare_idr, pricing_snapshot,
    requested_at, assigned_at, arriving_at, started_at, completed_at
) VALUES (
    'aaaaaaaa-0000-0000-0000-000000000002',
    '11111111-1111-1111-1111-111111111111',
    '22222222-2222-2222-2222-222222222222',
    'COMPLETED', 'OJEK',
    3.9413, 126.6900, 'Pasar Lirung',      ST_SetSRID(ST_MakePoint(126.6900, 3.9413), 4326)::geography,
    3.9420, 126.6910, 'Pelabuhan Lirung',  ST_SetSRID(ST_MakePoint(126.6910, 3.9420), 4326)::geography,
    1.200, 5.00, 8000, '{"vehicle_type":"OJEK","base_fare":8000,"per_km":3500,"minimum_fare":8000}'::JSONB,
    now() - interval '1 day', now() - interval '1 day', now() - interval '1 day',
    now() - interval '1 day', now() - interval '1 day' + interval '5 minutes'
);

-- ---------------------------------------------------------------------------
-- Ringkasan
-- ---------------------------------------------------------------------------
SELECT 'users'   AS tabel, count(*) AS jumlah FROM users WHERE email LIKE '%@taxitalaud.test'
UNION ALL
SELECT 'drivers' AS tabel, count(*) FROM drivers WHERE user_id IN ('22222222-2222-2222-2222-222222222221', '22222222-2222-2222-2222-222222222222')
UNION ALL
SELECT 'trips'   AS tabel, count(*) FROM trips WHERE passenger_id = '11111111-1111-1111-1111-111111111111';

COMMIT;
