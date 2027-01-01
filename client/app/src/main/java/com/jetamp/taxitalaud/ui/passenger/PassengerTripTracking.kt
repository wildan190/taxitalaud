package com.jetamp.taxitalaud.ui.passenger

import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.realtime.driverLocationOrNull
import com.jetamp.taxitalaud.realtime.tripOrNull
import com.jetamp.taxitalaud.util.Format
import com.jetamp.taxitalaud.util.toGeoPoints
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

// Pelacakan realtime & rute untuk alur penumpang: menyimak peristiwa WebSocket,
// memperbarui trip aktif, posisi driver, dan memuat geometri rute.

// Status trip saat driver sedang menuju titik jemput.
internal fun isApproaching(status: String): Boolean =
    status == "DRIVER_ASSIGNED" || status == "DRIVER_ARRIVING"

// Menyimak status koneksi dan peristiwa trip dari kanal realtime.
internal fun PassengerViewModel.observeRealtime() {
    viewModelScope.launch {
        realtime.connected.collect { connected ->
            uiState.update { it.copy(realtimeConnected = connected) }
        }
    }
    viewModelScope.launch {
        realtime.events.collect { message ->
            val location = message.driverLocationOrNull(json)
            if (location != null) {
                onDriverLocation(message.tripId, location)
                return@collect
            }
            val trip = message.tripOrNull(json) ?: return@collect
            applyTripUpdate(trip)
        }
    }
}

// Menerapkan posisi live driver. Posisi selalu disimpan agar penanda driver
// mengikuti pergerakannya; rute driver -> titik jemput dihitung selama fase
// penjemputan sehingga penumpang melihat driver yang mendekat.
internal fun PassengerViewModel.onDriverLocation(tripId: String?, point: GeoPoint) {
    val trip = uiState.value.activeTrip ?: return
    if (tripId != null && tripId != trip.id) return
    uiState.update { it.copy(driverPoint = point) }
    if (!isApproaching(trip.status)) return
    viewModelScope.launch {
        runCatching { repo.geoRoute(point, trip.pickup) }
            .onSuccess { response ->
                val points = response.geometry.toGeoPoints()
                if (points.isNotEmpty()) uiState.update { it.copy(pickupRoute = points) }
            }
        // Kegagalan memuat rute penjemputan tidak fatal; penanda driver tetap ada.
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
                driverPoint = null,
                pickupRoute = emptyList(),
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
        val approaching = isApproaching(trip.status)
        // Beri tahu penumpang saat driver baru saja ditugaskan (status berpindah
        // dari "mencari driver" ke DRIVER_ASSIGNED dengan nama driver terisi).
        val previouslyAssigned = uiState.value.activeTrip?.driverName?.isNotBlank() == true
        val newlyAssigned = !previouslyAssigned &&
            trip.status == "DRIVER_ASSIGNED" &&
            trip.driverName.isNotBlank()
        uiState.update {
            it.copy(
                activeTrip = trip,
                // Rute penjemputan hanya relevan selama driver menuju titik jemput.
                pickupRoute = if (approaching) it.pickupRoute else emptyList(),
                info = if (newlyAssigned) {
                    "Driver sudah dapat: ${trip.driverName}. Bersiap menuju titik jemput."
                } else {
                    it.info
                },
            )
        }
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
