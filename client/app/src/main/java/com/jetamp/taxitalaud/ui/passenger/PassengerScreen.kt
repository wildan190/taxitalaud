package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Campaign
import androidx.compose.material.icons.filled.Person
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.jetamp.taxitalaud.data.local.Session
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.components.ScreenHeader
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.TalaudTopBar
import com.jetamp.taxitalaud.ui.components.shortName
import com.jetamp.taxitalaud.ui.components.timeGreeting
import com.jetamp.taxitalaud.util.openUrlInBrowser

private enum class PickerTarget { PICKUP, DROPOFF }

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
    var mapTarget by remember { mutableStateOf<PickerTarget?>(null) }

    // Bersihkan state saat identitas pengguna berubah (mis. logout lalu masuk
    // dengan akun lain) agar pesanan/riwayat akun sebelumnya tidak ikut tampil.
    LaunchedEffect(session.userId) {
        viewModel.bindUser(session.userId)
    }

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
                // Beri jarak dari bilah atas agar konten tidak terasa menempel.
                .padding(top = 16.dp)
                // Naikkan konten agar field input tidak tertutup keyboard.
                .imePadding()
                .padding(horizontal = 16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            item {
                ScreenHeader(
                    title = "${timeGreeting()}, ${shortName(session.fullName)}",
                    subtitle = if (state.activeTrip != null) {
                        "Perjalanan Anda sedang berlangsung"
                    } else {
                        "Pesan taksi atau ojek Anda sekarang"
                    },
                    icon = Icons.Filled.Person,
                )
            }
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
                    PassengerActiveTripCard(
                        trip = activeTrip,
                        route = state.route,
                        driverPoint = state.driverPoint,
                        pickupRoute = state.pickupRoute,
                        paying = state.paymentInProgress,
                        onPay = viewModel::payWithMidtrans,
                        onCancel = { viewModel.cancelActiveTrip() },
                    )
                }
            } else {
                item {
                    PassengerBookingCard(
                        state = state,
                        onPickPickup = { pickerTarget = PickerTarget.PICKUP },
                        onPickDropoff = { pickerTarget = PickerTarget.DROPOFF },
                        onDropoffDetail = viewModel::setDropoffDetail,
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
                    SectionCard(
                        title = "Pengumuman",
                        subtitle = "Informasi terbaru seputar layanan",
                        icon = Icons.Filled.Campaign,
                    ) {
                        val shown = state.announcements.take(3)
                        shown.forEachIndexed { index, announcement ->
                            if (index > 0) {
                                androidx.compose.material3.HorizontalDivider(
                                    modifier = Modifier.padding(vertical = 10.dp),
                                    color = MaterialTheme.colorScheme.outlineVariant,
                                )
                            }
                            Text(
                                text = announcement.title,
                                style = MaterialTheme.typography.bodyMedium,
                                fontWeight = FontWeight.SemiBold,
                            )
                            Spacer(Modifier.height(2.dp))
                            Text(
                                text = announcement.body,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                }
            }

            item { PassengerHistoryCard(history = state.history) }
            item { Spacer(Modifier.height(24.dp)) }
        }
    }

    pickerTarget?.let { target ->
        val isDropoff = target == PickerTarget.DROPOFF
        PoiPickerScreen(
            isDropoff = isDropoff,
            originLabel = if (isDropoff) state.pickupLabel else state.dropoffLabel,
            pois = state.pois,
            onPickPoi = { poi ->
                if (target == PickerTarget.PICKUP) viewModel.selectPickup(poi) else viewModel.selectDropoff(poi)
                pickerTarget = null
            },
            onPickPlace = { place ->
                val point = GeoPoint(place.lat, place.lng)
                if (target == PickerTarget.PICKUP) {
                    viewModel.setPickup(point, place.displayName)
                } else {
                    viewModel.setDropoff(point, place.displayName)
                }
                pickerTarget = null
            },
            onSearch = viewModel::searchAddress,
            onPickOnMap = {
                mapTarget = target
                pickerTarget = null
            },
            onDismiss = { pickerTarget = null },
        )
    }

    mapTarget?.let { target ->
        val isPickup = target == PickerTarget.PICKUP
        MapPinPickerScreen(
            title = if (isPickup) "Pilih titik jemput" else "Pilih titik tujuan",
            confirmLabel = if (isPickup) "Jemput di sini" else "Pilih titik ini",
            initial = if (isPickup) state.pickup else state.dropoff,
            initialAddress = if (isPickup) state.pickupLabel else state.dropoffLabel,
            onBack = { mapTarget = null },
            onSearch = viewModel::searchAddress,
            onReverse = viewModel::reverseAddress,
            onConfirm = { point, address ->
                if (isPickup) viewModel.setPickup(point, address) else viewModel.setDropoff(point, address)
                mapTarget = null
            },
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
