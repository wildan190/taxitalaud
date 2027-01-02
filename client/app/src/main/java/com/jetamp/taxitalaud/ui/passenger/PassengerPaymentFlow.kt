package com.jetamp.taxitalaud.ui.passenger

import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.PaymentIntentResponse
import com.jetamp.taxitalaud.data.model.isPaid
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

// Alur pembayaran Midtrans untuk penumpang. Kanal dipilih lebih dulu (QRIS/
// Mandiri/BRI/Permata/CIMB/BNI/DANA); kanal Core API menampilkan instruksi
// VA/bill/QR langsung di aplikasi, sedangkan DANA dibuka lewat Snap di peramban.

// Meminta intent pembayaran Midtrans untuk perjalanan aktif pada kanal terpilih.
// Hanya dipakai saat metode MIDTRANS; alur CASH tidak memanggil Midtrans.
internal fun PassengerViewModel.payWithMidtrans(channel: String) {
    val trip = uiState.value.activeTrip ?: return
    viewModelScope.launch {
        uiState.update { it.copy(paymentInProgress = true, error = null, info = null) }
        runCatching { repo.paymentIntent(trip.id, channel) }
            .onSuccess { intent ->
                val charge = intent.toChargeInfo(trip.fareIdr)
                if (charge != null) {
                    // Kanal Core API: tampilkan nomor VA/bill/QR di aplikasi.
                    uiState.update {
                        it.copy(paymentInProgress = false, paymentCharge = charge, awaitingPaymentReturn = true)
                    }
                } else if (intent.redirectUrl.isNotBlank()) {
                    // Kanal Snap (DANA): buka halaman pembayaran di peramban.
                    uiState.update {
                        it.copy(paymentInProgress = false, paymentRedirectUrl = intent.redirectUrl)
                    }
                } else {
                    uiState.update {
                        it.copy(
                            paymentInProgress = false,
                            error = "Halaman pembayaran tidak tersedia saat ini.",
                        )
                    }
                }
            }
            .onFailure { throwable ->
                uiState.update { it.copy(paymentInProgress = false) }
                fail(throwable)
            }
    }
}

// Menutup panel instruksi pembayaran trip (mis. penumpang memilih ganti kanal).
internal fun PassengerViewModel.dismissPaymentCharge() {
    uiState.update { it.copy(paymentCharge = null, awaitingPaymentReturn = false) }
}

// Dipanggil UI setelah mencoba membuka halaman pembayaran.
// `opened` menandai apakah peramban berhasil dibuka.
internal fun PassengerViewModel.onPaymentRedirectHandled(opened: Boolean) {
    uiState.update {
        it.copy(
            paymentRedirectUrl = null,
            awaitingPaymentReturn = it.awaitingPaymentReturn || opened,
            error = if (opened) it.error else "Tidak ada aplikasi yang bisa membuka halaman pembayaran.",
        )
    }
}

// Menyegarkan status trip aktif setelah pengguna kembali dari halaman pembayaran
// (mis. menunggu/lunas/gagal) memakai endpoint detail trip yang sudah ada.
internal fun PassengerViewModel.refreshActiveTripOnReturn() {
    if (!uiState.value.awaitingPaymentReturn) return
    val trip = uiState.value.activeTrip
    uiState.update { it.copy(awaitingPaymentReturn = false) }
    if (trip == null) return
    viewModelScope.launch {
        runCatching { repo.trip(trip.id) }
            .onSuccess { response -> applyTripUpdate(response.trip) }
        // Kegagalan menyegarkan status tidak fatal; realtime tetap memperbarui.
    }
}

// Memeriksa status pembayaran trip aktif selama panel instruksi terbuka. Bila
// sudah lunas, panel ditutup dan trip diperbarui. Dipanggil berkala oleh UI.
internal fun PassengerViewModel.pollActiveTripPayment() {
    val trip = uiState.value.activeTrip ?: return
    viewModelScope.launch {
        runCatching { repo.trip(trip.id) }
            .onSuccess { response ->
                val updated = response.trip
                applyTripUpdate(updated)
                if (updated.isPaid) {
                    uiState.update {
                        it.copy(paymentCharge = null, awaitingPaymentReturn = false, info = "Pembayaran berhasil.")
                    }
                }
            }
        // Kegagalan sesaat tidak fatal; percobaan berikutnya akan mencoba lagi.
    }
}

// Mengubah respons intent menjadi instruksi pembayaran bila kanal memakai Core
// API (membawa nomor VA/bill atau tautan QR). DANA (Snap) tidak membawa detail
// ini sehingga dikembalikan null dan ditangani lewat redirect_url.
private fun PaymentIntentResponse.toChargeInfo(amount: Long): PaymentChargeInfo? {
    val hasDetail = number.isNotBlank() || billerCode.isNotBlank() || qrUrl.isNotBlank()
    if (!hasDetail) return null
    return PaymentChargeInfo(
        channel = channel,
        number = number,
        billerCode = billerCode,
        qrUrl = qrUrl,
        expiresAt = expiresAt,
        amountIdr = amount,
    )
}
