package com.jetamp.taxitalaud.ui.driver

import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.realtime.tripOrNull
import com.jetamp.taxitalaud.util.TALAUD_CENTER
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

// Berlangganan kanal realtime: status koneksi dan pembaruan trip.
internal fun DriverViewModel.observeRealtime() {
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

// Heartbeat lokasi berkala selama driver online (Redis TTL butuh pembaruan).
internal fun DriverViewModel.startHeartbeat() {
    if (heartbeatJob?.isActive == true) return
    heartbeatJob = viewModelScope.launch {
        while (isActive) {
            val point = location.lastKnown() ?: TALAUD_CENTER
            runCatching { repo.sendDriverLocation(point.lat, point.lng) }
            loadOffers()
            delay(DriverViewModel.HEARTBEAT_INTERVAL_MS)
        }
    }
}

internal fun DriverViewModel.stopHeartbeat() {
    heartbeatJob?.cancel()
    heartbeatJob = null
}
