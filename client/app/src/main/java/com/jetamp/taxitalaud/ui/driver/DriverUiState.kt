package com.jetamp.taxitalaud.ui.driver

import com.jetamp.taxitalaud.data.model.Driver
import com.jetamp.taxitalaud.data.model.EarningsResponse
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Offer
import com.jetamp.taxitalaud.data.model.Trip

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
    // Riwayat perjalanan yang pernah ditangani driver.
    val history: List<Trip> = emptyList(),
    // Status konektivitas WebSocket realtime.
    val realtimeConnected: Boolean = false,
)
