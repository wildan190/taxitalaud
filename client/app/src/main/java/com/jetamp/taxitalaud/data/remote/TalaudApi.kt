package com.jetamp.taxitalaud.data.remote

import com.jetamp.taxitalaud.data.model.AnnouncementPage
import com.jetamp.taxitalaud.data.model.AuthSession
import com.jetamp.taxitalaud.data.model.CancelBody
import com.jetamp.taxitalaud.data.model.CreateTripRequest
import com.jetamp.taxitalaud.data.model.Driver
import com.jetamp.taxitalaud.data.model.DriverStatusBody
import com.jetamp.taxitalaud.data.model.EarningsResponse
import com.jetamp.taxitalaud.data.model.EstimateRequest
import com.jetamp.taxitalaud.data.model.EstimateResponse
import com.jetamp.taxitalaud.data.model.Geofence
import com.jetamp.taxitalaud.data.model.GeoPlace
import com.jetamp.taxitalaud.data.model.GeoSearchResponse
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
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.HTTP
import retrofit2.http.Header
import retrofit2.http.POST
import retrofit2.http.Path
import retrofit2.http.Query

// Kontrak REST Taxi Talaud. Bentuk endpoint & payload mengikuti openapi.yaml.
interface TalaudApi {

    // --- Auth ---
    @POST("api/v1/auth/login")
    suspend fun login(@Body body: LoginRequest): AuthSession

    @POST("api/v1/auth/register")
    suspend fun register(@Body body: RegisterRequest): AuthSession

    @POST("api/v1/auth/google")
    suspend fun googleLogin(@Body body: GoogleLoginRequest): AuthSession

    @POST("api/v1/auth/otp/request")
    suspend fun otpRequest(@Body body: OtpRequestBody): OtpRequestResponse

    @POST("api/v1/auth/otp/verify")
    suspend fun otpVerify(@Body body: OtpVerifyBody): AuthSession

    @POST("api/v1/auth/refresh")
    suspend fun refresh(@Body body: RefreshBody): AuthSession

    @POST("api/v1/auth/switch-role")
    suspend fun switchRole(@Body body: SwitchRoleBody): AuthSession

    @POST("api/v1/auth/logout")
    suspend fun logout(@Body body: RefreshBody)

    @GET("api/v1/auth/me")
    suspend fun me(): MeResponse

    // --- Perangkat (token FCM) ---
    // Mendaftarkan token push perangkat agar backend dapat mengirim notifikasi.
    @POST("api/v1/devices")
    suspend fun registerDevice(@Body body: RegisterDeviceBody)

    // Menghapus token push perangkat. DELETE berbody memerlukan anotasi @HTTP
    // karena Retrofit tidak mendukung body pada @DELETE.
    @HTTP(method = "DELETE", path = "api/v1/devices", hasBody = true)
    suspend fun unregisterDevice(@Body body: UnregisterDeviceBody)

    // --- Wilayah & referensi ---
    @GET("api/v1/geofence/talaud")
    suspend fun geofence(): Geofence

    @GET("api/v1/pois")
    suspend fun pois(
        @Query("island") island: String? = null,
        @Query("category") category: String? = null,
        @Query("q") q: String? = null,
        @Query("near") near: String? = null,
        @Query("radius_km") radiusKm: Double? = null,
        @Query("limit") limit: Int? = null,
    ): PoiPage

    @GET("api/v1/announcements")
    suspend fun announcements(@Query("limit") limit: Int? = null): AnnouncementPage

    // --- Geocoding alamat (semua peran) ---
    // Pengguna memilih lokasi lewat alamat; koordinat tidak pernah diminta.
    @GET("api/v1/geo/search")
    suspend fun geoSearch(
        @Query("q") query: String,
        @Query("limit") limit: Int? = null,
    ): GeoSearchResponse

    @GET("api/v1/geo/reverse")
    suspend fun geoReverse(
        @Query("lat") lat: Double,
        @Query("lng") lng: Double,
    ): GeoPlace

    // Rute berkendara antara dua titik (untuk garis rute navigasi driver).
    @GET("api/v1/geo/route")
    suspend fun geoRoute(
        @Query("from_lat") fromLat: Double,
        @Query("from_lng") fromLng: Double,
        @Query("to_lat") toLat: Double,
        @Query("to_lng") toLng: Double,
    ): RouteResponse

    // --- Trips (penumpang) ---
    @POST("api/v1/trips/estimate")
    suspend fun estimate(@Body body: EstimateRequest): EstimateResponse

    // Memeriksa kode voucher untuk sebuah tarif (menghitung potongan & total).
    @POST("api/v1/trips/voucher/preview")
    suspend fun previewVoucher(@Body body: VoucherPreviewRequest): VoucherPreviewResponse

    @POST("api/v1/trips")
    suspend fun createTrip(
        @Header("Idempotency-Key") idempotencyKey: String,
        @Body body: CreateTripRequest,
    ): TripResponse

    @GET("api/v1/trips/history")
    suspend fun tripHistory(
        @Query("limit") limit: Int? = null,
        @Query("offset") offset: Int? = null,
    ): TripPage

    @POST("api/v1/trips/{tripId}/rating")
    suspend fun rateTrip(
        @Path("tripId") tripId: String,
        @Body body: RatingBody,
    ): RatingResponse

    @GET("api/v1/trips/{tripId}")
    suspend fun trip(@Path("tripId") tripId: String): TripResponse

    // Meminta intent pembayaran Midtrans untuk sebuah perjalanan. `channel`
    // menentukan kanal (QRIS/MANDIRI/BRI/PERMATA/CIMB/BNI/DANA).
    @POST("api/v1/trips/{tripId}/payment/intent")
    suspend fun paymentIntent(
        @Path("tripId") tripId: String,
        @Body body: PaymentChannelBody,
    ): PaymentIntentResponse

    // Geometri rute perjalanan (untuk digambar sebagai polyline di peta).
    @GET("api/v1/trips/{tripId}/route")
    suspend fun tripRoute(@Path("tripId") tripId: String): RouteResponse

    @POST("api/v1/trips/{tripId}/cancel")
    suspend fun cancelTrip(
        @Path("tripId") tripId: String,
        @Header("Idempotency-Key") idempotencyKey: String,
        @Body body: CancelBody,
    ): TripResponse

    @POST("api/v1/trips/{tripId}/status")
    suspend fun updateTripStatus(
        @Path("tripId") tripId: String,
        @Header("Idempotency-Key") idempotencyKey: String,
        @Body body: TripStatusBody,
    ): TripResponse

    // --- Dompet (OrangePay, penumpang) ---
    // Saldo dompet penumpang yang sedang masuk.
    @GET("api/v1/wallet")
    suspend fun getWallet(): WalletBalance

    // Riwayat top-up saldo dompet (terbaru lebih dulu).
    @GET("api/v1/wallet/topups")
    suspend fun listTopUps(
        @Query("limit") limit: Int? = null,
        @Query("offset") offset: Int? = null,
    ): TopUpPage

    // Membuat intent top-up saldo lewat Midtrans Snap.
    @POST("api/v1/wallet/topups")
    suspend fun createTopUp(@Body body: TopUpRequest): TopUpIntent

    // Detail satu top-up (dipakai untuk memeriksa status setelah pembayaran).
    @GET("api/v1/wallet/topups/{topUpId}")
    suspend fun getTopUp(@Path("topUpId") topUpId: String): TopUp

    // Riwayat mutasi poin bonus penumpang (terbaru lebih dulu).
    @GET("api/v1/wallet/points/history")
    suspend fun listPoints(
        @Query("limit") limit: Int? = null,
        @Query("offset") offset: Int? = null,
    ): PointPage

    // --- Driver ---
    @GET("api/v1/driver/me")
    suspend fun driverMe(): Driver

    @POST("api/v1/driver/status")
    suspend fun driverStatus(@Body body: DriverStatusBody): Driver

    @POST("api/v1/driver/location")
    suspend fun driverLocation(@Body body: LocationBody): LocationAck

    @GET("api/v1/driver/offers")
    suspend fun driverOffers(): OfferPage

    @POST("api/v1/driver/offers/{tripId}/accept")
    suspend fun acceptOffer(@Path("tripId") tripId: String): TripResponse

    @POST("api/v1/driver/offers/{tripId}/reject")
    suspend fun rejectOffer(@Path("tripId") tripId: String)

    @GET("api/v1/driver/earnings")
    suspend fun driverEarnings(@Query("date") date: String? = null): EarningsResponse

    @GET("api/v1/driver/trips/history")
    suspend fun driverTripHistory(
        @Query("limit") limit: Int? = null,
        @Query("offset") offset: Int? = null,
    ): TripPage
}
