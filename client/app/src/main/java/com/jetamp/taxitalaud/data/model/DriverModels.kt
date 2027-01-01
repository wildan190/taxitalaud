package com.jetamp.taxitalaud.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// DTO driver: profil, tawaran order, pendapatan harian, dan heartbeat lokasi.
// Mengikuti kontrak OpenAPI di `api-go/docs/openapi.yaml`.

@Serializable
data class Driver(
    @SerialName("user_id") val userId: String = "",
    @SerialName("full_name") val fullName: String = "",
    val phone: String = "",
    @SerialName("license_number") val licenseNumber: String = "",
    @SerialName("vehicle_type") val vehicleType: String = "TAXI",
    @SerialName("vehicle_plate") val vehiclePlate: String = "",
    @SerialName("vehicle_brand") val vehicleBrand: String = "",
    @SerialName("vehicle_color") val vehicleColor: String = "",
    val status: String = "PENDING",
    @SerialName("is_online") val isOnline: Boolean = false,
    val rating: Double = 5.0,
    @SerialName("rating_count") val ratingCount: Int = 0,
    @SerialName("total_trips") val totalTrips: Int = 0,
    @SerialName("last_point") val lastPoint: GeoPoint? = null,
    @SerialName("last_location_at") val lastLocationAt: String? = null,
    @SerialName("created_at") val createdAt: String? = null,
)

@Serializable
data class Offer(
    @SerialName("trip_id") val tripId: String = "",
    @SerialName("driver_id") val driverId: String = "",
    @SerialName("vehicle_type") val vehicleType: String = "TAXI",
    val pickup: GeoPoint = GeoPoint(),
    val dropoff: GeoPoint = GeoPoint(),
    @SerialName("pickup_address") val pickupAddress: String = "",
    @SerialName("dropoff_address") val dropoffAddress: String = "",
    @SerialName("distance_km") val distanceKm: Double = 0.0,
    @SerialName("fare_idr") val fareIdr: Long = 0,
    @SerialName("passenger_name") val passengerName: String = "",
    @SerialName("driver_distance_km") val driverDistanceKm: Double = 0.0,
    @SerialName("expires_at") val expiresAt: String? = null,
    @SerialName("created_at") val createdAt: String? = null,
)

@Serializable
data class OfferPage(val items: List<Offer> = emptyList())

@Serializable
data class EarningsResponse(
    val date: String = "",
    @SerialName("total_trips") val totalTrips: Int = 0,
    @SerialName("total_fare_idr") val totalFareIdr: Long = 0,
    @SerialName("completed_trips") val completedTrips: Int = 0,
    @SerialName("cancelled_trips") val cancelledTrips: Int = 0,
    val items: List<Trip> = emptyList(),
)

@Serializable
data class DriverStatusBody(val status: String, val lat: Double? = null, val lng: Double? = null)

@Serializable
data class LocationBody(
    val lat: Double,
    val lng: Double,
    val heading: Double? = null,
    @SerialName("speed_kmh") val speedKmh: Double? = null,
)

@Serializable
data class LocationAck(
    val accepted: Boolean = true,
    @SerialName("heartbeat_ttl_seconds") val heartbeatTtlSeconds: Int = 0,
    @SerialName("updated_at") val updatedAt: String? = null,
)
