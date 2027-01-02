package com.jetamp.taxitalaud.ui.driver

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.di.AppGraph
import com.jetamp.taxitalaud.platform.LocationProvider
import com.jetamp.taxitalaud.realtime.RealtimeClient
import com.jetamp.taxitalaud.util.TALAUD_CENTER
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.json.Json

// Urutan status trip yang dijalankan driver.
private val DRIVER_FLOW = listOf("DRIVER_ARRIVING", "IN_PROGRESS", "COMPLETED")

// Mengatur alur driver: toggle online, heartbeat lokasi, terima/tolak order,
// perbarui status trip, dan rekap pendapatan harian.
class DriverViewModel(
    internal val repo: TalaudRepository = AppGraph.container.repository,
    internal val realtime: RealtimeClient = AppGraph.container.realtime,
    internal val location: LocationProvider = AppGraph.container.location,
    internal val json: Json = AppGraph.container.json,
) : ViewModel() {

    internal val _state = MutableStateFlow(DriverUiState())
    val state: StateFlow<DriverUiState> = _state.asStateFlow()

    internal var heartbeatJob: Job? = null

    // Trip yang geometri rutenya sudah diminta agar tidak berulang saat pembaruan realtime.
    internal var routeForTrip: String? = null

    // Id pengguna yang state-nya sedang ditampilkan. ViewModel ini bersifat
    // activity-scoped (dipakai ulang lintas login), jadi tanpa pengikatan ini
    // tawaran/trip akun sebelumnya akan bocor ke akun berikutnya.
    private var boundUserId: String? = null

    init {
        observeRealtime()
        refresh()
    }

    // Mengikat state ke pengguna aktif. Bila id berubah (mis. logout lalu masuk
    // dengan akun lain), state lama dibersihkan, heartbeat dihentikan, lalu data
    // dimuat ulang sehingga order milik akun sebelumnya tidak ikut tampil.
    fun bindUser(userId: String) {
        if (boundUserId == userId) return
        val firstBind = boundUserId == null
        boundUserId = userId
        // Pengikatan pertama: init sudah memuat data untuk sesi yang sama.
        if (firstBind) return
        stopHeartbeat()
        routeForTrip = null
        _state.value = DriverUiState()
        refresh()
    }

    // Memuat profil driver, status online, tawaran, pendapatan, dan riwayat.
    fun refresh() {
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            runCatching {
                val driver = repo.driverMe()
                val offers = repo.driverOffers()
                val earnings = repo.earnings()
                val history = repo.driverHistory()
                Triple(driver, offers, earnings) to history
            }.onSuccess { (summary, history) ->
                val (driver, offers, earnings) = summary
                _state.update {
                    it.copy(
                        loading = false,
                        driver = driver,
                        online = driver.isOnline,
                        offers = offers.items,
                        earnings = earnings,
                        history = history.items,
                    )
                }
                if (driver.isOnline) startHeartbeat() else stopHeartbeat()
            }.onFailure { fail(it) }
        }
    }

    // Memuat ulang riwayat perjalanan driver.
    fun loadHistory() {
        viewModelScope.launch {
            runCatching { repo.driverHistory() }
                .onSuccess { page -> _state.update { it.copy(history = page.items) } }
        }
    }

    // Mengubah status online/offline. Hanya driver terverifikasi yang diizinkan.
    fun toggleOnline() {
        val current = _state.value
        val target = !current.online
        viewModelScope.launch {
            _state.update { it.copy(loading = true, error = null) }
            val point = location.current() ?: TALAUD_CENTER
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
            val point = location.current() ?: TALAUD_CENTER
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

    fun loadEarnings() {
        viewModelScope.launch {
            runCatching { repo.earnings() }
                .onSuccess { earnings -> _state.update { it.copy(earnings = earnings) } }
        }
    }

    fun dismissMessages() {
        _state.update { it.copy(error = null, info = null) }
    }

    override fun onCleared() {
        stopHeartbeat()
        super.onCleared()
    }

    internal fun fail(error: Throwable) {
        _state.update {
            it.copy(
                loading = false,
                error = error.message ?: "Terjadi kesalahan tak terduga.",
            )
        }
    }

    companion object {
        internal const val HEARTBEAT_INTERVAL_MS = 15_000L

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
            "IN_PROGRESS" -> "Turunkan penumpang"
            else -> null
        }
    }
}
