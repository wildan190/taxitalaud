package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.material3.Button
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.data.model.isPaid
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.MapLegend
import com.jetamp.taxitalaud.ui.components.NavigateButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatusPill
import com.jetamp.taxitalaud.util.Format

// Kartu perjalanan aktif penumpang: status, rincian, driver, navigasi, dan bayar.
@Composable
internal fun PassengerActiveTripCard(
    trip: Trip,
    route: List<GeoPoint>,
    paying: Boolean,
    onPay: () -> Unit,
    onCancel: () -> Unit,
) {
    SectionCard(title = "Perjalanan Aktif", modifier = Modifier.testTag("card_active_trip")) {
        StatusPill(
            text = Format.tripStatus(trip.status),
            container = MaterialTheme.colorScheme.primary,
        )
        Spacer(Modifier.height(12.dp))
        MapCanvas(
            geofence = null,
            pickup = trip.pickup,
            dropoff = trip.dropoff,
            driver = trip.driverPoint,
            route = route,
            modifier = Modifier
                .fillMaxWidth()
                .height(200.dp),
        )
        Spacer(Modifier.height(8.dp))
        MapLegend()
        Spacer(Modifier.height(12.dp))

        KeyValueRow("Jemput", trip.pickupAddress.ifBlank { "—" })
        KeyValueRow("Tujuan", trip.dropoffAddress.ifBlank { "—" })
        KeyValueRow("Kendaraan", Format.vehicleType(trip.vehicleType))
        KeyValueRow("Pembayaran", Format.paymentMethod(trip.paymentMethod))
        // Status pembayaran hanya relevan untuk pembayaran non-tunai (Midtrans).
        if (trip.paymentMethod == "MIDTRANS") {
            KeyValueRow("Status pembayaran", Format.paymentStatus(trip.paymentStatus))
        }
        KeyValueRow("Jarak", Format.km(trip.distanceKm))
        KeyValueRow("Tarif", Format.rupiah(trip.fareIdr), emphasis = true)

        if (trip.driverName.isNotBlank()) {
            Spacer(Modifier.height(8.dp))
            HorizontalDivider()
            Spacer(Modifier.height(8.dp))
            Text("Driver Anda", style = MaterialTheme.typography.labelLarge)
            Spacer(Modifier.height(4.dp))
            KeyValueRow("Nama", trip.driverName)
            if (trip.driverPlate.isNotBlank()) KeyValueRow("Pelat", trip.driverPlate)
            if (trip.driverPhone.isNotBlank()) KeyValueRow("Telepon", trip.driverPhone)
        } else {
            Spacer(Modifier.height(8.dp))
            Text(
                text = "Menunggu driver menerima pesanan…",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }

        Spacer(Modifier.height(12.dp))
        NavigateButton(destination = trip.dropoff, modifier = Modifier.fillMaxWidth())

        // Tombol bayar Midtrans hanya muncul bila metode Midtrans dan belum lunas.
        if (trip.paymentMethod == "MIDTRANS" && !trip.isPaid) {
            Spacer(Modifier.height(8.dp))
            Button(
                onClick = onPay,
                enabled = !paying,
                modifier = Modifier
                    .fillMaxWidth()
                    .testTag("btn_pay_midtrans"),
            ) {
                Text(if (paying) "Menyiapkan pembayaran…" else "Bayar sekarang")
            }
        }

        Spacer(Modifier.height(8.dp))
        OutlinedButton(onClick = onCancel, modifier = Modifier.fillMaxWidth()) {
            Text("Batalkan perjalanan")
        }
    }
}
