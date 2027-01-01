package com.jetamp.taxitalaud.data.remote

import com.jetamp.taxitalaud.data.model.ApiError
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import retrofit2.HttpException

// Kesalahan API yang sudah dinormalkan dari bentuk `Error` di openapi.yaml.
class ApiException(
    val code: String,
    override val message: String,
    val status: Int = 0,
) : Exception(message) {

    // Koordinat di luar wilayah Kabupaten Kepulauan Talaud.
    val isGeofence: Boolean get() = code == OUTSIDE_GEOFENCE

    // Gagal menjangkau server (koneksi antar-pulau putus).
    val isNetwork: Boolean get() = code == NETWORK

    companion object {
        const val OUTSIDE_GEOFENCE = "OUTSIDE_TALAUD_GEOFENCE"
        const val NETWORK = "NETWORK_ERROR"
    }
}

// Menerjemahkan HttpException menjadi ApiException dengan pesan berbahasa Indonesia.
internal fun HttpException.toApiException(json: Json): ApiException {
    val status = code()
    val raw = runCatching { response()?.errorBody()?.string() }.getOrNull()
    val parsed = runCatching { raw?.let { json.decodeFromString(ApiError.serializer(), it) } }.getOrNull()

    val errCode = parsed?.code?.takeIf { it.isNotBlank() } ?: "HTTP_$status"
    val message = parsed?.message?.takeIf { it.isNotBlank() } ?: defaultMessage(status)
    return ApiException(errCode, message, status)
}

// Menyusun ApiException dari status + body mentah (dipakai saat refresh token).
internal fun apiExceptionFrom(json: Json, status: Int, rawBody: String?): ApiException {
    val parsed = runCatching { rawBody?.let { json.decodeFromString(ApiError.serializer(), it) } }.getOrNull()
    val code = parsed?.code?.takeIf { it.isNotBlank() } ?: "HTTP_$status"
    val message = parsed?.message?.takeIf { it.isNotBlank() } ?: defaultMessage(status)
    return ApiException(code, message, status)
}

private fun defaultMessage(status: Int): String = when (status) {
    401 -> "Sesi tidak berlaku. Silakan masuk kembali."
    403 -> "Anda tidak berhak melakukan tindakan ini."
    404 -> "Data tidak ditemukan."
    409 -> "Permintaan bentrok dengan data terkini."
    422 -> "Data yang dikirim tidak valid."
    429 -> "Terlalu banyak permintaan. Coba beberapa saat lagi."
    else -> "Terjadi kesalahan pada server ($status)."
}

// MediaType JSON untuk konverter Retrofit.
internal val JSON_MEDIA_TYPE = "application/json".toMediaType()
