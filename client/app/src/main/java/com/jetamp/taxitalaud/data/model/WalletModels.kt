package com.jetamp.taxitalaud.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// DTO dompet OrangePay: saldo, riwayat top-up, dan intent top-up lewat Midtrans.
// Mengikuti kontrak OpenAPI di `api-go/docs/openapi.yaml`.

// Saldo dompet penumpang (dalam Rupiah) beserta saldo poin bonusnya.
@Serializable
data class WalletBalance(
    @SerialName("balance_idr") val balanceIdr: Long = 0,
    // Saldo poin bonus: 10 poin per kelipatan Rp10.000 tiap transaksi. 1 poin = Rp1.
    @SerialName("points_balance") val pointsBalance: Long = 0,
)

// Satu mutasi poin bonus (riwayat). `delta` positif saat bertambah, negatif saat
// dipakai; `balance` adalah saldo berjalan setelah mutasi.
@Serializable
data class PointEntry(
    val id: Long = 0,
    @SerialName("trip_id") val tripId: String = "",
    val delta: Long = 0,
    val reason: String = "",
    val balance: Long = 0,
    @SerialName("created_at") val createdAt: String? = null,
)

// Daftar mutasi poin dengan penomoran halaman.
@Serializable
data class PointPage(
    val items: List<PointEntry> = emptyList(),
    val total: Int = 0,
    val limit: Int = 0,
    val offset: Int = 0,
)

// Permintaan pembuatan intent top-up saldo.
@Serializable
data class TopUpRequest(
    @SerialName("amount_idr") val amountIdr: Long,
)

// Satu catatan top-up saldo dompet.
@Serializable
data class TopUp(
    val id: String = "",
    @SerialName("order_id") val orderId: String = "",
    @SerialName("gross_amount_idr") val grossAmountIdr: Long = 0,
    // Status top-up: PENDING / PAID / FAILED.
    val status: String = "PENDING",
    @SerialName("payment_type") val paymentType: String = "",
    @SerialName("paid_at") val paidAt: String? = null,
    @SerialName("created_at") val createdAt: String? = null,
)

// Daftar top-up saldo dompet dengan penomoran halaman.
@Serializable
data class TopUpPage(
    val items: List<TopUp> = emptyList(),
    val total: Int = 0,
    val limit: Int = 0,
    val offset: Int = 0,
)

// Respons pembuatan intent top-up (Midtrans Snap). `redirect_url` adalah halaman
// pembayaran yang dibuka di peramban; `topup_id` dipakai untuk mengecek statusnya.
@Serializable
data class TopUpIntent(
    val provider: String = "MIDTRANS",
    val token: String = "",
    @SerialName("redirect_url") val redirectUrl: String = "",
    @SerialName("topup_id") val topUpId: String = "",
)
