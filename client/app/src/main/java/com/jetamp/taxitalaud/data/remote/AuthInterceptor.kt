package com.jetamp.taxitalaud.data.remote

import okhttp3.Interceptor
import okhttp3.Response

// Menyisipkan `Authorization: Bearer <token>` pada setiap permintaan yang
// memerlukan autentikasi. Endpoint publik (login, OTP, refresh, geofence)
// dibiarkan tanpa header.
class AuthInterceptor(private val tokenProvider: () -> String?) : Interceptor {

    override fun intercept(chain: Interceptor.Chain): Response {
        val request = chain.request()
        val path = request.url.encodedPath
        val isPublic = path.endsWith("/auth/login") ||
            path.contains("/auth/otp") ||
            path.endsWith("/auth/refresh") ||
            path.endsWith("/geofence/talaud")

        val token = tokenProvider()
        val outgoing = if (!isPublic && !token.isNullOrBlank()) {
            request.newBuilder().header("Authorization", "Bearer $token").build()
        } else {
            request
        }
        return chain.proceed(outgoing)
    }
}
