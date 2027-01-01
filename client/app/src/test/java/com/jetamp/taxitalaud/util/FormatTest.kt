package com.jetamp.taxitalaud.util

import org.junit.Assert.assertEquals
import org.junit.Test

// Pemformatan angka & label berbahasa Indonesia.
class FormatTest {

    @Test
    fun `rupiah memakai pemisah ribuan titik`() {
        assertEquals("Rp 25.000", Format.rupiah(25_000))
    }

    @Test
    fun `jarak memakai koma sebagai pemisah desimal`() {
        assertEquals("7,5 km", Format.km(7.5))
    }

    @Test
    fun `durasi dibulatkan ke menit`() {
        assertEquals("15 menit", Format.minutes(15.4))
    }

    @Test
    fun `status trip diterjemahkan ke bahasa indonesia`() {
        assertEquals("Mencari driver", Format.tripStatus("REQUESTED"))
        assertEquals("Dalam perjalanan", Format.tripStatus("IN_PROGRESS"))
        assertEquals("Selesai", Format.tripStatus("COMPLETED"))
        assertEquals("Dibatalkan", Format.tripStatus("CANCELLED"))
    }

    @Test
    fun `jenis kendaraan diterjemahkan`() {
        assertEquals("Taksi", Format.vehicleType("TAXI"))
        assertEquals("Ojek", Format.vehicleType("OJEK"))
    }

    @Test
    fun `metode pembayaran diterjemahkan`() {
        assertEquals("Tunai", Format.paymentMethod("CASH"))
        assertEquals("Midtrans", Format.paymentMethod("MIDTRANS"))
    }

    @Test
    fun `status driver kosong berarti belum terdaftar`() {
        assertEquals("Belum terdaftar", Format.driverStatus(null))
        assertEquals("Belum terdaftar", Format.driverStatus(""))
        assertEquals("Terverifikasi", Format.driverStatus("APPROVED"))
    }
}
