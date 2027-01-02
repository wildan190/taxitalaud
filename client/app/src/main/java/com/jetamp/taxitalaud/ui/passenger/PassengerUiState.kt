package com.jetamp.taxitalaud.ui.passenger

import com.jetamp.taxitalaud.data.model.Announcement
import com.jetamp.taxitalaud.data.model.EstimateResponse
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Geofence
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.data.model.VoucherPreviewResponse

// Status layar penumpang: data wilayah, pilihan titik, estimasi, dan trip aktif.
data class PassengerUiState(
    val loading: Boolean = false,
    val error: String? = null,
    val info: String? = null,
    val geofence: Geofence? = null,
    val pois: List<Poi> = emptyList(),
    val islands: List<String> = emptyList(),
    val announcements: List<Announcement> = emptyList(),
    val pickup: GeoPoint? = null,
    val pickupLabel: String = "",
    val dropoff: GeoPoint? = null,
    val dropoffLabel: String = "",
    // Detail alamat tujuan dari penumpang (patokan, warna rumah, dsb.).
    val dropoffDetail: String = "",
    // Geometri rute untuk digambar di peta (pratinjau & trip aktif).
    val route: List<GeoPoint> = emptyList(),
    // Posisi live driver (dari peristiwa driver.location) saat menuju penumpang.
    val driverPoint: GeoPoint? = null,
    // Geometri rute driver -> titik jemput, diperbarui selama fase penjemputan.
    val pickupRoute: List<GeoPoint> = emptyList(),
    val vehicleType: String = "TAXI",
    // Metode pembayaran pilihan penumpang (CASH/MIDTRANS). Kosong = ikuti server.
    val paymentMethod: String = "",
    val estimate: EstimateResponse? = null,
    // Kode voucher yang diketik penumpang dan hasil pemeriksaannya (potongan).
    val voucherCode: String = "",
    val voucherPreview: VoucherPreviewResponse? = null,
    val voucherChecking: Boolean = false,
    val activeTrip: Trip? = null,
    // Menandai intent pembayaran Midtrans sedang diminta dari server.
    val paymentInProgress: Boolean = false,
    // URL halaman pembayaran yang perlu dibuka UI; dikosongkan setelah dibuka.
    val paymentRedirectUrl: String? = null,
    // Pengguna sudah membuka halaman pembayaran & menunggu kembali untuk cek status.
    val awaitingPaymentReturn: Boolean = false,
    val history: List<Trip> = emptyList(),
    // Perjalanan selesai yang menunggu penilaian penumpang.
    val pendingRating: Trip? = null,
    val ratingSubmitting: Boolean = false,
    val realtimeConnected: Boolean = false,
)
