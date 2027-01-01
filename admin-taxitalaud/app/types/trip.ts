/**
 * Tipe trip dan tarif trip API Taxi Talaud.
 */

import type { TripStatus, VehicleType, PaymentMethod } from './enums'
import type { GeoPoint } from './common'

/** Kutipan tarif trip. */
export interface Quote {
  pricing_id?: string
  vehicle_type?: VehicleType
  distance_km?: number
  duration_min?: number
  base_fare?: number
  distance_fare?: number
  time_fare?: number
  subtotal?: number
  surge_multiplier?: number
  surge_amount?: number
  minimum_fare?: number
  minimum_top_up?: number
  total?: number
  currency?: string
}

/** Data trip lengkap. */
export interface Trip {
  id: string
  status: TripStatus
  vehicle_type: VehicleType
  passenger_id?: string
  passenger_name?: string
  driver_id?: string | null
  driver_name?: string
  driver_phone?: string
  driver_plate?: string
  driver_point?: GeoPoint
  pickup?: GeoPoint
  pickup_address?: string
  dropoff?: GeoPoint
  dropoff_address?: string
  distance_km?: number
  duration_min?: number
  fare_idr?: number
  quote?: Quote
  payment_method?: PaymentMethod
  rating?: number | null
  rating_comment?: string
  cancel_reason?: string
  requested_at?: string
  assigned_at?: string | null
  arriving_at?: string | null
  started_at?: string | null
  completed_at?: string | null
  cancelled_at?: string | null
}

/** Halaman daftar trip. */
export interface TripPage {
  items: Trip[]
  total: number
  limit: number
  offset: number
}

/** Filter daftar trip admin. */
export interface TripFilters {
  status?: string
  vehicle_type?: VehicleType
  driver_id?: string
  from?: string
  to?: string
  limit?: number
  offset?: number
}

/** Geometri rute trip dari `GET /api/v1/trips/{tripId}/route`. */
export interface TripRoute {
  /** Jarak tempuh dalam kilometer. */
  distance_km: number
  /** Estimasi durasi dalam menit. */
  duration_min: number
  /** Rangkaian titik rute `[lat, lng]`. */
  geometry: number[][]
}

/** Titik trip aktif untuk monitoring. */
export interface ActiveTripPoint {
  trip_id: string
  status: TripStatus
  vehicle_type: VehicleType
  passenger_name?: string
  driver_name?: string
  driver_phone?: string
  driver_point?: GeoPoint
  pickup?: GeoPoint
  dropoff?: GeoPoint
  fare_idr?: number
  updated_at?: string
}

/** KPI dashboard admin. */
export interface TripStats {
  trips_today: number
  active_trips: number
  drivers_online: number
  completed_today: number
  cancelled_today: number
  completion_rate: number
  revenue_today_idr: number
}
