package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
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
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.TalaudTopBar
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
                    PassengerActiveTripCard(
                        trip = activeTrip,
                        route = state.route,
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

            item { PassengerHistoryCard(history = state.history) }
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
