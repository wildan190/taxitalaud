package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocalTaxi
import androidx.compose.material.icons.filled.Navigation
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.ui.components.DangerButton
import com.jetamp.taxitalaud.ui.components.FarePanel
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.MapLegend
import com.jetamp.taxitalaud.ui.components.PrimaryButton
import com.jetamp.taxitalaud.ui.components.SecondaryButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatusPill
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.util.Format

// Kartu trip yang sedang dijalankan driver: peta rute, detail, dan aksi maju/batal.
@Composable
internal fun DriverActiveTripCard(
    trip: Trip,
    route: List<GeoPoint>,
    onNavigate: () -> Unit,
    onAdvance: () -> Unit,
    onCancel: () -> Unit,
) {
    val action = DriverViewModel.actionLabel(trip.status)
    SectionCard(
        title = "Trip Berjalan",
        subtitle = "Ikuti alur untuk menyelesaikan order ini",
        icon = Icons.Filled.LocalTaxi,
        modifier = Modifier.testTag("card_driver_trip"),
    ) {
        StatusPill(text = Format.tripStatus(trip.status), container = Orange)
        Spacer(Modifier.height(12.dp))
        MapCanvas(
            geofence = null,
            pickup = trip.pickup,
            dropoff = trip.dropoff,
            driver = trip.driverPoint,
            route = route,
            modifier = Modifier
                .fillMaxWidth()
                .height(180.dp),
        )
        Spacer(Modifier.height(8.dp))
        MapLegend()
        Spacer(Modifier.height(14.dp))

        KeyValueRow("Penumpang", trip.passengerName.ifBlank { "—" })
        KeyValueRow("Jemput", trip.pickupAddress.ifBlank { "—" })
        KeyValueRow("Tujuan", trip.dropoffAddress.ifBlank { "—" })
        KeyValueRow("Jarak", Format.km(trip.distanceKm))

        Spacer(Modifier.height(14.dp))
        FarePanel(label = "Tarif perjalanan", amount = Format.rupiah(trip.fareIdr))

        Spacer(Modifier.height(12.dp))
        SecondaryButton(
            text = "Mulai navigasi",
            onClick = onNavigate,
            leadingIcon = Icons.Filled.Navigation,
            modifier = Modifier.testTag("btn_navigate"),
        )
        if (action != null) {
            Spacer(Modifier.height(10.dp))
            PrimaryButton(
                text = action,
                onClick = onAdvance,
                modifier = Modifier.testTag("btn_advance"),
            )
        }
        Spacer(Modifier.height(10.dp))
        DangerButton(text = "Batalkan trip", onClick = onCancel)
    }
}
