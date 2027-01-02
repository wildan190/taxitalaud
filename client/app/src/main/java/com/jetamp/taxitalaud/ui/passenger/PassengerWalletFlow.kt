package com.jetamp.taxitalaud.ui.passenger

import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.TopUp
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

// Alur dompet OrangePay penumpang: memuat saldo & riwayat top-up, lalu mengisi
// saldo lewat Midtrans Snap (minta intent, buka halaman bayar, segarkan saldo).

// Memuat saldo dompet serta riwayat top-up terbaru. Kegagalan muat saldo tidak
// ditampilkan sebagai galat global agar tidak mengganggu alur pemesanan.
internal fun PassengerViewModel.loadWallet() {
    viewModelScope.launch {
        uiState.update { it.copy(walletLoading = true) }
        runCatching { repo.wallet() to repo.topUps() }
            .onSuccess { (balance, page) ->
                uiState.update {
                    it.copy(
                        walletLoading = false,
                        walletBalance = balance.balanceIdr,
                        pointsBalance = balance.pointsBalance,
                        topUps = page.items,
                    )
                }
            }
            .onFailure { uiState.update { it.copy(walletLoading = false) } }
        // Riwayat mutasi poin dimuat terpisah; kegagalannya tidak menggagalkan saldo.
        runCatching { repo.points() }
            .onSuccess { page -> uiState.update { it.copy(pointsHistory = page.items) } }
    }
}

// Memuat ulang saldo dompet saja (mis. setelah top-up berhasil).
internal fun PassengerViewModel.refreshWalletBalance() {
    viewModelScope.launch {
        runCatching { repo.wallet() }
            .onSuccess { balance ->
                uiState.update { it.copy(walletBalance = balance.balanceIdr, pointsBalance = balance.pointsBalance) }
            }
        // Kegagalan menyegarkan saldo tidak fatal; saldo lama tetap ditampilkan.
    }
}

// Membuat intent top-up saldo, lalu menyiapkan URL pembayaran Midtrans Snap.
internal fun PassengerViewModel.createTopUp(amountIdr: Long) {
    if (amountIdr <= 0) {
        uiState.update { it.copy(error = "Masukkan nominal top-up yang valid.") }
        return
    }
    viewModelScope.launch {
        uiState.update { it.copy(topUpInProgress = true, error = null, info = null) }
        runCatching { repo.createTopUp(amountIdr) }
            .onSuccess { intent ->
                if (intent.redirectUrl.isBlank()) {
                    uiState.update {
                        it.copy(
                            topUpInProgress = false,
                            error = "Halaman pembayaran tidak tersedia saat ini.",
                        )
                    }
                } else {
                    uiState.update {
                        it.copy(
                            topUpInProgress = false,
                            topUpRedirectUrl = intent.redirectUrl,
                            pendingTopUpId = intent.topUpId.takeIf { id -> id.isNotBlank() },
                        )
                    }
                }
            }
            .onFailure { throwable ->
                uiState.update { it.copy(topUpInProgress = false) }
                fail(throwable)
            }
    }
}

// Dipanggil UI setelah mencoba membuka halaman pembayaran top-up.
// `opened` menandai apakah peramban berhasil dibuka.
internal fun PassengerViewModel.onTopUpRedirectHandled(opened: Boolean) {
    uiState.update {
        it.copy(
            topUpRedirectUrl = null,
            error = if (opened) it.error else "Tidak ada aplikasi yang bisa membuka halaman pembayaran.",
        )
    }
}

// Menyegarkan saldo & riwayat setelah pengguna kembali dari halaman top-up.
// Status top-up dicek lewat endpoint detail; bila lunas, saldo ikut disegarkan.
internal fun PassengerViewModel.refreshWalletOnReturn() {
    val topUpId = uiState.value.pendingTopUpId ?: return
    uiState.update { it.copy(pendingTopUpId = null) }
    viewModelScope.launch {
        runCatching { repo.topUp(topUpId) }
            .onSuccess { topUp ->
                val paid = topUp.status.uppercase() == "PAID"
                uiState.update {
                    it.copy(
                        topUps = mergeTopUp(it.topUps, topUp),
                        info = if (paid) "Top-up berhasil. Saldo diperbarui." else it.info,
                    )
                }
                if (paid) refreshWalletBalance()
            }
        // Kegagalan cek status tidak fatal; saldo disegarkan agar tetap mutakhir.
        refreshWalletBalance()
    }
}

// Menaruh top-up terbaru di depan riwayat tanpa duplikasi.
internal fun mergeTopUp(topUps: List<TopUp>, topUp: TopUp): List<TopUp> {
    val without = topUps.filterNot { it.id == topUp.id }
    return listOf(topUp) + without
}
