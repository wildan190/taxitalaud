package com.jetamp.taxitalaud.data.remote

import com.jetamp.taxitalaud.data.local.TokenStore
import com.jetamp.taxitalaud.data.local.toSession
import com.jetamp.taxitalaud.data.model.AuthSession
import com.jetamp.taxitalaud.data.model.RefreshBody
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody

// Memperbarui access token memakai refresh token yang tersimpan di perangkat.
//
// Access token hanya berlaku 30 menit (ACCESS_TOKEN_TTL di backend), sedangkan
// refresh token berlaku 30 hari. Tanpa pembaruan ini setiap sesi mati tiap 30
// menit dan pengguna dipaksa masuk ulang. Pemanggilan berlangsung sinkron karena
// dijalankan dari OkHttp Authenticator (thread jaringan), bukan koroutine.
class TokenRefresher(
    baseUrl: String,
    private val tokenStore: TokenStore,
    private val json: Json,
    private val client: OkHttpClient,
    // Dipanggil setelah token tersimpan (mis. agar WebSocket tersambung ulang
    // memakai token baru).
    private val onRefreshed: (String) -> Unit = {},
) {

    private val lock = Any()
    private val refreshUrl = baseUrl.trimEnd('/') + "/api/v1/auth/refresh"

    // Mengembalikan access token yang berlaku untuk menggantikan token yang
    // gagal (usedToken). Bila proses lain sudah memperbarui token lebih dulu,
    // token itu langsung dipakai tanpa memanggil server lagi.
    fun refresh(usedToken: String?): String? = synchronized(lock) {
        val current = tokenStore.current()
        val access = current?.accessToken
        if (!access.isNullOrBlank() && access != usedToken) return access

        val refreshToken = current?.refreshToken.orEmpty()
        if (refreshToken.isBlank()) {
            // Tidak ada refresh token yang bisa dipakai -> paksa masuk ulang.
            tokenStore.clear()
            return null
        }

        val session = requestRefresh(refreshToken) ?: return null
        val refreshed = session.tokens.accessToken
        if (refreshed.isBlank()) return null
        tokenStore.save(session.toSession())
        onRefreshed(refreshed)
        return refreshed
    }

    private fun requestRefresh(refreshToken: String): AuthSession? {
        val payload = json.encodeToString(RefreshBody.serializer(), RefreshBody(refreshToken))
        val request = Request.Builder()
            .url(refreshUrl)
            .post(payload.toRequestBody(JSON_MEDIA_TYPE))
            .build()

        val response = runCatching { client.newCall(request).execute() }.getOrNull() ?: return null
        response.use { res ->
            if (res.isSuccessful) {
                val body = res.body?.string().orEmpty()
                return runCatching { json.decodeFromString(AuthSession.serializer(), body) }.getOrNull()
            }
            // Refresh token ditolak (kedaluwarsa/dicabut) -> bersihkan sesi agar
            // pengguna diarahkan ke layar masuk. Galat server sementara tidak
            // menghapus sesi supaya tidak memaksa login ulang tanpa alasan.
            if (res.code == 400 || res.code == 401 || res.code == 403) tokenStore.clear()
            return null
        }
    }
}
