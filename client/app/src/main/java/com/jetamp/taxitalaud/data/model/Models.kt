package com.jetamp.taxitalaud.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

// DTO (Data Transfer Object) aplikasi Taxi Talaud.
// Seluruh bentuk mengikuti kontrak OpenAPI di `api-go/docs/openapi.yaml`.
// Setiap kolom opsional diberi nilai bawaan agar JSON yang belum lengkap
// (mis. saat fitur belum diisi server) tetap dapat dideserialisasi.

@Serializable
data class GeoPoint(val lat: Double = 0.0, val lng: Double = 0.0)

@Serializable
data class AuthUser(
    val id: String = "",
    @SerialName("full_name") val fullName: String = "",
    val roles: List<String> = emptyList(),
    @SerialName("active_role") val activeRole: String = "PASSENGER",
)

@Serializable
data class TokenPair(
    @SerialName("access_token") val accessToken: String = "",
    @SerialName("refresh_token") val refreshToken: String = "",
    @SerialName("token_type") val tokenType: String = "Bearer",
    @SerialName("expires_in") val expiresIn: Long = 0,
    @SerialName("expires_at") val expiresAt: String? = null,
    @SerialName("refresh_expires_at") val refreshExpiresAt: String? = null,
)

@Serializable
data class AuthSession(
    val user: AuthUser,
    val tokens: TokenPair,
    @SerialName("driver_status") val driverStatus: String? = null,
)

@Serializable
data class LoginRequest(val login: String, val password: String, val role: String? = null)

@Serializable
data class OtpRequestBody(val phone: String)

@Serializable
data class OtpRequestResponse(
    @SerialName("expires_at") val expiresAt: String? = null,
    @SerialName("dev_code") val devCode: String? = null,
)

@Serializable
data class OtpVerifyBody(val phone: String, val code: String)

@Serializable
data class RefreshBody(@SerialName("refresh_token") val refreshToken: String)

@Serializable
data class SwitchRoleBody(val role: String)

@Serializable
data class ApiError(
    val code: String = "",
    val message: String = "",
    val details: JsonElement? = null,
    @SerialName("request_id") val requestId: String? = null,
)

@Serializable
data class MeResponse(
    val user: AuthUser,
    val email: String = "",
    val phone: String = "",
    val status: String = "ACTIVE",
    val driver: Driver? = null,
)

@Serializable
data class Bbox(
    @SerialName("min_lat") val minLat: Double = 0.0,
    @SerialName("min_lng") val minLng: Double = 0.0,
    @SerialName("max_lat") val maxLat: Double = 0.0,
    @SerialName("max_lng") val maxLng: Double = 0.0,
)

@Serializable
data class Geofence(
    val name: String = "TALAUD",
    val bbox: Bbox = Bbox(),
    // Setiap cincin polygon: daftar titik [lat, lng].
    val polygons: List<List<List<Double>>> = emptyList(),
    @SerialName("updated_at") val updatedAt: String? = null,
)

@Serializable
data class Poi(
    val id: String = "",
    val name: String = "",
    val category: String = "",
    val island: String = "",
    val address: String = "",
    val lat: Double = 0.0,
    val lng: Double = 0.0,
)

@Serializable
data class PoiPage(val items: List<Poi> = emptyList(), val islands: List<String> = emptyList())

@Serializable
data class Announcement(
    val id: String = "",
    val title: String = "",
    val body: String = "",
    val audience: String = "ALL",
    val severity: String = "INFO",
    val active: Boolean = true,
    @SerialName("published_at") val publishedAt: String? = null,
)

@Serializable
data class AnnouncementPage(val items: List<Announcement> = emptyList())

@Serializable
data class Quote(
    @SerialName("pricing_id") val pricingId: String = "",
    @SerialName("vehicle_type") val vehicleType: String = "TAXI",
    @SerialName("distance_km") val distanceKm: Double = 0.0,
    @SerialName("duration_min") val durationMin: Double = 0.0,
    @SerialName("base_fare") val baseFare: Long = 0,
    @SerialName("distance_fare") val distanceFare: Long = 0,
    @SerialName("time_fare") val timeFare: Long = 0,
    val subtotal: Long = 0,
    @SerialName("surge_multiplier") val surgeMultiplier: Double = 1.0,
    @SerialName("surge_amount") val surgeAmount: Long = 0,
    @SerialName("minimum_fare") val minimumFare: Long = 0,
    @SerialName("minimum_top_up") val minimumTopUp: Long = 0,
    val total: Long = 0,
    val currency: String = "IDR",
)

@Serializable
data class EstimateRequest(
    val pickup: GeoPoint,
    val dropoff: GeoPoint,
    @SerialName("vehicle_type") val vehicleType: String,
)

@Serializable
data class EstimateResponse(
    val quote: Quote,
    val options: List<Quote> = emptyList(),
    @SerialName("average_speed_kmh") val averageSpeedKmh: Double = 0.0,
    // Metode pembayaran yang sedang aktif menurut server (mis. CASH, MIDTRANS).
    @SerialName("payment_methods") val paymentMethods: List<String> = emptyList(),
    // Geometri rute pratinjau: daftar titik [lat, lng]. Kosong bila belum tersedia.
    @SerialName("route_geometry") val routeGeometry: List<List<Double>> = emptyList(),
)

// Geometri rute perjalanan dari endpoint GET /api/v1/trips/{tripId}/route.
// `geometry` berupa daftar titik [lat, lng].
@Serializable
data class RouteResponse(
    @SerialName("distance_km") val distanceKm: Double = 0.0,
    @SerialName("duration_min") val durationMin: Double = 0.0,
    val geometry: List<List<Double>> = emptyList(),
)

@Serializable
data class CreateTripRequest(
    val pickup: GeoPoint,
    val dropoff: GeoPoint,
    @SerialName("pickup_address") val pickupAddress: String = "",
    @SerialName("dropoff_address") val dropoffAddress: String = "",
    @SerialName("vehicle_type") val vehicleType: String,
    // Metode pembayaran pilihan penumpang (CASH/MIDTRANS). Kosong = ikuti server.
    @SerialName("payment_method") val paymentMethod: String = "",
)

@Serializable
data class Trip(
    val id: String = "",
    val status: String = "REQUESTED",
    @SerialName("vehicle_type") val vehicleType: String = "TAXI",
    @SerialName("passenger_id") val passengerId: String = "",
    @SerialName("passenger_name") val passengerName: String = "",
    @SerialName("driver_id") val driverId: String? = null,
    @SerialName("driver_name") val driverName: String = "",
    @SerialName("driver_phone") val driverPhone: String = "",
    @SerialName("driver_plate") val driverPlate: String = "",
    @SerialName("driver_point") val driverPoint: GeoPoint? = null,
    val pickup: GeoPoint = GeoPoint(),
    @SerialName("pickup_address") val pickupAddress: String = "",
    val dropoff: GeoPoint = GeoPoint(),
    @SerialName("dropoff_address") val dropoffAddress: String = "",
    @SerialName("distance_km") val distanceKm: Double = 0.0,
    @SerialName("duration_min") val durationMin: Double = 0.0,
    @SerialName("fare_idr") val fareIdr: Long = 0,
    val quote: Quote? = null,
    // Metode pembayaran yang dipakai pada perjalanan ini (CASH/MIDTRANS).
    @SerialName("payment_method") val paymentMethod: String = "CASH",
    // Status pembayaran perjalanan (mis. PENDING/PAID/FAILED). Kosong bila belum ada.
    @SerialName("payment_status") val paymentStatus: String = "",
    // Penilaian penumpang atas perjalanan (1–5) bila sudah dinilai.
    val rating: Int? = null,
    @SerialName("rating_comment") val ratingComment: String = "",
    @SerialName("cancel_reason") val cancelReason: String = "",
    @SerialName("requested_at") val requestedAt: String? = null,
    @SerialName("assigned_at") val assignedAt: String? = null,
    @SerialName("arriving_at") val arrivingAt: String? = null,
    @SerialName("started_at") val startedAt: String? = null,
    @SerialName("completed_at") val completedAt: String? = null,
    @SerialName("cancelled_at") val cancelledAt: String? = null,
)

@Serializable
data class TripResponse(val trip: Trip, @SerialName("offered_drivers") val offeredDrivers: Int = 0)

// Menandakan pembayaran perjalanan sudah lunas (agar tombol bayar tak ditampilkan lagi).
val Trip.isPaid: Boolean
    get() = paymentStatus.uppercase() in setOf("PAID", "SETTLED", "SUCCESS", "CAPTURE", "SETTLEMENT")

// Respons pembuatan intent pembayaran (Midtrans Snap) untuk sebuah perjalanan.
// `redirect_url` adalah halaman pembayaran yang dibuka di peramban.
@Serializable
data class PaymentIntentResponse(
    val provider: String = "MIDTRANS",
    val token: String = "",
    @SerialName("redirect_url") val redirectUrl: String = "",
)

// Payload penilaian penumpang atas perjalanan yang sudah selesai.
@Serializable
data class RatingBody(val score: Int, val comment: String = "")

// Hasil penilaian beserta agregat rating driver terbaru.
@Serializable
data class RatingResponse(
    @SerialName("trip_id") val tripId: String = "",
    val score: Int = 0,
    val comment: String = "",
    @SerialName("driver_id") val driverId: String = "",
    @SerialName("driver_rating") val driverRating: Double = 0.0,
    @SerialName("driver_rating_count") val driverRatingCount: Int = 0,
    @SerialName("created_at") val createdAt: String? = null,
)

@Serializable
data class TripPage(
    val items: List<Trip> = emptyList(),
    val total: Int = 0,
    val limit: Int = 0,
    val offset: Int = 0,
)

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

@Serializable
data class TripStatusBody(val status: String, val lat: Double? = null, val lng: Double? = null)

@Serializable
data class CancelBody(val reason: String = "")

@Serializable
data class WsMessage(
    val type: String = "",
    @SerialName("trip_id") val tripId: String? = null,
    val data: JsonElement? = null,
    val at: String? = null,
)
