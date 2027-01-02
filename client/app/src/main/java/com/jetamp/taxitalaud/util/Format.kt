package com.jetamp.taxitalaud.util

import java.text.NumberFormat
import java.util.Locale

// Pemformat angka & waktu berbahasa Indonesia (zona WITA).
object Format {

    private val id = Locale("id", "ID")

    fun rupiah(value: Long): String {
        val nf = NumberFormat.getNumberInstance(id)
        nf.maximumFractionDigits = 0
        return "Rp " + nf.format(value)
    }

    fun km(value: Double): String = String.format(id, "%.1f km", value)

    fun minutes(value: Double): String = String.format(id, "%.0f menit", value)

    // Mengubah status trip menjadi label berbahasa Indonesia.
    fun tripStatus(status: String): String = when (status) {
        "REQUESTED" -> "Mencari driver"
        "DRIVER_ASSIGNED" -> "Driver ditugaskan"
        "DRIVER_ARRIVING" -> "Driver menuju lokasi"
        "IN_PROGRESS" -> "Dalam perjalanan"
        "COMPLETED" -> "Selesai"
        "CANCELLED" -> "Dibatalkan"
        else -> status
    }

    fun driverStatus(status: String?): String = when (status) {
        "PENDING" -> "Menunggu verifikasi"
        "APPROVED" -> "Terverifikasi"
        "REJECTED" -> "Ditolak"
        "SUSPENDED" -> "Ditangguhkan"
        null, "" -> "Belum terdaftar"
        else -> status
    }

    fun vehicleType(type: String): String = when (type) {
        "TAXI" -> "Taksi"
        "OJEK" -> "Ojek"
        "TAKSI_XL" -> "Taksi XL"
        "TAKSI_LAUT" -> "Taksi Laut"
        "CHARTER_LAUT" -> "Charter Kapal"
        "GO_KIRIM" -> "GoKirim"
        else -> type
    }

    fun paymentMethod(method: String): String = when (method) {
        "CASH" -> "Tunai"
        "MIDTRANS" -> "Midtrans"
        "WALLET" -> "Saldo Dompet"
        else -> method
    }

    // Mengubah status pembayaran menjadi label berbahasa Indonesia.
    fun paymentStatus(status: String): String = when (status.uppercase()) {
        "PAID", "SETTLED", "SUCCESS", "CAPTURE", "SETTLEMENT" -> "Lunas"
        "FAILED", "DENY", "CANCEL", "CANCELLED", "EXPIRE", "EXPIRED" -> "Gagal"
        "PENDING", "UNPAID", "" -> "Menunggu pembayaran"
        else -> status
    }

    // Mengubah status top-up saldo dompet menjadi label berbahasa Indonesia.
    fun topUpStatus(status: String): String = when (status.uppercase()) {
        "PAID", "SETTLED", "SUCCESS", "CAPTURE", "SETTLEMENT" -> "Berhasil"
        "FAILED", "DENY", "CANCEL", "CANCELLED", "EXPIRE", "EXPIRED" -> "Gagal"
        "PENDING", "UNPAID", "" -> "Menunggu pembayaran"
        else -> status
    }
}
