package com.jetamp.taxitalaud.data.repo

import com.jetamp.taxitalaud.data.model.AnnouncementPage
import com.jetamp.taxitalaud.data.model.AuthSession
import com.jetamp.taxitalaud.data.model.CancelBody
import com.jetamp.taxitalaud.data.model.CreateTripRequest
import com.jetamp.taxitalaud.data.model.Driver
import com.jetamp.taxitalaud.data.model.DriverStatusBody
import com.jetamp.taxitalaud.data.model.EarningsResponse
import com.jetamp.taxitalaud.data.model.EstimateRequest
import com.jetamp.taxitalaud.data.model.EstimateResponse
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Geofence
import com.jetamp.taxitalaud.data.model.GeoPlace
import com.jetamp.taxitalaud.data.model.GoogleLoginRequest
import com.jetamp.taxitalaud.data.model.LocationAck
import com.jetamp.taxitalaud.data.model.LocationBody
import com.jetamp.taxitalaud.data.model.LoginRequest
import com.jetamp.taxitalaud.data.model.MeResponse
import com.jetamp.taxitalaud.data.model.OfferPage
import com.jetamp.taxitalaud.data.model.OtpRequestBody
import com.jetamp.taxitalaud.data.model.OtpRequestResponse
import com.jetamp.taxitalaud.data.model.OtpVerifyBody
import com.jetamp.taxitalaud.data.model.PaymentChannelBody
import com.jetamp.taxitalaud.data.model.PaymentIntentResponse
import com.jetamp.taxitalaud.data.model.PoiPage
import com.jetamp.taxitalaud.data.model.PointPage
import com.jetamp.taxitalaud.data.model.RatingBody
import com.jetamp.taxitalaud.data.model.RatingResponse
import com.jetamp.taxitalaud.data.model.RefreshBody
import com.jetamp.taxitalaud.data.model.RegisterDeviceBody
import com.jetamp.taxitalaud.data.model.RegisterDriverRequest
import com.jetamp.taxitalaud.data.model.RegisterRequest
import com.jetamp.taxitalaud.data.model.RouteResponse
import com.jetamp.taxitalaud.data.model.SwitchRoleBody
import com.jetamp.taxitalaud.data.model.TopUp
import com.jetamp.taxitalaud.data.model.TopUpIntent
import com.jetamp.taxitalaud.data.model.TopUpPage
import com.jetamp.taxitalaud.data.model.TopUpRequest
import com.jetamp.taxitalaud.data.model.TripPage
import com.jetamp.taxitalaud.data.model.TripResponse
import com.jetamp.taxitalaud.data.model.TripStatusBody
import com.jetamp.taxitalaud.data.model.UnregisterDeviceBody
import com.jetamp.taxitalaud.data.model.VoucherPreviewRequest
import com.jetamp.taxitalaud.data.model.VoucherPreviewResponse
import com.jetamp.taxitalaud.data.model.WalletBalance
import com.jetamp.taxitalaud.data.remote.ApiException
import com.jetamp.taxitalaud.data.remote.TalaudApi
import com.jetamp.taxitalaud.data.remote.toApiException
import kotlinx.serialization.json.Json
import retrofit2.HttpException
import java.io.IOException

// Gerbang tunggal ke seluruh API. Menerjemahkan kesalahan transport/HTTP
// menjadi ApiException berbahasa Indonesia agar lapisan UI cukup menampilkan
// `message` dan memeriksa `code` (mis. OUTSIDE_TALAUD_GEOFENCE).
class TalaudRepository(
    private val api: TalaudApi,
    private val json: Json,
) {

    private suspend fun <T> call(block: suspend () -> T): T = try {
        block()
    } catch (e: HttpException) {
        throw e.toApiException(json)
    } catch (e: IOException) {
        throw ApiException(
            ApiException.NETWORK,
            "Tidak dapat terhubung ke server. Periksa koneksi Anda.",
            0,
        )
    }

    // --- Auth ---
    suspend fun login(login: String, password: String, role: String? = null): AuthSession =
        call { api.login(LoginRequest(login.trim(), password, role)) }

    // Login atau daftar penumpang lewat Google memakai ID token dari perangkat.
    suspend fun loginWithGoogle(idToken: String): AuthSession =
        call { api.googleLogin(GoogleLoginRequest(idToken)) }

    suspend fun register(
        fullName: String,
        email: String,
        phone: String,
        password: String,
        role: String = "PASSENGER",
        driver: RegisterDriverRequest? = null,
    ): AuthSession = call {
        api.register(RegisterRequest(fullName.trim(), email.trim(), phone.trim(), password, role, driver))
    }

    suspend fun otpRequest(phone: String): OtpRequestResponse =
        call { api.otpRequest(OtpRequestBody(phone.trim())) }

    suspend fun otpVerify(phone: String, code: String): AuthSession =
        call { api.otpVerify(OtpVerifyBody(phone.trim(), code.trim())) }

    suspend fun switchRole(role: String): AuthSession =
        call { api.switchRole(SwitchRoleBody(role)) }

    suspend fun logout(refreshToken: String) = call { api.logout(RefreshBody(refreshToken)) }

    suspend fun me(): MeResponse = call { api.me() }

    // --- Perangkat (token FCM) ---
    // Mendaftarkan token push perangkat agar backend mengirim notifikasi.
    suspend fun registerDevice(token: String) =
        call { api.registerDevice(RegisterDeviceBody(token.trim(), "android")) }

    // Menghapus token push perangkat (saat logout/ganti akun).
    suspend fun unregisterDevice(token: String) =
        call { api.unregisterDevice(UnregisterDeviceBody(token.trim())) }

    // --- Wilayah & referensi ---
    suspend fun geofence(): Geofence = call { api.geofence() }

    suspend fun pois(query: String? = null, category: String? = null): PoiPage =
        call { api.pois(q = query, category = category, limit = 100) }

    suspend fun announcements(): AnnouncementPage = call { api.announcements(20) }

    // --- Geocoding alamat ---
    // Pencarian alamat (forward). Dipakai saat pengguna mengetik alamat.
    suspend fun geoSearch(query: String, limit: Int = 8): List<GeoPlace> =
        call { api.geoSearch(query, limit) }.items

    // Penamaan koordinat (reverse). Dipakai untuk mengisi alamat dari posisi pin.
    suspend fun geoReverse(point: GeoPoint): GeoPlace =
        call { api.geoReverse(point.lat, point.lng) }

    // Rute berkendara antara dua titik (garis rute navigasi driver).
    suspend fun geoRoute(from: GeoPoint, to: GeoPoint): RouteResponse =
        call { api.geoRoute(from.lat, from.lng, to.lat, to.lng) }

    // --- Trips ---
    suspend fun estimate(pickup: GeoPoint, dropoff: GeoPoint, vehicleType: String): EstimateResponse =
        call { api.estimate(EstimateRequest(pickup, dropoff, vehicleType)) }

    // Memeriksa kode voucher untuk sebuah tarif sebelum memesan.
    suspend fun previewVoucher(code: String, fareIdr: Long): VoucherPreviewResponse =
        call { api.previewVoucher(VoucherPreviewRequest(code.trim(), fareIdr)) }

    suspend fun createTrip(request: CreateTripRequest, idempotencyKey: String): TripResponse =
        call { api.createTrip(idempotencyKey, request) }

    suspend fun history(limit: Int = 30): TripPage = call { api.tripHistory(limit = limit) }

    suspend fun rateTrip(tripId: String, score: Int, comment: String): RatingResponse =
        call { api.rateTrip(tripId, RatingBody(score, comment.trim())) }

    suspend fun trip(tripId: String): TripResponse = call { api.trip(tripId) }

    // Meminta intent pembayaran Midtrans untuk sebuah perjalanan pada kanal yang
    // dipilih (QRIS/MANDIRI/BRI/PERMATA/CIMB/BNI/DANA).
    suspend fun paymentIntent(tripId: String, channel: String): PaymentIntentResponse =
        call { api.paymentIntent(tripId, PaymentChannelBody(channel)) }

    suspend fun tripRoute(tripId: String): RouteResponse = call { api.tripRoute(tripId) }

    suspend fun cancelTrip(tripId: String, reason: String, idempotencyKey: String): TripResponse =
        call { api.cancelTrip(tripId, idempotencyKey, CancelBody(reason)) }

    suspend fun updateTripStatus(
        tripId: String,
        status: String,
        idempotencyKey: String,
        lat: Double? = null,
        lng: Double? = null,
    ): TripResponse = call { api.updateTripStatus(tripId, idempotencyKey, TripStatusBody(status, lat, lng)) }

    // --- Dompet (OrangePay) ---
    // Saldo dompet penumpang yang sedang masuk.
    suspend fun wallet(): WalletBalance = call { api.getWallet() }

    // Riwayat top-up saldo dompet (terbaru lebih dulu).
    suspend fun topUps(limit: Int = 20, offset: Int = 0): TopUpPage =
        call { api.listTopUps(limit = limit, offset = offset) }

    // Membuat intent top-up saldo pada kanal Midtrans yang dipilih untuk nominal
    // tertentu.
    suspend fun createTopUp(amountIdr: Long, channel: String): TopUpIntent =
        call { api.createTopUp(TopUpRequest(amountIdr, channel)) }

    // Detail satu top-up untuk memeriksa statusnya setelah pembayaran.
    suspend fun topUp(topUpId: String): TopUp = call { api.getTopUp(topUpId) }

    // Riwayat mutasi poin bonus penumpang (terbaru lebih dulu).
    suspend fun points(limit: Int = 20, offset: Int = 0): PointPage =
        call { api.listPoints(limit = limit, offset = offset) }

    // --- Driver ---
    suspend fun driverMe(): Driver = call { api.driverMe() }

    suspend fun setDriverOnline(online: Boolean, lat: Double? = null, lng: Double? = null): Driver =
        call { api.driverStatus(DriverStatusBody(if (online) "ONLINE" else "OFFLINE", lat, lng)) }

    suspend fun sendDriverLocation(lat: Double, lng: Double): LocationAck =
        call { api.driverLocation(LocationBody(lat, lng)) }

    suspend fun driverOffers(): OfferPage = call { api.driverOffers() }

    suspend fun acceptOffer(tripId: String): TripResponse = call { api.acceptOffer(tripId) }

    suspend fun rejectOffer(tripId: String) = call { api.rejectOffer(tripId) }

    suspend fun earnings(date: String? = null): EarningsResponse = call { api.driverEarnings(date) }

    suspend fun driverHistory(limit: Int = 30): TripPage = call { api.driverTripHistory(limit = limit) }
}
