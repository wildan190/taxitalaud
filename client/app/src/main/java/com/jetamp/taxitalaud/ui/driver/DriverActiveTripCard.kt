package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Navigation
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.MapLegend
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
    SectionCard(title = "Trip Berjalan", modifier = Modifier.testTag("card_driver_trip")) {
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

        Spacer(Modifier.height(10.dp))
        Surface(
            color = MaterialTheme.colorScheme.primaryContainer,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier.fillMaxWidth(),
        ) {
            Row(
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 14.dp),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "Tarif perjalanan",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onPrimaryContainer,
                )
                Text(
                    text = Format.rupiah(trip.fareIdr),
                    style = MaterialTheme.typography.titleLarge,
                    color = MaterialTheme.colorScheme.primary,
                )
            }
        }

        Spacer(Modifier.height(12.dp))
        OutlinedButton(
            onClick = onNavigate,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp)
                .testTag("btn_navigate"),
        ) {
            Icon(Icons.Filled.Navigation, contentDescription = null)
            Spacer(Modifier.width(8.dp))
            Text("Mulai navigasi", fontWeight = FontWeight.SemiBold)
        }
        Spacer(Modifier.height(10.dp))
        if (action != null) {
            Button(
                onClick = onAdvance,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(52.dp)
                    .testTag("btn_advance"),
            ) {
                Text(action, fontWeight = FontWeight.SemiBold)
            }
            Spacer(Modifier.height(10.dp))
        }
        OutlinedButton(
            onClick = onCancel,
            shape = MaterialTheme.shapes.medium,
            colors = ButtonDefaults.outlinedButtonColors(contentColor = MaterialTheme.colorScheme.error),
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp),
        ) {
            Text("Batalkan trip", fontWeight = FontWeight.SemiBold)
        }
    }
}
