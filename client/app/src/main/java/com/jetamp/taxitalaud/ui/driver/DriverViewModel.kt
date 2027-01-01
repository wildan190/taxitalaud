package com.jetamp.taxitalaud.ui.driver

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.Driver
import com.jetamp.taxitalaud.data.model.EarningsResponse
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Offer
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.di.AppGraph
import com.jetamp.taxitalaud.platform.LocationProvider
import com.jetamp.taxitalaud.realtime.RealtimeClient
import com.jetamp.taxitalaud.ui.passenger.tripOrNull
import com.jetamp.taxitalaud.util.Format
import com.jetamp.taxitalaud.util.TALAUD_CENTER
import com.jetamp.taxitalaud.util.toGeoPoints
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.serialization.json.Json
import java.util.UUID

// Urutan status trip yang dijalankan driver.
private val DRIVER_FLOW = listOf("DRIVER_ARRIVING", "IN_PROGRESS", "COMPLETED")

// Status layar driver: profil, online/offline, tawaran, trip aktif, pendapatan.
data class DriverUiState(
    val loading: Boolean = false,
    val error: String? = null,
    val info: String? = null,
    val driver: Driver? = null,
    val online: Boolean = false,
    val offers: List<Offer> = emptyList(),
    val activeTrip: Trip? = null,
    // Geometri rute trip aktif untuk digambar di peta.
    val route: List<GeoPoint> = emptyList(),
    val earnings: EarningsResponse? = null,
    // Status konektivitas WebSocket realtime.
    val realtimeConnected: Boolean = false,
)

// Mengatur alur driver: toggle online, heartbeat lokasi, terima/tolak order,
// perbarui status trip, dan rekap pendapatan harian.
class DriverViewModel(
    private val repo: TalaudRepository = AppGraph.container.repository,
    private val realtime: RealtimeClient = AppGraph.container.realtime,
    private val location: LocationProvider = AppGraph.container.location,
    private val json: Json = AppGraph.container.json,
) : ViewModel() {

    private val _state = MutableStateFlow(DriverUiState())
    val state: StateFlow<DriverUiState> = _state.asStateFlow()

    private var heartbeatJob: Job? = null

    // Trip yang geometri rutenya sudah diminta agar tidak berulang saat pembaruan realtime.
    private var routeForTrip: String? = null

    init {
        observeRealtime()
        refresh()
    }

    // Memuat profil driver, status online, tawaran, dan pendapatan hari ini.
    fun refresh() {
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            runCatching {
                val driver = repo.driverMe()
                val offers = repo.driverOffers()
                val earnings = repo.earnings()
                Triple(driver, offers, earnings)
            }.onSuccess { (driver, offers, earnings) ->
                _state.update {
                    it.copy(
                        loading = false,
                        driver = driver,
                        online = driver.isOnline,
                        offers = offers.items,
                        earnings = earnings,
                    )
                }
                if (driver.isOnline) startHeartbeat() else stopHeartbeat()
            }.onFailure { fail(it) }
        }
    }

    // Mengubah status online/offline. Hanya driver terverifikasi yang diizinkan.
    fun toggleOnline() {
        val current = _state.value
        val target = !current.online
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            val point = location.lastKnown() ?: TALAUD_CENTER
            runCatching { repo.setDriverOnline(target, point.lat, point.lng) }
                .onSuccess { driver ->
                    _state.update {
                        it.copy(
                            loading = false,
                            driver = driver,
                            online = driver.isOnline,
                            info = if (driver.isOnline) "Anda online. Menerima order." else "Anda offline.",
                        )
                    }
                    if (driver.isOnline) {
                        startHeartbeat()
                        loadOffers()
                    } else {
                        stopHeartbeat()
                    }
                }
                .onFailure { fail(it) }
        }
    }

    // Mengirim lokasi terakhir ke server (Redis Geo + heartbeat).
    fun sendLocation() {
        viewModelScope.launch {
            val point = location.lastKnown() ?: TALAUD_CENTER
            runCatching { repo.sendDriverLocation(point.lat, point.lng) }
                .onSuccess {
                    _state.update { it.copy(info = "Lokasi diperbarui (%.5f, %.5f)".format(point.lat, point.lng)) }
                }
                .onFailure { fail(it) }
        }
    }

    fun loadOffers() {
        viewModelScope.launch {
            runCatching { repo.driverOffers() }
                .onSuccess { page -> _state.update { it.copy(offers = page.items) } }
        }
    }

    fun acceptOffer(tripId: String) {
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            runCatching { repo.acceptOffer(tripId) }
                .onSuccess { response ->
                    realtime.subscribeTrip(response.trip.id)
                    _state.update {
                        it.copy(
                            loading = false,
                            activeTrip = response.trip,
                            offers = it.offers.filterNot { offer -> offer.tripId == tripId },
                            info = "Order diterima. Menuju titik jemput.",
                        )
                    }
                    loadRoute(response.trip.id)
                }
                .onFailure { fail(it) }
        }
    }

    fun rejectOffer(tripId: String) {
        viewModelScope.launch {
            runCatching { repo.rejectOffer(tripId) }
                .onSuccess {
                    _state.update { it.copy(offers = it.offers.filterNot { offer -> offer.tripId == tripId }) }
                }
                .onFailure { fail(it) }
        }
    }

    // Memajukan status trip sesuai urutan driver.
    fun advanceTrip() {
        val trip = _state.value.activeTrip ?: return
        val next = nextStatus(trip.status) ?: return
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            val point = location.lastKnown()
            runCatching {
                repo.updateTripStatus(trip.id, next, UUID.randomUUID().toString(), point?.lat, point?.lng)
            }.onSuccess { response ->
                applyTripUpdate(response.trip)
            }.onFailure { fail(it) }
        }
    }

    fun cancelTrip(reason: String = "Dibatalkan driver") {
        val trip = _state.value.activeTrip ?: return
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            runCatching { repo.cancelTrip(trip.id, reason, UUID.randomUUID().toString()) }
                .onSuccess { response ->
                    applyTripUpdate(response.trip)
                }
                .onFailure { fail(it) }
        }
    }

    fun loadEarnings() {
        viewModelScope.launch {
            runCatching { repo.earnings() }
                .onSuccess { earnings -> _state.update { it.copy(earnings = earnings) } }
        }
    }

    fun dismissMessages() {
        _state.update { it.copy(error = null, info = null) }
    }

    // Heartbeat lokasi berkala selama driver online (Redis TTL butuh pembaruan).
    private fun startHeartbeat() {
        if (heartbeatJob?.isActive == true) return
        heartbeatJob = viewModelScope.launch {
            while (isActive) {
                val point = location.lastKnown() ?: TALAUD_CENTER
                runCatching { repo.sendDriverLocation(point.lat, point.lng) }
                loadOffers()
                delay(HEARTBEAT_INTERVAL_MS)
            }
        }
    }

    private fun stopHeartbeat() {
        heartbeatJob?.cancel()
        heartbeatJob = null
    }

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
            _state.update { it.copy(activeTrip = null, route = emptyList(), info = "Trip $label.") }
            loadEarnings()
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

    override fun onCleared() {
        stopHeartbeat()
        super.onCleared()
    }

    private fun fail(error: Throwable) {
        _state.update {
            it.copy(
                loading = false,
                error = error.message ?: "Terjadi kesalahan tak terduga.",
            )
        }
    }

    companion object {
        private const val HEARTBEAT_INTERVAL_MS = 15_000L

        // Status berikutnya pada alur driver, atau null bila sudah final.
        fun nextStatus(status: String): String? {
            val index = DRIVER_FLOW.indexOf(status)
            return when {
                status == "DRIVER_ASSIGNED" -> "DRIVER_ARRIVING"
                index >= 0 && index < DRIVER_FLOW.lastIndex -> DRIVER_FLOW[index + 1]
                else -> null
            }
        }

        // Label tombol aksi untuk status trip saat ini.
        fun actionLabel(status: String): String? = when (status) {
            "DRIVER_ASSIGNED" -> "Mulai menuju lokasi"
            "DRIVER_ARRIVING" -> "Mulai perjalanan"
            "IN_PROGRESS" -> "Selesaikan perjalanan"
            else -> null
        }
    }
}
