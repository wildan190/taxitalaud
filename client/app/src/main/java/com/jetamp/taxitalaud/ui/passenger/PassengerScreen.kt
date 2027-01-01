package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.MyLocation
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.jetamp.taxitalaud.data.local.Session
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.data.model.isPaid
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.MapLegend
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.components.NavigateButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatusPill
import com.jetamp.taxitalaud.ui.components.TalaudTopBar
import com.jetamp.taxitalaud.util.Format
import com.jetamp.taxitalaud.util.openUrlInBrowser

private enum class PickerTarget { PICKUP, DROPOFF }

// Warna bintang penilaian yang disorot (kuning amber).
private val RatingStarColor = Color(0xFFF59E0B)

// Layar utama penumpang: memilih titik, estimasi tarif, memesan, dan melacak.
@Composable
fun PassengerScreen(
    session: Session,
    onSwitchRole: (String) -> Unit,
    onLogout: () -> Unit,
    viewModel: PassengerViewModel = viewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    var pickerTarget by remember { mutableStateOf<PickerTarget?>(null) }
    var manualTarget by remember { mutableStateOf<PickerTarget?>(null) }

    // Membuka halaman pembayaran Midtrans saat intent berhasil diminta.
    LaunchedEffect(state.paymentRedirectUrl) {
        val url = state.paymentRedirectUrl ?: return@LaunchedEffect
        val opened = runCatching { openUrlInBrowser(context, url) }.getOrDefault(false)
        viewModel.onPaymentRedirectHandled(opened)
    }

    // Setelah pengguna kembali dari halaman pembayaran, segarkan status trip.
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        viewModel.refreshActiveTripOnReturn()
    }

    Scaffold(
        topBar = {
            TalaudTopBar(
                title = if (state.activeTrip != null) "Perjalanan Aktif" else "Pesan Taksi",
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

            val activeTrip = state.activeTrip
            if (activeTrip != null) {
                item {
                    ActiveTripCard(
                        trip = activeTrip,
                        route = state.route,
                        paying = state.paymentInProgress,
                        onPay = viewModel::payWithMidtrans,
                        onCancel = { viewModel.cancelActiveTrip() },
                    )
                }
            } else {
                item {
                    BookingCard(
                        state = state,
                        onPickPickup = { pickerTarget = PickerTarget.PICKUP },
                        onPickDropoff = { pickerTarget = PickerTarget.DROPOFF },
                        onUseMyLocation = viewModel::useMyLocationAsPickup,
                        onVehicleType = viewModel::setVehicleType,
                        onPaymentMethod = viewModel::setPaymentMethod,
                        onEstimate = viewModel::estimate,
                        onBook = viewModel::book,
                        onRefresh = viewModel::refresh,
                    )
                }
            }

            if (state.announcements.isNotEmpty()) {
                item {
                    SectionCard(title = "Pengumuman") {
                        state.announcements.take(3).forEach { announcement ->
                            Text(
                                text = announcement.title,
                                style = MaterialTheme.typography.bodyMedium,
                                fontWeight = FontWeight.SemiBold,
                            )
                            Text(
                                text = announcement.body,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                            Spacer(Modifier.height(8.dp))
                        }
                    }
                }
            }

            item { HistoryCard(history = state.history) }
            item { Spacer(Modifier.height(24.dp)) }
        }
    }

    pickerTarget?.let { target ->
        PoiPickerDialog(
            title = if (target == PickerTarget.PICKUP) "Pilih titik jemput" else "Pilih tujuan",
            pois = state.pois,
            onPick = { poi ->
                if (target == PickerTarget.PICKUP) viewModel.selectPickup(poi) else viewModel.selectDropoff(poi)
                pickerTarget = null
            },
            onManual = {
                manualTarget = target
                pickerTarget = null
            },
            onDismiss = { pickerTarget = null },
        )
    }

    manualTarget?.let { target ->
        ManualCoordinateDialog(
            title = if (target == PickerTarget.PICKUP) "Koordinat jemput" else "Koordinat tujuan",
            onConfirm = { lat, lng ->
                if (target == PickerTarget.PICKUP) viewModel.setPickupManual(lat, lng) else viewModel.setDropoffManual(lat, lng)
                manualTarget = null
            },
            onDismiss = { manualTarget = null },
        )
    }

    state.pendingRating?.let { trip ->
        RatingDialog(
            trip = trip,
            submitting = state.ratingSubmitting,
            onDismiss = viewModel::dismissRating,
            onSubmit = viewModel::submitRating,
        )
    }
}

@Composable
private fun BookingCard(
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

@Composable
private fun ActiveTripCard(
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

@Composable
private fun HistoryCard(history: List<Trip>) {
    SectionCard(title = "Riwayat Perjalanan") {
        if (history.isEmpty()) {
            Text(
                text = "Belum ada perjalanan.",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            return@SectionCard
        }
        history.take(10).forEach { trip ->
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(vertical = 6.dp),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Column(Modifier.weight(1f)) {
                    Text(
                        text = "${trip.pickupAddress.ifBlank { "—" }} → ${trip.dropoffAddress.ifBlank { "—" }}",
                        style = MaterialTheme.typography.bodyMedium,
                    )
                    Text(
                        text = "${Format.vehicleType(trip.vehicleType)} · ${Format.km(trip.distanceKm)}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    trip.rating?.let { value ->
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(
                                imageVector = Icons.Filled.Star,
                                contentDescription = null,
                                tint = RatingStarColor,
                                modifier = Modifier.size(12.dp),
                            )
                            Spacer(Modifier.width(2.dp))
                            Text(
                                text = "$value/5",
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                }
                Column(horizontalAlignment = Alignment.End) {
                    Text(
                        text = Format.rupiah(trip.fareIdr),
                        style = MaterialTheme.typography.bodyMedium,
                        fontWeight = FontWeight.SemiBold,
                    )
                    Text(
                        text = Format.tripStatus(trip.status),
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
            HorizontalDivider()
        }
    }
}

@Composable
private fun PoiPickerDialog(
    title: String,
    pois: List<Poi>,
    onPick: (Poi) -> Unit,
    onManual: () -> Unit,
    onDismiss: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = {
            Column {
                if (pois.isEmpty()) {
                    Text(
                        text = "Daftar lokasi belum tersedia.",
                        style = MaterialTheme.typography.bodyMedium,
                    )
                } else {
                    LazyColumn(modifier = Modifier.heightIn(max = 360.dp)) {
                        items(pois) { poi ->
                            Column(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(vertical = 8.dp),
                            ) {
                                Text(poi.name, style = MaterialTheme.typography.bodyLarge)
                                Text(
                                    text = "${poi.category} · ${poi.island}",
                                    style = MaterialTheme.typography.labelSmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                            }
                        }
                    }
                }
                Spacer(Modifier.height(8.dp))
                HorizontalDivider()
                Spacer(Modifier.height(4.dp))
                TextButton(onClick = onManual, modifier = Modifier.testTag("btn_manual_coord")) {
                    Text("Masukkan koordinat manual")
                }
            }
        },
        confirmButton = {},
        dismissButton = {
            TextButton(onClick = onDismiss) { Text("Tutup") }
        },
    )
}

@Composable
private fun ManualCoordinateDialog(
    title: String,
    onConfirm: (Double, Double) -> Unit,
    onDismiss: () -> Unit,
) {
    var lat by remember { mutableStateOf("") }
    var lng by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = {
            Column {
                Text(
                    text = "Gunakan koordinat di luar Talaud untuk menguji penolakan geofence.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(12.dp))
                OutlinedTextField(
                    value = lat,
                    onValueChange = { lat = it },
                    label = { Text("Latitude") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("field_lat"),
                )
                Spacer(Modifier.height(8.dp))
                OutlinedTextField(
                    value = lng,
                    onValueChange = { lng = it },
                    label = { Text("Longitude") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("field_lng"),
                )
            }
        },
        confirmButton = {
            TextButton(
                onClick = {
                    val latValue = lat.replace(',', '.').toDoubleOrNull()
                    val lngValue = lng.replace(',', '.').toDoubleOrNull()
                    if (latValue != null && lngValue != null) onConfirm(latValue, lngValue)
                },
                modifier = Modifier.testTag("btn_manual_confirm"),
            ) {
                Text("Gunakan")
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) { Text("Batal") }
        },
    )
}

// Dialog penilaian penumpang atas perjalanan yang baru selesai (1–5 bintang).
@Composable
private fun RatingDialog(
    trip: Trip,
    submitting: Boolean,
    onDismiss: () -> Unit,
    onSubmit: (Int, String) -> Unit,
) {
    var score by remember { mutableStateOf(5) }
    var comment by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = { if (!submitting) onDismiss() },
        title = { Text("Nilai perjalanan") },
        text = {
            Column {
                Text(
                    text = "Bagaimana perjalanan Anda bersama ${trip.driverName.ifBlank { "driver" }}?",
                    style = MaterialTheme.typography.bodyMedium,
                )
                Spacer(Modifier.height(12.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    (1..5).forEach { star ->
                        IconButton(
                            onClick = { score = star },
                            enabled = !submitting,
                            modifier = Modifier.testTag("btn_star_$star"),
                        ) {
                            Icon(
                                imageVector = Icons.Filled.Star,
                                contentDescription = "$star bintang",
                                tint = if (star <= score) RatingStarColor else MaterialTheme.colorScheme.outline,
                            )
                        }
                    }
                }
                Spacer(Modifier.height(8.dp))
                OutlinedTextField(
                    value = comment,
                    onValueChange = { comment = it },
                    label = { Text("Komentar (opsional)") },
                    enabled = !submitting,
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("field_rating_comment"),
                )
            }
        },
        confirmButton = {
            TextButton(
                onClick = { onSubmit(score, comment) },
                enabled = !submitting,
                modifier = Modifier.testTag("btn_submit_rating"),
            ) {
                Text(if (submitting) "Menyimpan…" else "Kirim")
            }
        },
        dismissButton = {
            TextButton(
                onClick = onDismiss,
                enabled = !submitting,
                modifier = Modifier.testTag("btn_skip_rating"),
            ) {
                Text("Nanti")
            }
        },
    )
}
