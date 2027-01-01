package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.MyLocation
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.Button
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.MapLegend
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.util.Format

// Kartu rencana perjalanan: pilih titik, jenis kendaraan, metode bayar, estimasi.
@Composable
internal fun PassengerBookingCard(
    state: PassengerUiState,
    onPickPickup: () -> Unit,
    onPickDropoff: () -> Unit,
    onUseMyLocation: () -> Unit,
    onVehicleType: (String) -> Unit,
    onPaymentMethod: (String) -> Unit,
    onEstimate: () -> Unit,
    onBook: () -> Unit,
    onRefresh: () -> Unit,
) {
    // Metode pembayaran yang bisa dipilih: dari server bila tersedia, jika belum ada pakai bawaan.
    val availableMethods = state.estimate?.paymentMethods?.takeIf { it.isNotEmpty() }
        ?: listOf("CASH", "MIDTRANS")

    SectionCard(
        title = "Rencana Perjalanan",
        modifier = Modifier.testTag("card_booking"),
    ) {
        MapCanvas(
            geofence = state.geofence,
            pickup = state.pickup,
            dropoff = state.dropoff,
            driver = null,
            route = state.route,
            modifier = Modifier
                .fillMaxWidth()
                .height(200.dp),
        )
        Spacer(Modifier.height(8.dp))
        MapLegend()
        Spacer(Modifier.height(16.dp))

        PointPickerRow(
            label = "Jemput",
            value = state.pickupLabel.ifBlank { "Belum dipilih" },
            testTag = "btn_select_pickup",
            onClick = onPickPickup,
        )
        Spacer(Modifier.height(8.dp))
        PointPickerRow(
            label = "Tujuan",
            value = state.dropoffLabel.ifBlank { "Belum dipilih" },
            testTag = "btn_select_dropoff",
            onClick = onPickDropoff,
        )
        Spacer(Modifier.height(8.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            OutlinedButton(onClick = onUseMyLocation) {
                Icon(Icons.Filled.MyLocation, contentDescription = null)
                Spacer(Modifier.width(8.dp))
                Text("Lokasi saya")
            }
            Spacer(Modifier.width(8.dp))
            IconButton(onClick = onRefresh) {
                Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang")
            }
        }

        Spacer(Modifier.height(16.dp))
        Text("Jenis kendaraan", style = MaterialTheme.typography.labelLarge)
        Spacer(Modifier.height(8.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            FilterChip(
                selected = state.vehicleType == "TAXI",
                onClick = { onVehicleType("TAXI") },
                label = { Text("Taksi") },
            )
            FilterChip(
                selected = state.vehicleType == "OJEK",
                onClick = { onVehicleType("OJEK") },
                label = { Text("Ojek") },
            )
        }

        Spacer(Modifier.height(16.dp))
        Text("Metode pembayaran", style = MaterialTheme.typography.labelLarge)
        Spacer(Modifier.height(8.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            availableMethods.forEach { method ->
                FilterChip(
                    selected = state.paymentMethod == method,
                    onClick = { onPaymentMethod(method) },
                    label = { Text(Format.paymentMethod(method)) },
                    modifier = Modifier.testTag("chip_payment_$method"),
                )
            }
        }

        Spacer(Modifier.height(16.dp))
        state.estimate?.let { estimate ->
            HorizontalDivider()
            Spacer(Modifier.height(12.dp))
            KeyValueRow("Jarak", Format.km(estimate.quote.distanceKm))
            KeyValueRow("Perkiraan waktu", Format.minutes(estimate.quote.durationMin))
            KeyValueRow(
                label = "Tarif ${Format.vehicleType(estimate.quote.vehicleType)}",
                value = Format.rupiah(estimate.quote.total),
                emphasis = true,
            )
            Spacer(Modifier.height(12.dp))
        }

        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            OutlinedButton(
                onClick = onEstimate,
                enabled = !state.loading,
                modifier = Modifier
                    .weight(1f)
                    .testTag("btn_estimate"),
            ) {
                Text("Estimasi")
            }
            Button(
                onClick = onBook,
                enabled = !state.loading,
                modifier = Modifier
                    .weight(1f)
                    .testTag("btn_book"),
            ) {
                Text("Pesan")
            }
        }
    }
}

// Tombol pemilih satu titik (jemput / tujuan) beserta labelnya.
@Composable
private fun PointPickerRow(
    label: String,
    value: String,
    testTag: String,
    onClick: () -> Unit,
) {
    OutlinedButton(
        onClick = onClick,
        modifier = Modifier
            .fillMaxWidth()
            .testTag(testTag),
    ) {
        Icon(Icons.Filled.LocationOn, contentDescription = null)
        Spacer(Modifier.width(8.dp))
        Column(Modifier.weight(1f)) {
            Text(label, style = MaterialTheme.typography.labelSmall)
            Text(value, style = MaterialTheme.typography.bodyMedium)
        }
    }
}
