package com.jetamp.taxitalaud.ui.passenger

import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

// Alur pembayaran Midtrans untuk penumpang: minta intent, buka halaman bayar,
// lalu segarkan status trip setelah pengguna kembali.

// Meminta intent pembayaran Midtrans untuk perjalanan aktif.
// Hanya dipakai saat metode MIDTRANS; alur CASH tidak memanggil Midtrans.
internal fun PassengerViewModel.payWithMidtrans() {
    val trip = uiState.value.activeTrip ?: return
    viewModelScope.launch {
        uiState.update { it.copy(paymentInProgress = true, error = null, info = null) }
        runCatching { repo.paymentIntent(trip.id) }
            .onSuccess { intent ->
                if (intent.redirectUrl.isBlank()) {
                    uiState.update {
                        it.copy(
                            paymentInProgress = false,
                            error = "Halaman pembayaran tidak tersedia saat ini.",
                        )
                    }
                } else {
                    uiState.update {
                        it.copy(paymentInProgress = false, paymentRedirectUrl = intent.redirectUrl)
                    }
                }
            }
            .onFailure { throwable ->
                uiState.update { it.copy(paymentInProgress = false) }
                fail(throwable)
            }
    }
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
