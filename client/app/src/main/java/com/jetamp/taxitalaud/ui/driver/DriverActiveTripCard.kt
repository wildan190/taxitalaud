package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.NavigateButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatusPill
import com.jetamp.taxitalaud.util.Format

// Kartu trip yang sedang dijalankan driver: peta rute, detail, dan aksi maju/batal.
@Composable
internal fun DriverActiveTripCard(
    trip: Trip,
    route: List<GeoPoint>,
    onAdvance: () -> Unit,
    onCancel: () -> Unit,
) {
    val action = DriverViewModel.actionLabel(trip.status)
    SectionCard(title = "Trip Berjalan", modifier = Modifier.testTag("card_driver_trip")) {
        StatusPill(text = Format.tripStatus(trip.status), container = MaterialTheme.colorScheme.primary)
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
        Spacer(Modifier.height(12.dp))
        KeyValueRow("Penumpang", trip.passengerName.ifBlank { "—" })
        KeyValueRow("Jemput", trip.pickupAddress.ifBlank { "—" })
        KeyValueRow("Tujuan", trip.dropoffAddress.ifBlank { "—" })
        KeyValueRow("Jarak", Format.km(trip.distanceKm))
        KeyValueRow("Tarif", Format.rupiah(trip.fareIdr), emphasis = true)
        Spacer(Modifier.height(12.dp))
        NavigateButton(destination = trip.dropoff, modifier = Modifier.fillMaxWidth())
        Spacer(Modifier.height(8.dp))
        if (action != null) {
            Button(
                onClick = onAdvance,
                modifier = Modifier
                    .fillMaxWidth()
                    .testTag("btn_advance"),
            ) {
                Text(action)
            }
            Spacer(Modifier.height(8.dp))
        }
        OutlinedButton(onClick = onCancel, modifier = Modifier.fillMaxWidth()) {
            Text("Batalkan trip")
        }
    }
}
