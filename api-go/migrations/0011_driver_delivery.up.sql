-- 0011_driver_delivery.up.sql
-- Penanda driver yang juga bersedia melayani order antar paket (GoKirim).
ALTER TABLE drivers ADD COLUMN IF NOT EXISTS can_serve_delivery BOOLEAN NOT NULL DEFAULT false;
