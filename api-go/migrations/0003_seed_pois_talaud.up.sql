-- 0003_seed_pois_talaud.up.sql
-- Data awal POI (point of interest) Kabupaten Kepulauan Talaud.
--
-- Semua koordinat berada di dalam bounding box resmi kabupaten
-- (lat 3.63–5.60, lng 126.55–127.17) dan mengikuti skema tabel `pois`
-- dari 0001_init.up.sql. Kolom `location` (geography POINT, 4326) bersifat
-- NOT NULL sehingga selalu diisi dari (lng, lat).
--
-- CATATAN: berkas ini dicatat checksum sha256-nya oleh runner migrasi,
-- jadi isinya harus final. Tidak perlu BEGIN/COMMIT (runner sudah memakai
-- transaksi tersendiri) dan tidak memakai ON CONFLICT (tanpa unique key).

-- ===========================================================================
-- Pulau Karakelang
-- ===========================================================================
INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Bandara Melonguane', 'AIRPORT', 'Karakelang', 'Desa Lumbaneng, Kec. Melonguane, Kab. Kepulauan Talaud', 4.0068, 126.6729, ST_SetSRID(ST_MakePoint(126.6729, 4.0068), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pelabuhan Melonguane', 'PORT', 'Karakelang', 'Kel. Melonguane, Kec. Melonguane, Kab. Kepulauan Talaud', 4.0101, 126.6805, ST_SetSRID(ST_MakePoint(126.6805, 4.0101), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pasar Melonguane', 'MARKET', 'Karakelang', 'Kel. Melonguane, Kec. Melonguane, Kab. Kepulauan Talaud', 4.0085, 126.6842, ST_SetSRID(ST_MakePoint(126.6842, 4.0085), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Kantor Bupati Kepulauan Talaud', 'GOVERNMENT', 'Karakelang', 'Kel. Melonguane, Kec. Melonguane, Kab. Kepulauan Talaud', 4.0072, 126.6855, ST_SetSRID(ST_MakePoint(126.6855, 4.0072), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('RSUD Kabupaten Kepulauan Talaud', 'HOSPITAL', 'Karakelang', 'Kel. Melonguane, Kec. Melonguane, Kab. Kepulauan Talaud', 4.0105, 126.6795, ST_SetSRID(ST_MakePoint(126.6795, 4.0105), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Hotel Melonguane Indah', 'HOTEL', 'Karakelang', 'Kel. Melonguane, Kec. Melonguane, Kab. Kepulauan Talaud', 4.0090, 126.6820, ST_SetSRID(ST_MakePoint(126.6820, 4.0090), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Wisata Pantai Melonguane', 'TOURISM', 'Karakelang', 'Kel. Melonguane, Kec. Melonguane, Kab. Kepulauan Talaud', 4.0125, 126.6890, ST_SetSRID(ST_MakePoint(126.6890, 4.0125), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pelabuhan Beo', 'PORT', 'Karakelang', 'Kel. Beo, Kec. Beo, Kab. Kepulauan Talaud', 4.2215, 126.7966, ST_SetSRID(ST_MakePoint(126.7966, 4.2215), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Terminal Beo', 'TERMINAL', 'Karakelang', 'Kel. Beo, Kec. Beo, Kab. Kepulauan Talaud', 4.2225, 126.7975, ST_SetSRID(ST_MakePoint(126.7975, 4.2225), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pasar Beo', 'MARKET', 'Karakelang', 'Kel. Beo, Kec. Beo, Kab. Kepulauan Talaud', 4.2196, 126.7972, ST_SetSRID(ST_MakePoint(126.7972, 4.2196), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('SMA Negeri 1 Beo', 'SCHOOL', 'Karakelang', 'Kel. Beo, Kec. Beo, Kab. Kepulauan Talaud', 4.2230, 126.7950, ST_SetSRID(ST_MakePoint(126.7950, 4.2230), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Kantor Bupati Talaud (Melonguane)', 'GOVERNMENT', 'Karakelang', 'Kel. Melonguane, Kec. Melonguane, Kab. Kepulauan Talaud', 4.0068, 126.6862, ST_SetSRID(ST_MakePoint(126.6862, 4.0068), 4326)::geography);

-- ===========================================================================
-- Pulau Salibabu
-- ===========================================================================
INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pelabuhan Lirung', 'PORT', 'Salibabu', 'Kel. Lirung, Kec. Lirung, Kab. Kepulauan Talaud', 3.9420, 126.6910, ST_SetSRID(ST_MakePoint(126.6910, 3.9420), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pasar Lirung', 'MARKET', 'Salibabu', 'Kel. Lirung, Kec. Lirung, Kab. Kepulauan Talaud', 3.9413, 126.6900, ST_SetSRID(ST_MakePoint(126.6900, 3.9413), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Puskesmas Lirung', 'HOSPITAL', 'Salibabu', 'Kel. Lirung, Kec. Lirung, Kab. Kepulauan Talaud', 3.9425, 126.6915, ST_SetSRID(ST_MakePoint(126.6915, 3.9425), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('SMP Negeri 1 Lirung', 'SCHOOL', 'Salibabu', 'Kel. Lirung, Kec. Lirung, Kab. Kepulauan Talaud', 3.9405, 126.6895, ST_SetSRID(ST_MakePoint(126.6895, 3.9405), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pelabuhan Kalongan', 'PORT', 'Salibabu', 'Desa Kalongan, Kec. Lirung, Kab. Kepulauan Talaud', 3.9111, 126.7000, ST_SetSRID(ST_MakePoint(126.7000, 3.9111), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Wisata Pantai Salibabu', 'TOURISM', 'Salibabu', 'Kec. Lirung, Kab. Kepulauan Talaud', 3.9380, 126.6880, ST_SetSRID(ST_MakePoint(126.6880, 3.9380), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Hotel Lirung Permai', 'HOTEL', 'Salibabu', 'Kel. Lirung, Kec. Lirung, Kab. Kepulauan Talaud', 3.9418, 126.6906, ST_SetSRID(ST_MakePoint(126.6906, 3.9418), 4326)::geography);

-- ===========================================================================
-- Pulau Kabaruan
-- ===========================================================================
INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pelabuhan Kabaruan', 'PORT', 'Kabaruan', 'Desa Mangaran, Kec. Kabaruan, Kab. Kepulauan Talaud', 4.7215, 126.8360, ST_SetSRID(ST_MakePoint(126.8360, 4.7215), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pasar Kabaruan', 'MARKET', 'Kabaruan', 'Desa Mangaran, Kec. Kabaruan, Kab. Kepulauan Talaud', 4.7205, 126.8350, ST_SetSRID(ST_MakePoint(126.8350, 4.7205), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Puskesmas Kabaruan', 'HOSPITAL', 'Kabaruan', 'Desa Mangaran, Kec. Kabaruan, Kab. Kepulauan Talaud', 4.7225, 126.8365, ST_SetSRID(ST_MakePoint(126.8365, 4.7225), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Kantor Camat Kabaruan', 'GOVERNMENT', 'Kabaruan', 'Desa Mangaran, Kec. Kabaruan, Kab. Kepulauan Talaud', 4.7211, 126.8356, ST_SetSRID(ST_MakePoint(126.8356, 4.7211), 4326)::geography);

-- ===========================================================================
-- Kepulauan Nanusa
-- ===========================================================================
INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pelabuhan Karatung', 'PORT', 'Nanusa', 'Desa Karatung, Kec. Nanusa, Kab. Kepulauan Talaud', 4.6900, 126.9050, ST_SetSRID(ST_MakePoint(126.9050, 4.6900), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Puskesmas Nanusa', 'HOSPITAL', 'Nanusa', 'Desa Karatung, Kec. Nanusa, Kab. Kepulauan Talaud', 4.6910, 126.9060, ST_SetSRID(ST_MakePoint(126.9060, 4.6910), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('SMP Negeri Nanusa', 'SCHOOL', 'Nanusa', 'Desa Karatung, Kec. Nanusa, Kab. Kepulauan Talaud', 4.6890, 126.9040, ST_SetSRID(ST_MakePoint(126.9040, 4.6890), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Kantor Camat Nanusa', 'GOVERNMENT', 'Nanusa', 'Desa Karatung, Kec. Nanusa, Kab. Kepulauan Talaud', 4.6920, 126.9070, ST_SetSRID(ST_MakePoint(126.9070, 4.6920), 4326)::geography);

-- ===========================================================================
-- Pulau Miangas
-- ===========================================================================
INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Pelabuhan Miangas', 'PORT', 'Miangas', 'Desa Miangas, Kec. Miangas, Kab. Kepulauan Talaud', 5.5560, 126.5840, ST_SetSRID(ST_MakePoint(126.5840, 5.5560), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Kantor Camat Miangas', 'GOVERNMENT', 'Miangas', 'Desa Miangas, Kec. Miangas, Kab. Kepulauan Talaud', 5.5565, 126.5850, ST_SetSRID(ST_MakePoint(126.5850, 5.5565), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Puskesmas Miangas', 'HOSPITAL', 'Miangas', 'Desa Miangas, Kec. Miangas, Kab. Kepulauan Talaud', 5.5555, 126.5835, ST_SetSRID(ST_MakePoint(126.5835, 5.5555), 4326)::geography);

INSERT INTO pois (name, category, island, address, lat, lng, location) VALUES
    ('Wisata Pantai Miangas', 'TOURISM', 'Miangas', 'Desa Miangas, Kec. Miangas, Kab. Kepulauan Talaud', 5.5540, 126.5870, ST_SetSRID(ST_MakePoint(126.5870, 5.5540), 4326)::geography);
