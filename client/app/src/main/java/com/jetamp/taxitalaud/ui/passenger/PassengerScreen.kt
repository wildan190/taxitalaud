package com.jetamp.taxitalaud.ui.passenger

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Scaffold
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.jetamp.taxitalaud.data.local.Session
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.ui.components.TalaudTopBar
import com.jetamp.taxitalaud.util.openUrlInBrowser

private enum class PickerTarget { PICKUP, DROPOFF }

// Layar utama penumpang. Tab "Beranda" menampilkan tampilan gaya "TAXI TALAUD"
// (header oranye, dompet OrangePay, layanan transportasi, tujuan populer),
// sedangkan tab lain menampilkan Aktivitas/Dompet/Akun. Alur pemesanan lama
// (pilih titik -> estimasi -> pesan -> lacak) dibuka sebagai layar tersendiri
// lewat tombol "Pesan" agar pengalaman memesan tetap utuh.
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
    var selectedTab by remember { mutableStateOf(PassengerTab.HOME) }
    var bookingOpen by remember { mutableStateOf(false) }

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

    // Perjalanan aktif selalu ditampilkan agar pengguna tidak kehilangan
    // pelacakan saat berpindah tab atau masuk kembali ke aplikasi.
    LaunchedEffect(state.activeTrip?.id) {
        if (state.activeTrip != null) bookingOpen = true
    }

    // Setelah pengguna kembali dari halaman pembayaran, segarkan status trip.
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        viewModel.refreshActiveTripOnReturn()
    }

    BackHandler(enabled = bookingOpen) {
        bookingOpen = false
    }

    Scaffold(
        topBar = {
            if (bookingOpen) {
                TalaudTopBar(
                    title = if (state.activeTrip != null) "Perjalanan Aktif" else "Pesan Taksi",
                    session = session,
                    onSwitchRole = onSwitchRole,
                    onLogout = onLogout,
                    connected = state.realtimeConnected,
                    onBack = { bookingOpen = false },
                )
            }
        },
        bottomBar = {
            if (!bookingOpen) {
                PassengerBottomBar(
                    selected = selectedTab,
                    onSelect = { selectedTab = it },
                )
            }
        },
    ) { padding ->
        if (bookingOpen) {
            // Layar pemesanan: kartu pemesanan atau pelacakan perjalanan aktif.
            LazyColumn(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(padding)
                    // Naikkan konten agar field input tidak tertutup keyboard.
                    .imePadding()
                    .padding(horizontal = 16.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp),
                contentPadding = PaddingValues(vertical = 16.dp),
            ) {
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
                            onVoucherCode = viewModel::setVoucherCode,
                            onApplyVoucher = viewModel::applyVoucher,
                            onClearVoucher = viewModel::clearVoucher,
                            onEstimate = viewModel::estimate,
                            onBook = viewModel::book,
                            onRefresh = viewModel::refresh,
                        )
                    }
                }

                item { Spacer(Modifier.height(24.dp)) }
            }
        } else {
            // Konten bertab. Hanya jarak bawah yang dipakai karena tiap header
            // menangani sendiri inset bilah status lewat statusBarsPadding().
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(bottom = padding.calculateBottomPadding()),
            ) {
                when (selectedTab) {
                    PassengerTab.HOME -> PassengerHome(
                        session = session,
                        state = state,
                        onOpenBooking = { bookingOpen = true },
                        onSelectService = { vehicleType ->
                            if (vehicleType != null) viewModel.setVehicleType(vehicleType)
                            bookingOpen = true
                        },
                        onSelectDestination = { poi ->
                            viewModel.selectDropoff(poi)
                            bookingOpen = true
                        },
                        onOpenAccount = { selectedTab = PassengerTab.ACCOUNT },
                        onDismissMessages = viewModel::dismissMessages,
                    )

                    PassengerTab.ACTIVITY -> PassengerActivityTab(history = state.history)

                    PassengerTab.WALLET -> PassengerWalletTab()

                    PassengerTab.ACCOUNT -> PassengerAccountTab(
                        session = session,
                        connected = state.realtimeConnected,
                        onSwitchRole = onSwitchRole,
                        onLogout = onLogout,
                    )
                }
            }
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
