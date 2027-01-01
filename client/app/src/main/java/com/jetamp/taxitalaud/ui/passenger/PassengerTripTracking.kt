package com.jetamp.taxitalaud.ui.passenger

import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.realtime.tripOrNull
import com.jetamp.taxitalaud.util.Format
import com.jetamp.taxitalaud.util.toGeoPoints
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

// Pelacakan realtime & rute untuk alur penumpang: menyimak peristiwa WebSocket,
// memperbarui trip aktif, dan memuat geometri rute.

// Menyimak status koneksi dan peristiwa trip dari kanal realtime.
internal fun PassengerViewModel.observeRealtime() {
    viewModelScope.launch {
        realtime.connected.collect { connected ->
            uiState.update { it.copy(realtimeConnected = connected) }
        }
    }
    viewModelScope.launch {
        realtime.events.collect { message ->
            val trip = message.tripOrNull(json) ?: return@collect
            applyTripUpdate(trip)
        }
    }
}

// Menandai trip aktif selesai/dibatalkan berdasarkan peristiwa realtime.
internal fun PassengerViewModel.applyTripUpdate(trip: Trip) {
    if (trip.status == "COMPLETED" || trip.status == "CANCELLED") {
        val label = Format.tripStatus(trip.status)
        routeForTrip = null
        uiState.update {
            val newHistory = mergeHistory(it.history, trip)
            it.copy(
                activeTrip = null,
                route = emptyList(),
                history = newHistory,
                pendingRating = if (trip.status == "COMPLETED") {
                    it.pendingRating ?: firstUnrated(newHistory, dismissedRatings)
                } else {
                    it.pendingRating
                },
                info = "Perjalanan $label.",
            )
        }
    } else {
        uiState.update { it.copy(activeTrip = trip) }
        loadRoute(trip.id)
    }
}

// Memuat geometri rute trip aktif dari server (sekali per trip).
internal fun PassengerViewModel.loadRoute(tripId: String) {
    if (tripId.isBlank() || tripId == routeForTrip) return
    routeForTrip = tripId
    viewModelScope.launch {
        runCatching { repo.tripRoute(tripId) }
            .onSuccess { response ->
                val points = response.geometry.toGeoPoints()
                if (points.isNotEmpty()) uiState.update { it.copy(route = points) }
            }
        // Kegagalan memuat rute tidak fatal; peta tetap menampilkan penanda.
    }
}

// Perjalanan selesai paling awal yang belum dinilai dan belum dilewati.
internal fun firstUnrated(trips: List<Trip>, dismissed: Set<String>): Trip? =
    trips.firstOrNull {
        it.status == "COMPLETED" && it.rating == null && it.id !in dismissed
    }

// Menaruh trip terbaru di depan riwayat tanpa duplikasi.
internal fun mergeHistory(history: List<Trip>, trip: Trip): List<Trip> {
    val without = history.filterNot { it.id == trip.id }
    return listOf(trip) + without
}
