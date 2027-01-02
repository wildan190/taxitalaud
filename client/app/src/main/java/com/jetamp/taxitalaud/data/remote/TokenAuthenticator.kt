package com.jetamp.taxitalaud.data.remote

import okhttp3.Authenticator
import okhttp3.Request
import okhttp3.Response
import okhttp3.Route

// Menangani respons 401 pada API: memperbarui access token lalu mengulang
// permintaan yang gagal sekali saja. Bila pembaruan gagal, null dikembalikan
// supaya galat 401 diteruskan ke lapisan UI (mis. memaksa masuk ulang).
class TokenAuthenticator(private val refresher: TokenRefresher) : Authenticator {

    override fun authenticate(route: Route?, response: Response): Request? {
        val path = response.request.url.encodedPath
        // Endpoint autentikasi tidak ikut diperbarui agar tidak terjadi
        // percobaan pembaruan yang berulang tanpa henti.
        if (path.endsWith("/auth/refresh") ||
            path.endsWith("/auth/login") ||
            path.contains("/auth/otp")
        ) {
            return null
        }
        // Batasi satu kali percobaan ulang per permintaan.
        if (attempts(response) > 1) return null

        val used = response.request.header("Authorization")
            ?.removePrefix("Bearer ")
            ?.trim()
        val fresh = refresher.refresh(used) ?: return null
        return response.request.newBuilder()
            .header("Authorization", "Bearer $fresh")
            .build()
    }

    // Menghitung berapa kali permintaan ini sudah diulang (ditelusuri lewat
    // rantai respons sebelumnya).
    private fun attempts(response: Response): Int {
        var count = 1
        var prior = response.priorResponse
        while (prior != null) {
            count++
            prior = prior.priorResponse
        }
        return count
    }
}
