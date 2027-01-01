package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.DirectionsCar
import androidx.compose.material.icons.filled.Person
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.HorizontalDivider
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
import com.jetamp.taxitalaud.data.model.isPaid
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.MapLegend
import com.jetamp.taxitalaud.ui.components.NavigateButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatusPill
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeSoft
import com.jetamp.taxitalaud.util.Format

// Kartu perjalanan aktif penumpang: status, rincian, driver, navigasi, dan bayar.
// Selama driver menuju titik jemput, penumpang melihat posisi driver dan rute
// penjemputannya (driver -> titik jemput) yang diperbarui secara realtime.
@Composable
internal fun PassengerActiveTripCard(
    trip: Trip,
    route: List<GeoPoint>,
    driverPoint: GeoPoint?,
    pickupRoute: List<GeoPoint>,
    paying: Boolean,
    onPay: () -> Unit,
    onCancel: () -> Unit,
) {
    val approaching = isApproaching(trip.status)
    // Saat driver menuju jemput, garis rute digambar dari posisi driver ke titik
    // jemput; pada fase lain dipakai rute perjalanan (jemput -> tujuan).
    val shownRoute = if (approaching && pickupRoute.isNotEmpty()) pickupRoute else route
    val shownDriver = driverPoint ?: trip.driverPoint
    SectionCard(title = "Perjalanan Aktif", modifier = Modifier.testTag("card_active_trip")) {
        StatusPill(text = Format.tripStatus(trip.status), container = Orange)
        Spacer(Modifier.height(12.dp))
        MapCanvas(
            geofence = null,
            pickup = trip.pickup,
            dropoff = trip.dropoff,
            driver = shownDriver,
            route = shownRoute,
            modifier = Modifier
                .fillMaxWidth()
                .height(200.dp),
        )
        Spacer(Modifier.height(8.dp))
        MapLegend()
        Spacer(Modifier.height(14.dp))

        DriverPanel(trip, approaching)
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
                    text = "Total tarif",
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
        NavigateButton(destination = trip.dropoff, modifier = Modifier.fillMaxWidth())

        // Tombol bayar Midtrans hanya muncul bila metode Midtrans dan belum lunas.
        if (trip.paymentMethod == "MIDTRANS" && !trip.isPaid) {
            Spacer(Modifier.height(10.dp))
            Button(
                onClick = onPay,
                enabled = !paying,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(52.dp)
                    .testTag("btn_pay_midtrans"),
            ) {
                Text(if (paying) "Menyiapkan pembayaran…" else "Bayar sekarang", fontWeight = FontWeight.SemiBold)
            }
        }

        Spacer(Modifier.height(10.dp))
        OutlinedButton(
            onClick = onCancel,
            shape = MaterialTheme.shapes.medium,
            colors = ButtonDefaults.outlinedButtonColors(contentColor = MaterialTheme.colorScheme.error),
            modifier = Modifier
                .fillMaxWidth()
                .height(52.dp),
        ) {
            Text("Batalkan perjalanan", fontWeight = FontWeight.SemiBold)
        }
    }
}

// Panel informasi driver: avatar, nama, dan pelat; atau pesan menunggu driver.
@Composable
private fun DriverPanel(trip: Trip, approaching: Boolean) {
    if (trip.driverName.isNotBlank()) {
        Surface(
            color = MaterialTheme.colorScheme.surfaceVariant,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier.fillMaxWidth(),
        ) {
            Row(
                modifier = Modifier.padding(14.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                IconBadge(
                    icon = Icons.Filled.Person,
                    tint = Orange,
                    container = OrangeSoft,
                    size = 44.dp,
                )
                Spacer(Modifier.width(12.dp))
                Column(Modifier.weight(1f)) {
                    Text(
                        text = if (approaching) "Driver sedang menjemput Anda" else "Driver Anda",
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Text(
                        text = trip.driverName,
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.SemiBold,
                    )
                    if (trip.driverPlate.isNotBlank()) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(
                                imageVector = Icons.Filled.DirectionsCar,
                                contentDescription = null,
                                tint = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.size(16.dp),
                            )
                            Spacer(Modifier.width(4.dp))
                            Text(
                                text = trip.driverPlate,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                }
            }
        }
        if (trip.driverPhone.isNotBlank()) {
            Spacer(Modifier.height(8.dp))
            HorizontalDivider()
            Spacer(Modifier.height(4.dp))
            KeyValueRow("Telepon", trip.driverPhone)
        }
    } else {
        Surface(
            color = MaterialTheme.colorScheme.surfaceVariant,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier.fillMaxWidth(),
        ) {
            Text(
                text = "Menunggu driver menerima pesanan…",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(14.dp),
            )
        }
    }
}
