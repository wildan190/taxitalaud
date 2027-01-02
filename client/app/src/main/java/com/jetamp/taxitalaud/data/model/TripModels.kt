package com.jetamp.taxitalaud.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

// DTO perjalanan: penawaran tarif, permintaan, entitas trip, rute, pembayaran,
// penilaian, dan pesan realtime.
// Mengikuti kontrak OpenAPI di `api-go/docs/openapi.yaml`.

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
    // Kode voucher diskon opsional. Kosong = tanpa potongan.
    @SerialName("voucher_code") val voucherCode: String = "",
    // Keterangan barang untuk layanan antar paket (GoKirim).
    @SerialName("cargo_description") val cargoDescription: String = "",
    @SerialName("cargo_recipient_name") val cargoRecipientName: String = "",
    @SerialName("cargo_recipient_phone") val cargoRecipientPhone: String = "",
    // Jenis perahu untuk Charter Laut (SPEEDBOAT/KATINTING/PERAHU_TRADISIONAL/KAPAL_FERI).
    @SerialName("boat_type") val boatType: String = "",
    // Opt-in pemakaian poin bonus untuk memotong harga. false = poin tidak dipakai.
    @SerialName("use_points") val usePoints: Boolean = false,
)

// Permintaan pemeriksaan kode voucher untuk sebuah tarif sebelum memesan.
@Serializable
data class VoucherPreviewRequest(
    val code: String,
    @SerialName("fare_idr") val fareIdr: Long,
)

// Hasil pemeriksaan kode voucher: besar potongan dan total setelah potongan.
@Serializable
data class VoucherPreviewResponse(
    val code: String = "",
    val description: String = "",
    @SerialName("discount_type") val discountType: String = "PERCENT",
    @SerialName("discount_value") val discountValue: Long = 0,
    @SerialName("discount_idr") val discountIdr: Long = 0,
    @SerialName("total_idr") val totalIdr: Long = 0,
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
    // Kode voucher yang dipakai (kosong bila tanpa voucher) dan besar potongannya.
    @SerialName("voucher_code") val voucherCode: String = "",
    @SerialName("discount_idr") val discountIdr: Long = 0,
    // Keterangan barang (GoKirim) dan jenis perahu (Charter Laut).
    @SerialName("cargo_description") val cargoDescription: String = "",
    @SerialName("cargo_recipient_name") val cargoRecipientName: String = "",
    @SerialName("cargo_recipient_phone") val cargoRecipientPhone: String = "",
    @SerialName("boat_type") val boatType: String = "",
    // Poin bonus: yang diperoleh, yang ditukar, dan nilai potongannya.
    @SerialName("points_earned") val pointsEarned: Long = 0,
    @SerialName("points_redeemed") val pointsRedeemed: Long = 0,
    @SerialName("points_discount_idr") val pointsDiscountIdr: Long = 0,
    // Tarif penuh yang diterima driver (tanpa potongan poin/voucher).
    @SerialName("driver_fare_idr") val driverFareIdr: Long = 0,
    val quote: Quote? = null,
    // Metode pembayaran yang dipakai pada perjalanan ini (CASH/MIDTRANS).
    @SerialName("payment_method") val paymentMethod: String = "CASH",
    // Status pembayaran perjalanan (mis. PENDING/PAID/FAILED). Kosong bila belum ada.
    @SerialName("payment_status") val paymentStatus: String = "",
    // Detail kanal pembayaran Midtrans Core API (VA/bill/QR) untuk trip ini.
    @SerialName("payment_channel") val paymentChannel: String = "",
    @SerialName("payment_number") val paymentNumber: String = "",
    @SerialName("payment_biller_code") val paymentBillerCode: String = "",
    @SerialName("payment_qr_url") val paymentQrUrl: String = "",
    @SerialName("payment_expires_at") val paymentExpiresAt: String? = null,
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

@Serializable
data class TripPage(
    val items: List<Trip> = emptyList(),
    val total: Int = 0,
    val limit: Int = 0,
    val offset: Int = 0,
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
data class TripStatusBody(val status: String, val lat: Double? = null, val lng: Double? = null)

@Serializable
data class CancelBody(val reason: String = "")

// Kanal pembayaran Midtrans yang dipilih penumpang saat membuat intent pembayaran.
@Serializable
data class PaymentChannelBody(val channel: String)

// Respons pembuatan intent pembayaran untuk sebuah perjalanan. Untuk kanal Core
// API (QRIS/bank) instruksi dibawa pada `number`/`biller_code`/`qr_url`;
// `redirect_url` hanya terisi untuk kanal Snap (DANA).
@Serializable
data class PaymentIntentResponse(
    val provider: String = "MIDTRANS",
    val channel: String = "",
    val token: String = "",
    @SerialName("redirect_url") val redirectUrl: String = "",
    val number: String = "",
    @SerialName("biller_code") val billerCode: String = "",
    @SerialName("qr_url") val qrUrl: String = "",
    @SerialName("expires_at") val expiresAt: String? = null,
)

@Serializable
data class WsMessage(
    val type: String = "",
    @SerialName("trip_id") val tripId: String? = null,
    val data: JsonElement? = null,
    val at: String? = null,
)
