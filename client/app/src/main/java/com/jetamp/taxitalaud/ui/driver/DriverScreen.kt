package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.MyLocation
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.Button
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.jetamp.taxitalaud.data.local.Session
import com.jetamp.taxitalaud.data.model.Driver
import com.jetamp.taxitalaud.data.model.EarningsResponse
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Offer
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.components.NavigateButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatusPill
import com.jetamp.taxitalaud.ui.components.TalaudTopBar
import com.jetamp.taxitalaud.util.Format

// Layar utama driver: toggle online, daftar order, trip aktif, dan pendapatan.
@Composable
fun DriverScreen(
    session: Session,
    onSwitchRole: (String) -> Unit,
    onLogout: () -> Unit,
    viewModel: DriverViewModel = viewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val approved = state.driver?.status == "APPROVED"

    Scaffold(
        topBar = {
            TalaudTopBar(
                title = "Mode Driver",
                session = session,
                onSwitchRole = onSwitchRole,
                onLogout = onLogout,
                connected = state.realtimeConnected,
            )
        },
    ) { padding ->
        LazyColumn(
            modifier = Modifier
                .fillMaxWidth()
                .padding(padding)
                .padding(horizontal = 16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            item { Spacer(Modifier.height(4.dp)) }
            item {
                state.error?.let {
                    MessageBanner(it, isError = true, onDismiss = viewModel::dismissMessages)
                }
                state.info?.let {
                    MessageBanner(it, isError = false, onDismiss = viewModel::dismissMessages)
                }
            }
            if (state.loading) {
                item { LinearProgressIndicator(Modifier.fillMaxWidth()) }
            }

            item {
                state.driver?.let { driver -> DriverProfileCard(driver) }
            }

            item {
                OnlineCard(
                    online = state.online,
                    approved = approved,
                    onToggle = viewModel::toggleOnline,
                    onSendLocation = viewModel::sendLocation,
                )
            }

            state.activeTrip?.let { trip ->
                item {
                    ActiveTripCard(
                        trip = trip,
                        route = state.route,
                        onAdvance = viewModel::advanceTrip,
                        onCancel = { viewModel.cancelTrip() },
                    )
                }
            }

            item {
                OffersCard(
                    offers = state.offers,
                    enabled = approved && state.online,
                    onAccept = viewModel::acceptOffer,
                    onReject = viewModel::rejectOffer,
                    onRefresh = viewModel::loadOffers,
                )
            }

            item { EarningsCard(state.earnings, onRefresh = viewModel::loadEarnings) }
            item { Spacer(Modifier.height(24.dp)) }
        }
    }
}

@Composable
private fun DriverProfileCard(driver: Driver) {
    SectionCard(title = "Profil Driver") {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                text = driver.fullName.ifBlank { "Driver" },
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.SemiBold,
            )
            StatusPill(
                text = Format.driverStatus(driver.status),
                container = if (driver.status == "APPROVED") {
                    MaterialTheme.colorScheme.primary
                } else {
                    MaterialTheme.colorScheme.error
                },
            )
        }
        Spacer(Modifier.height(8.dp))
        KeyValueRow("Kendaraan", Format.vehicleType(driver.vehicleType))
        KeyValueRow("Pelat", driver.vehiclePlate.ifBlank { "—" })
        KeyValueRow("Sim", driver.licenseNumber.ifBlank { "—" })
        KeyValueRow("Rating", "%.1f".format(driver.rating))
        KeyValueRow("Total trip", driver.totalTrips.toString())
    }
}

@Composable
private fun OnlineCard(
    online: Boolean,
    approved: Boolean,
    onToggle: () -> Unit,
    onSendLocation: () -> Unit,
) {
    SectionCard(title = "Status Kerja") {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(Modifier.weight(1f)) {
                Text(
                    text = if (online) "Online" else "Offline",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold,
                    color = if (online) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Text(
                    text = if (online) "Menerima order di sekitar Anda." else "Anda tidak menerima order.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Switch(
                checked = online,
                onCheckedChange = { onToggle() },
                enabled = approved,
                modifier = Modifier.testTag("switch_online"),
            )
        }

        if (!approved) {
            Spacer(Modifier.height(8.dp))
            Text(
                text = "Akun driver belum diverifikasi admin. Hubungi admin untuk aktivasi.",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.error,
            )
        }

        Spacer(Modifier.height(12.dp))
        OutlinedButton(
            onClick = onSendLocation,
            modifier = Modifier
                .fillMaxWidth()
                .testTag("btn_send_location"),
        ) {
            Icon(Icons.Filled.MyLocation, contentDescription = null)
            Spacer(Modifier.width(8.dp))
            Text("Kirim lokasi sekarang")
        }
    }
}

@Composable
private fun ActiveTripCard(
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

@Composable
private fun OffersCard(
    offers: List<Offer>,
    enabled: Boolean,
    onAccept: (String) -> Unit,
    onReject: (String) -> Unit,
    onRefresh: () -> Unit,
) {
    SectionCard(title = "Tawaran Order") {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = if (!enabled) "Aktifkan mode online untuk menerima order." else "${offers.size} tawaran menunggu",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.weight(1f),
            )
            IconButton(onClick = onRefresh) {
                Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang tawaran")
            }
        }

        if (offers.isEmpty()) {
            Text(
                text = "Belum ada tawaran.",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            return@SectionCard
        }

        offers.forEach { offer ->
            Column(Modifier.fillMaxWidth().padding(vertical = 8.dp)) {
                Text(
                    text = offer.passengerName.ifBlank { "Penumpang" },
                    style = MaterialTheme.typography.bodyLarge,
                    fontWeight = FontWeight.SemiBold,
                )
                Text(
                    text = "${offer.pickupAddress.ifBlank { "—" }} → ${offer.dropoffAddress.ifBlank { "—" }}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(4.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(
                        text = Format.km(offer.distanceKm),
                        style = MaterialTheme.typography.labelMedium,
                    )
                    Text(
                        text = "≈ ${Format.km(offer.driverDistanceKm)} ke jemput",
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Text(
                        text = Format.rupiah(offer.fareIdr),
                        style = MaterialTheme.typography.labelMedium,
                        fontWeight = FontWeight.Bold,
                        color = MaterialTheme.colorScheme.primary,
                    )
                }
                Spacer(Modifier.height(8.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Button(
                        onClick = { onAccept(offer.tripId) },
                        enabled = enabled,
                        modifier = Modifier
                            .weight(1f)
                            .testTag("btn_accept_${offer.tripId}"),
                    ) {
                        Text("Terima")
                    }
                    OutlinedButton(
                        onClick = { onReject(offer.tripId) },
                        enabled = enabled,
                        modifier = Modifier.weight(1f),
                    ) {
                        Text("Tolak")
                    }
                }
            }
            HorizontalDivider()
        }
    }
}

@Composable
private fun EarningsCard(
    earnings: EarningsResponse?,
    onRefresh: () -> Unit,
) {
    SectionCard(title = "Pendapatan Hari Ini") {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = earnings?.date ?: "—",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.weight(1f),
            )
            IconButton(onClick = onRefresh) {
                Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang pendapatan")
            }
        }
        KeyValueRow("Trip selesai", (earnings?.completedTrips ?: 0).toString())
        KeyValueRow("Trip dibatalkan", (earnings?.cancelledTrips ?: 0).toString())
        KeyValueRow("Total pendapatan", Format.rupiah(earnings?.totalFareIdr ?: 0), emphasis = true)
    }
}
