package com.jetamp.taxitalaud.ui.driver

import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.util.Format
import com.jetamp.taxitalaud.util.toGeoPoints
import kotlinx.coroutines.launch
import kotlinx.coroutines.flow.update
import java.util.UUID

// Memajukan status trip sesuai urutan driver.
internal fun DriverViewModel.advanceTrip() {
    val trip = state.value.activeTrip ?: return
    val next = DriverViewModel.nextStatus(trip.status) ?: return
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

// Membatalkan trip aktif atas permintaan driver.
internal fun DriverViewModel.cancelTrip(reason: String = "Dibatalkan driver") {
    val trip = state.value.activeTrip ?: return
    viewModelScope.launch {
        _state.update { it.copy(loading = true, error = null) }
        runCatching { repo.cancelTrip(trip.id, reason, UUID.randomUUID().toString()) }
            .onSuccess { response ->
                applyTripUpdate(response.trip)
            }
            .onFailure { fail(it) }
    }
}

// Menerapkan pembaruan trip dari server/realtime. Trip final dikosongkan dan
// memicu muat ulang pendapatan; trip berjalan disimpan dan rutenya dimuat.
internal fun DriverViewModel.applyTripUpdate(trip: Trip) {
    if (trip.status == "COMPLETED" || trip.status == "CANCELLED") {
        val label = Format.tripStatus(trip.status)
        routeForTrip = null
        _state.update { it.copy(activeTrip = null, route = emptyList(), info = "Trip $label.") }
        loadEarnings()
        loadHistory()
    } else {
        _state.update { it.copy(activeTrip = trip) }
        loadRoute(trip.id)
    }
}

// Memuat geometri rute trip aktif dari server (sekali per trip).
internal fun DriverViewModel.loadRoute(tripId: String) {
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
