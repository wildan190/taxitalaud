package com.jetamp.taxitalaud.ui.passenger

import com.jetamp.taxitalaud.data.model.Announcement
import com.jetamp.taxitalaud.data.model.EstimateResponse
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Geofence
import com.jetamp.taxitalaud.data.model.MeResponse
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.model.PointEntry
import com.jetamp.taxitalaud.data.model.TopUp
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
    // Keterangan barang untuk layanan antar paket (GoKirim).
    val cargoDescription: String = "",
    val cargoRecipientName: String = "",
    val cargoRecipientPhone: String = "",
    // Jenis perahu pilihan untuk Charter Laut (mis. SPEEDBOAT/KATINTING).
    val boatType: String = "",
    // Penumpang bersedia memakai poin bonus untuk memotong harga (opt-in).
    val usePoints: Boolean = true,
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
    // Instruksi pembayaran Core API (VA/bill/QR) untuk trip aktif. Terisi setelah
    // kanal dipilih; null bila tidak ada instruksi yang sedang ditampilkan.
    val paymentCharge: PaymentChargeInfo? = null,
    val history: List<Trip> = emptyList(),
    // Perjalanan selesai yang menunggu penilaian penumpang.
    val pendingRating: Trip? = null,
    val ratingSubmitting: Boolean = false,
    val realtimeConnected: Boolean = false,
    // Profil akun dari server (email, telepon, status). Null = belum dimuat;
    // halaman Akun tetap tampil memakai data sesi bila ini belum tersedia.
    val profile: MeResponse? = null,
    // Saldo dompet OrangePay (Rupiah). Null = belum dimuat dari server.
    val walletBalance: Long? = null,
    // Saldo poin bonus (10 poin per kelipatan Rp10.000 tiap transaksi). 1 poin = Rp1.
    val pointsBalance: Long? = null,
    // Riwayat mutasi poin bonus (terbaru lebih dulu).
    val pointsHistory: List<PointEntry> = emptyList(),
    // Riwayat top-up saldo dompet (terbaru lebih dulu).
    val topUps: List<TopUp> = emptyList(),
    // Sedang memuat saldo/riwayat top-up.
    val walletLoading: Boolean = false,
    // Menandai intent top-up sedang diminta dari server.
    val topUpInProgress: Boolean = false,
    // URL halaman pembayaran top-up yang perlu dibuka UI; dikosongkan setelah dibuka.
    val topUpRedirectUrl: String? = null,
    // Id top-up yang menunggu penyelesaian setelah pengguna kembali dari pembayaran.
    val pendingTopUpId: String? = null,
    // Instruksi pembayaran Core API (VA/bill/QR) untuk top-up saldo.
    val topUpCharge: PaymentChargeInfo? = null,
)

// Instruksi pembayaran Midtrans Core API yang ditampilkan ke penumpang: nomor
// Virtual Account bank, bill key/biller code Mandiri, atau tautan gambar QRIS.
data class PaymentChargeInfo(
    val channel: String = "",
    val number: String = "",
    val billerCode: String = "",
    val qrUrl: String = "",
    val expiresAt: String? = null,
    val amountIdr: Long = 0,
)
