package com.jetamp.taxitalaud.ui.passenger

import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.TopUp
import com.jetamp.taxitalaud.data.model.TopUpIntent
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

// Alur dompet OrangePay penumpang: memuat saldo & riwayat top-up, lalu mengisi
// saldo lewat Midtrans. Kanal dipilih lebih dulu (QRIS/Mandiri/BRI/Permata/
// CIMB/BNI/DANA); kanal Core API menampilkan instruksi VA/bill/QR di aplikasi,
// sedangkan DANA dibuka lewat Snap di peramban.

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

// Membuat intent top-up saldo pada kanal Midtrans terpilih. Kanal Core API
// langsung menampilkan instruksi pembayaran; DANA menyiapkan URL Snap.
internal fun PassengerViewModel.createTopUp(amountIdr: Long, channel: String) {
    if (amountIdr <= 0) {
        uiState.update { it.copy(error = "Masukkan nominal top-up yang valid.") }
        return
    }
    viewModelScope.launch {
        uiState.update { it.copy(topUpInProgress = true, error = null, info = null) }
        runCatching { repo.createTopUp(amountIdr, channel) }
            .onSuccess { intent ->
                val topUpId = intent.topUpId.takeIf { id -> id.isNotBlank() }
                val charge = intent.toChargeInfo()?.copy(amountIdr = amountIdr)
                if (charge != null) {
                    // Kanal Core API: tampilkan instruksi VA/bill/QR di aplikasi.
                    uiState.update {
                        it.copy(topUpInProgress = false, topUpCharge = charge, pendingTopUpId = topUpId)
                    }
                } else if (intent.redirectUrl.isNotBlank()) {
                    // Kanal Snap (DANA): buka halaman pembayaran di peramban.
                    uiState.update {
                        it.copy(
                            topUpInProgress = false,
                            topUpRedirectUrl = intent.redirectUrl,
                            pendingTopUpId = topUpId,
                        )
                    }
                } else {
                    uiState.update {
                        it.copy(
                            topUpInProgress = false,
                            error = "Halaman pembayaran tidak tersedia saat ini.",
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

// Menutup panel instruksi pembayaran top-up (mis. penumpang memilih ganti kanal).
internal fun PassengerViewModel.dismissTopUpCharge() {
    uiState.update { it.copy(topUpCharge = null, pendingTopUpId = null) }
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

// Memeriksa status top-up selama panel instruksi terbuka. Bila sudah lunas,
// panel ditutup, saldo disegarkan, dan riwayat diperbarui. Dipanggil berkala UI.
internal fun PassengerViewModel.pollTopUpCharge() {
    if (uiState.value.topUpCharge == null) return
    val topUpId = uiState.value.pendingTopUpId ?: return
    viewModelScope.launch {
        runCatching { repo.topUp(topUpId) }
            .onSuccess { topUp ->
                val paid = topUp.status.uppercase() == "PAID"
                uiState.update {
                    it.copy(
                        topUps = mergeTopUp(it.topUps, topUp),
                        topUpCharge = if (paid) null else it.topUpCharge,
                        pendingTopUpId = if (paid) null else it.pendingTopUpId,
                        info = if (paid) "Top-up berhasil. Saldo diperbarui." else it.info,
                    )
                }
                if (paid) refreshWalletBalance()
            }
        // Kegagalan sesaat tidak fatal; percobaan berikutnya akan mencoba lagi.
    }
}

// Menaruh top-up terbaru di depan riwayat tanpa duplikasi.
internal fun mergeTopUp(topUps: List<TopUp>, topUp: TopUp): List<TopUp> {
    val without = topUps.filterNot { it.id == topUp.id }
    return listOf(topUp) + without
}

// Mengubah respons intent top-up menjadi instruksi pembayaran bila kanal memakai
// Core API (membawa nomor VA/bill atau tautan QR). DANA (Snap) dikembalikan null.
private fun TopUpIntent.toChargeInfo(): PaymentChargeInfo? {
    val hasDetail = number.isNotBlank() || billerCode.isNotBlank() || qrUrl.isNotBlank()
    if (!hasDetail) return null
    return PaymentChargeInfo(
        channel = channel,
        number = number,
        billerCode = billerCode,
        qrUrl = qrUrl,
        expiresAt = expiresAt,
        amountIdr = 0,
    )
}
