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
import kotlinx.coroutines.delay

private enum class PickerTarget { PICKUP, DROPOFF }

// Layar utama penumpang. Tab "Beranda" menampilkan tampilan gaya "TAXI TALAUD"
// (header oranye, dompet OrangePay, layanan transportasi, tujuan populer),
// sedangkan tab lain menampilkan Aktivitas/Dompet/Akun. Alur pemesanan lama
// (pilih titik -> estimasi -> pesan -> lacak) dibuka sebagai layar tersendiri
// lewat tombol "Pesan" agar pengalaman memesan tetap utuh.
@Composable
fun PassengerScreen(
    session: Session,
    locationGranted: Boolean,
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
    var topUpOpen by remember { mutableStateOf(false) }
    // Menandai dialog pemilih kanal pembayaran perjalanan sedang dibuka.
    var payChannelOpen by remember { mutableStateOf(false) }
    // Menandai bahwa pemilih tujuan dibuka dari beranda sehingga setelah tujuan
    // dipilih aplikasi langsung membuka layar pemesanan.
    var bookAfterDestination by remember { mutableStateOf(false) }

    // Bersihkan state saat identitas pengguna berubah (mis. logout lalu masuk
    // dengan akun lain) agar pesanan/riwayat akun sebelumnya tidak ikut tampil.
    LaunchedEffect(session.userId) {
        viewModel.bindUser(session.userId)
    }

    // Isi titik jemput default dari GPS perangkat begitu izin lokasi tersedia,
    // selama penumpang belum memilih titik sendiri.
    LaunchedEffect(locationGranted) {
        if (locationGranted) viewModel.applyDeviceLocationIfAvailable()
    }

    // Membuka halaman pembayaran Midtrans saat intent berhasil diminta.
    LaunchedEffect(state.paymentRedirectUrl) {
        val url = state.paymentRedirectUrl ?: return@LaunchedEffect
        val opened = runCatching { openUrlInBrowser(context, url) }.getOrDefault(false)
        viewModel.onPaymentRedirectHandled(opened)
    }

    // Membuka halaman pembayaran top-up saldo lewat mekanisme Snap yang sama.
    LaunchedEffect(state.topUpRedirectUrl) {
        val url = state.topUpRedirectUrl ?: return@LaunchedEffect
        val opened = runCatching { openUrlInBrowser(context, url) }.getOrDefault(false)
        viewModel.onTopUpRedirectHandled(opened)
    }

    // Tutup dialog isi saldo begitu intent top-up dibuat (pembayaran lanjut di
    // panel instruksi VA/bill/QR atau di peramban untuk kanal Snap/DANA).
    LaunchedEffect(state.pendingTopUpId, state.topUpCharge) {
        if (state.pendingTopUpId != null || state.topUpCharge != null) topUpOpen = false
    }

    // Selama panel instruksi pembayaran trip terbuka, periksa statusnya berkala
    // memakai endpoint detail trip (kanal Core API tidak membuka peramban).
    LaunchedEffect(state.paymentCharge) {
        if (state.paymentCharge == null) return@LaunchedEffect
        while (true) {
            delay(5_000)
            viewModel.pollActiveTripPayment()
        }
    }

    // Selama panel instruksi top-up terbuka, periksa statusnya berkala.
    LaunchedEffect(state.topUpCharge) {
        if (state.topUpCharge == null) return@LaunchedEffect
        while (true) {
            delay(5_000)
            viewModel.pollTopUpCharge()
        }
    }

    // Perjalanan aktif selalu ditampilkan agar pengguna tidak kehilangan
    // pelacakan saat berpindah tab atau masuk kembali ke aplikasi.
    LaunchedEffect(state.activeTrip?.id) {
        if (state.activeTrip != null) bookingOpen = true
    }

    // Setelah pengguna kembali dari halaman pembayaran, segarkan status trip
    // dan saldo dompet bila ada top-up yang sedang menunggu penyelesaian.
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        viewModel.refreshActiveTripOnReturn()
        viewModel.refreshWalletOnReturn()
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
                            onPay = { payChannelOpen = true },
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
                            onCargoDescription = viewModel::setCargoDescription,
                            onCargoRecipientName = viewModel::setCargoRecipientName,
                            onCargoRecipientPhone = viewModel::setCargoRecipientPhone,
                            onBoatType = viewModel::setBoatType,
                            onUsePoints = viewModel::toggleUsePoints,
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
                            viewModel.setVehicleType(vehicleType)
                            bookingOpen = true
                        },
                        onSearchDestination = {
                            bookAfterDestination = true
                            pickerTarget = PickerTarget.DROPOFF
                        },
                        onSelectDestination = { poi ->
                            viewModel.selectDropoff(poi)
                            bookingOpen = true
                        },
                        onOpenAccount = { selectedTab = PassengerTab.ACCOUNT },
                        onOpenWallet = { selectedTab = PassengerTab.WALLET },
                        onTopUp = { topUpOpen = true },
                        onDismissMessages = viewModel::dismissMessages,
                    )

                    PassengerTab.ACTIVITY -> PassengerActivityTab(history = state.history)

                    PassengerTab.WALLET -> PassengerWalletTab(
                        balance = state.walletBalance,
                        points = state.pointsBalance,
                        pointsHistory = state.pointsHistory,
                        topUps = state.topUps,
                        onTopUp = { topUpOpen = true },
                    )

                    PassengerTab.ACCOUNT -> PassengerAccountTab(
                        session = session,
                        profile = state.profile,
                        walletBalance = state.walletBalance,
                        connected = state.realtimeConnected,
                        onOpenWallet = { selectedTab = PassengerTab.WALLET },
                        onOpenActivity = { selectedTab = PassengerTab.ACTIVITY },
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
                if (bookAfterDestination && target == PickerTarget.DROPOFF) {
                    bookingOpen = true
                    bookAfterDestination = false
                }
            },
            onPickPlace = { place ->
                val point = GeoPoint(place.lat, place.lng)
                if (target == PickerTarget.PICKUP) {
                    viewModel.setPickup(point, place.displayName)
                } else {
                    viewModel.setDropoff(point, place.displayName)
                }
                pickerTarget = null
                if (bookAfterDestination && target == PickerTarget.DROPOFF) {
                    bookingOpen = true
                    bookAfterDestination = false
                }
            },
            onSearch = viewModel::searchAddress,
            onPickOnMap = {
                mapTarget = target
                pickerTarget = null
            },
            onDismiss = {
                pickerTarget = null
                bookAfterDestination = false
            },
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
                if (bookAfterDestination && !isPickup) {
                    bookingOpen = true
                    bookAfterDestination = false
                }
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

    if (topUpOpen) {
        TopUpDialog(
            balance = state.walletBalance,
            submitting = state.topUpInProgress,
            error = state.error,
            onDismiss = { topUpOpen = false },
            onDismissError = viewModel::dismissMessages,
            onSubmit = viewModel::createTopUp,
        )
    }

    // Pemilih kanal pembayaran perjalanan (muncul langsung tanpa halaman Snap).
    if (payChannelOpen) {
        PaymentChannelPickerDialog(
            title = "Bayar perjalanan",
            enabled = !state.paymentInProgress,
            onPick = { channel ->
                payChannelOpen = false
                viewModel.payWithMidtrans(channel)
            },
            onDismiss = { payChannelOpen = false },
        )
    }

    // Panel instruksi pembayaran perjalanan (nomor VA/bill atau kode QR QRIS).
    state.paymentCharge?.let { charge ->
        PaymentChargeDialog(
            charge = charge,
            onDismiss = viewModel::dismissPaymentCharge,
            onCheckStatus = viewModel::pollActiveTripPayment,
        )
    }

    // Panel instruksi pembayaran top-up saldo.
    state.topUpCharge?.let { charge ->
        PaymentChargeDialog(
            charge = charge,
            onDismiss = viewModel::dismissTopUpCharge,
            onCheckStatus = viewModel::pollTopUpCharge,
        )
    }
}
