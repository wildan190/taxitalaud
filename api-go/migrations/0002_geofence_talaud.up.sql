-- 0002_geofence_talaud.up.sql
-- Geofence default Kabupaten Kepulauan Talaud + tarif default.
--
-- PENTING (baca sebelum produksi):
--   * Bounding box memakai batas resmi kabupaten 3°38'00"–5°33'00" LU / 126°38'00"–127°10'00" BT
--     dengan margin kecil 0.05° agar pulau terluar (Miangas, Nanusa) tidak terpotong garis batas.
--   * Polygon di bawah adalah polygon KASAR tingkat pulau (akurasi ±1–2 km) untuk keperluan
--     demo/dev dan uji geofence. Polygon ini BUKAN hasil digitasi garis pantai resmi.
--   * Sebelum produksi: ganti dengan digitasi resmi melalui
--     PUT /api/v1/admin/geofence (lihat apps docs/openapi.yaml).
--
-- Bila pertanyaan "titik ini di Talaud atau tidak" perlu kepastian hukum,
-- gunakan data batas wilayah dari BIG/Ina-Geoportal, bukan file ini.

INSERT INTO geofences (name, area, min_lat, min_lng, max_lat, max_lng, active)
VALUES (
    'TALAUD',
    'MULTIPOLYGON(
        ((126.62 3.88, 126.72 3.86, 126.80 3.95, 126.90 4.06, 126.88 4.18, 126.83 4.30, 126.78 4.40, 126.72 4.45, 126.66 4.36, 126.64 4.22, 126.61 4.06, 126.62 3.88)),
        ((126.66 3.90, 126.73 3.89, 126.75 3.96, 126.70 4.00, 126.65 3.97, 126.66 3.90)),
        ((126.63 3.66, 126.72 3.65, 126.76 3.72, 126.73 3.81, 126.66 3.82, 126.62 3.74, 126.63 3.66)),
        ((126.95 4.58, 127.10 4.58, 127.15 4.72, 127.05 4.86, 126.96 4.80, 126.95 4.58)),
        ((126.57 5.54, 126.61 5.54, 126.62 5.58, 126.58 5.59, 126.56 5.57, 126.57 5.54))
    )'::geography,
    3.63, 126.55, 5.60, 127.17, true
)
ON CONFLICT (name) DO NOTHING;

INSERT INTO pricing (vehicle_type, base_fare, per_km, per_minute, minimum_fare, surge_multiplier, cancel_fee)
VALUES
    ('TAXI', 12000, 6000, 500, 25000, 1.00, 5000),
    ('OJEK', 8000, 3500, 300, 12000, 1.00, 3000)
ON CONFLICT (vehicle_type) DO NOTHING;
