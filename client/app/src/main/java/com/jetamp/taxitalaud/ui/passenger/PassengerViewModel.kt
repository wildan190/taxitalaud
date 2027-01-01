package com.jetamp.taxitalaud.ui.passenger

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.Announcement
import com.jetamp.taxitalaud.data.model.CreateTripRequest
import com.jetamp.taxitalaud.data.model.EstimateResponse
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Geofence
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.data.model.TripResponse
import com.jetamp.taxitalaud.data.model.WsMessage
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.di.AppGraph
import com.jetamp.taxitalaud.platform.LocationProvider
import com.jetamp.taxitalaud.realtime.RealtimeClient
import com.jetamp.taxitalaud.util.Format
import com.jetamp.taxitalaud.util.TALAUD_CENTER
import com.jetamp.taxitalaud.util.toGeoPoints
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.json.Json
import java.util.UUID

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
    // Geometri rute untuk digambar di peta (pratinjau & trip aktif).
    val route: List<GeoPoint> = emptyList(),
    val vehicleType: String = "TAXI",
    // Metode pembayaran pilihan penumpang (CASH/MIDTRANS). Kosong = ikuti server.
    val paymentMethod: String = "",
    val estimate: EstimateResponse? = null,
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

// Mengatur alur pemesanan penumpang: pilih titik, estimasi tarif, pesan, lacak.
class PassengerViewModel(
    private val repo: TalaudRepository = AppGraph.container.repository,
    private val realtime: RealtimeClient = AppGraph.container.realtime,
    private val location: LocationProvider = AppGraph.container.location,
    private val json: Json = AppGraph.container.json,
) : ViewModel() {

    private val _state = MutableStateFlow(PassengerUiState())
    val state: StateFlow<PassengerUiState> = _state.asStateFlow()

    // Trip yang sengaja dilewati penumpang agar tak ditawarkan lagi pada sesi ini.
    private val dismissedRatings = mutableSetOf<String>()

    // Trip yang geometri rutenya sudah diminta agar tidak berulang saat pembaruan realtime.
    private var routeForTrip: String? = null

    init {
        observeRealtime()
        refresh()
    }

    // Memuat geofence, daftar POI, pengumuman, dan riwayat perjalanan.
    fun refresh() {
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            runCatching {
                val geofence = repo.geofence()
                val pois = repo.pois()
                val announcements = repo.announcements()
                val history = repo.history()
                Triple(geofence, pois, announcements) to history
            }.onSuccess { (region, history) ->
                val (geofence, pois, announcements) = region
                _state.update {
                    it.copy(
                        loading = false,
                        geofence = geofence,
                        pois = pois.items,
                        islands = pois.islands,
                        announcements = announcements.items,
                        history = history.items,
                        pendingRating = it.pendingRating ?: firstUnrated(history.items),
                    )
                }
            }.onFailure { fail(it) }
        }
    }

    fun selectPickup(poi: Poi) {
        _state.update {
            it.copy(
                pickup = GeoPoint(poi.lat, poi.lng),
                pickupLabel = poi.name,
                estimate = null,
                route = emptyList(),
                error = null,
            )
        }
    }

    fun selectDropoff(poi: Poi) {
        _state.update {
            it.copy(
                dropoff = GeoPoint(poi.lat, poi.lng),
                dropoffLabel = poi.name,
                estimate = null,
                route = emptyList(),
                error = null,
            )
        }
    }

    // Menetapkan titik jemput dari koordinat manual (mis. untuk uji geofence).
    fun setPickupManual(lat: Double, lng: Double) {
        if (lat == 0.0 && lng == 0.0) {
            _state.update { it.copy(error = "Koordinat jemput tidak valid.") }
            return
        }
        _state.update {
            it.copy(
                pickup = GeoPoint(lat, lng),
                pickupLabel = "Koordinat %.5f, %.5f".format(lat, lng),
                estimate = null,
                route = emptyList(),
                error = null,
            )
        }
    }

    fun setDropoffManual(lat: Double, lng: Double) {
        if (lat == 0.0 && lng == 0.0) {
            _state.update { it.copy(error = "Koordinat tujuan tidak valid.") }
            return
        }
        _state.update {
            it.copy(
                dropoff = GeoPoint(lat, lng),
                dropoffLabel = "Koordinat %.5f, %.5f".format(lat, lng),
                estimate = null,
                route = emptyList(),
                error = null,
            )
        }
    }

    // Memakai lokasi perangkat saat ini sebagai titik jemput.
    fun useMyLocationAsPickup() {
        val known = location.lastKnown()
        val point = known ?: TALAUD_CENTER
        _state.update {
            it.copy(
                pickup = point,
                pickupLabel = if (known != null) "Lokasi saya" else "Pusat Melonguane",
                estimate = null,
                route = emptyList(),
                error = null,
            )
        }
    }

    fun setVehicleType(type: String) {
        _state.update { it.copy(vehicleType = type, estimate = null, route = emptyList()) }
    }

    // Menetapkan metode pembayaran pilihan penumpang.
    fun setPaymentMethod(method: String) {
        _state.update { it.copy(paymentMethod = method) }
    }

    fun estimate() {
        val current = _state.value
        val pickup = current.pickup
        val dropoff = current.dropoff
        if (pickup == null || dropoff == null) {
            _state.update { it.copy(error = "Pilih titik jemput dan tujuan terlebih dahulu.") }
            return
        }
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            runCatching { repo.estimate(pickup, dropoff, current.vehicleType) }
                .onSuccess { resp ->
                    _state.update {
                        it.copy(
                            loading = false,
                            estimate = resp,
                            // Pratinjau rute di peta sebelum memesan.
                            route = resp.routeGeometry.toGeoPoints(),
                            // Pilih metode aktif pertama bila penumpang belum menentukan.
                            paymentMethod = it.paymentMethod.ifBlank { resp.paymentMethods.firstOrNull() ?: "" },
                        )
                    }
                }
                .onFailure { fail(it) }
        }
    }

    // Membuat pesanan. Menghitung estimasi lebih dulu bila belum ada.
    fun book() {
        val current = _state.value
        val pickup = current.pickup
        val dropoff = current.dropoff
        if (pickup == null || dropoff == null) {
            _state.update { it.copy(error = "Pilih titik jemput dan tujuan terlebih dahulu.") }
            return
        }
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null, info = null) }
            runCatching {
                val estimate = current.estimate ?: repo.estimate(pickup, dropoff, current.vehicleType)
                val request = CreateTripRequest(
                    pickup = pickup,
                    dropoff = dropoff,
                    pickupAddress = current.pickupLabel,
                    dropoffAddress = current.dropoffLabel,
                    vehicleType = current.vehicleType,
                    // Pakai pilihan penumpang; bila kosong ikuti metode aktif pertama.
                    paymentMethod = current.paymentMethod.ifBlank { estimate.paymentMethods.firstOrNull() ?: "" },
                )
                repo.createTrip(request, UUID.randomUUID().toString()) to estimate
            }.onSuccess { (response, estimate) ->
                val trip = response.trip
                realtime.subscribeTrip(trip.id)
                _state.update {
                    it.copy(
                        loading = false,
                        estimate = estimate,
                        activeTrip = trip,
                        // Pratinjau rute dari estimasi; geometri trip dimuat menyusul.
                        route = estimate.routeGeometry.toGeoPoints(),
                        info = "Pesanan dibuat. Mencari driver terdekat…",
                    )
                }
                loadRoute(trip.id)
            }.onFailure { fail(it) }
        }
    }

    fun cancelActiveTrip(reason: String = "Dibatalkan penumpang") {
        val trip = _state.value.activeTrip ?: return
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            runCatching { repo.cancelTrip(trip.id, reason, UUID.randomUUID().toString()) }
                .onSuccess { response ->
                    val updated = response.trip
                    routeForTrip = null
                    _state.update {
                        it.copy(
                            loading = false,
                            activeTrip = null,
                            route = emptyList(),
                            history = mergeHistory(it.history, updated),
                            info = "Perjalanan dibatalkan.",
                        )
                    }
                }
                .onFailure { fail(it) }
        }
    }

    fun dismissMessages() {
        _state.update { it.copy(error = null, info = null) }
    }

    // Meminta intent pembayaran Midtrans untuk perjalanan aktif.
    // Hanya dipakai saat metode MIDTRANS; alur CASH tidak memanggil Midtrans.
    fun payWithMidtrans() {
        val trip = _state.value.activeTrip ?: return
        viewModelScope.launch {
            _state.update { it.copy(paymentInProgress = true, error = null, info = null) }
            runCatching { repo.paymentIntent(trip.id) }
                .onSuccess { intent ->
                    if (intent.redirectUrl.isBlank()) {
                        _state.update {
                            it.copy(
                                paymentInProgress = false,
                                error = "Halaman pembayaran tidak tersedia saat ini.",
                            )
                        }
                    } else {
                        _state.update {
                            it.copy(paymentInProgress = false, paymentRedirectUrl = intent.redirectUrl)
                        }
                    }
                }
                .onFailure { throwable ->
                    _state.update { it.copy(paymentInProgress = false) }
                    fail(throwable)
                }
        }
    }

    // Dipanggil UI setelah mencoba membuka halaman pembayaran.
    // `opened` menandai apakah peramban berhasil dibuka.
    fun onPaymentRedirectHandled(opened: Boolean) {
        _state.update {
            it.copy(
                paymentRedirectUrl = null,
                awaitingPaymentReturn = it.awaitingPaymentReturn || opened,
                error = if (opened) it.error else "Tidak ada aplikasi yang bisa membuka halaman pembayaran.",
            )
        }
    }

    // Menyegarkan status trip aktif setelah pengguna kembali dari halaman pembayaran
    // (mis. menunggu/lunas/gagal) memakai endpoint detail trip yang sudah ada.
    fun refreshActiveTripOnReturn() {
        if (!_state.value.awaitingPaymentReturn) return
        val trip = _state.value.activeTrip
        _state.update { it.copy(awaitingPaymentReturn = false) }
        if (trip == null) return
        viewModelScope.launch {
            runCatching { repo.trip(trip.id) }
                .onSuccess { response -> applyTripUpdate(response.trip) }
            // Kegagalan menyegarkan status tidak fatal; realtime tetap memperbarui.
        }
    }

    // Menandai trip aktif selesai/dibatalkan berdasarkan peristiwa realtime.
    private fun observeRealtime() {
        viewModelScope.launch {
            realtime.connected.collect { connected ->
                _state.update { it.copy(realtimeConnected = connected) }
            }
        }
        viewModelScope.launch {
            realtime.events.collect { message ->
                val trip = message.tripOrNull(json) ?: return@collect
                applyTripUpdate(trip)
            }
        }
    }

    private fun applyTripUpdate(trip: Trip) {
        if (trip.status == "COMPLETED" || trip.status == "CANCELLED") {
            val label = Format.tripStatus(trip.status)
            routeForTrip = null
            _state.update {
                val newHistory = mergeHistory(it.history, trip)
                it.copy(
                    activeTrip = null,
                    route = emptyList(),
                    history = newHistory,
                    pendingRating = if (trip.status == "COMPLETED") {
                        it.pendingRating ?: firstUnrated(newHistory)
                    } else {
                        it.pendingRating
                    },
                    info = "Perjalanan $label.",
                )
            }
        } else {
            _state.update { it.copy(activeTrip = trip) }
            loadRoute(trip.id)
        }
    }

    // Memuat geometri rute trip aktif dari server (sekali per trip).
    private fun loadRoute(tripId: String) {
        if (tripId.isBlank() || tripId == routeForTrip) return
        routeForTrip = tripId
        viewModelScope.launch {
            runCatching { repo.tripRoute(tripId) }
                .onSuccess { response ->
                    val points = response.geometry.toGeoPoints()
                    if (points.isNotEmpty()) _state.update { it.copy(route = points) }
                }
            // Kegagalan memuat rute tidak fatal; peta tetap menampilkan penanda.
        }
    }

    // Menyimpan penilaian penumpang atas perjalanan yang menunggu dinilai.
    fun submitRating(score: Int, comment: String) {
        val trip = _state.value.pendingRating ?: return
        if (score !in 1..5) {
            _state.update { it.copy(error = "Pilih nilai 1 sampai 5 bintang.") }
            return
        }
        viewModelScope.launch {
            _state.update { it.copy(ratingSubmitting = true, error = null) }
            runCatching { repo.rateTrip(trip.id, score, comment) }
                .onSuccess { response ->
                    val rated = trip.copy(rating = response.score, ratingComment = response.comment)
                    _state.update {
                        val newHistory = it.history.map { row -> if (row.id == rated.id) rated else row }
                        it.copy(
                            ratingSubmitting = false,
                            history = newHistory,
                            pendingRating = firstUnrated(newHistory),
                            info = "Terima kasih! Penilaian Anda tersimpan.",
                        )
                    }
                }
                .onFailure { throwable ->
                    _state.update { it.copy(ratingSubmitting = false) }
                    fail(throwable)
                }
        }
    }

    // Melewati penilaian perjalanan saat ini tanpa mengirim apa pun.
    fun dismissRating() {
        val trip = _state.value.pendingRating ?: return
        dismissedRatings.add(trip.id)
        _state.update { it.copy(pendingRating = null) }
    }

    // Perjalanan selesai paling awal yang belum dinilai dan belum dilewati.
    private fun firstUnrated(trips: List<Trip>): Trip? =
        trips.firstOrNull {
            it.status == "COMPLETED" && it.rating == null && it.id !in dismissedRatings
        }

    private fun mergeHistory(history: List<Trip>, trip: Trip): List<Trip> {
        val without = history.filterNot { it.id == trip.id }
        return listOf(trip) + without
    }

    private fun fail(error: Throwable) {
        _state.update {
            it.copy(
                loading = false,
                error = error.message ?: "Terjadi kesalahan tak terduga.",
            )
        }
    }
}

// Mengambil objek trip dari payload peristiwa WebSocket (bila ada).
internal fun WsMessage.tripOrNull(json: Json): Trip? {
    val element = data ?: return null
    runCatching { json.decodeFromJsonElement(TripResponse.serializer(), element) }
        .getOrNull()
        ?.let { return it.trip }
    return runCatching { json.decodeFromJsonElement(Trip.serializer(), element) }.getOrNull()
}
