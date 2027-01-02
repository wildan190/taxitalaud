package com.jetamp.taxitalaud.data.remote

import kotlinx.serialization.json.Json
import okhttp3.Authenticator
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory
import java.util.concurrent.TimeUnit

// Pabrik Retrofit + OkHttp untuk API Taxi Talaud.
// Timeout longgar agar koneksi antar-pulau yang lambat/putus-nyambung tetap toleran.
object ApiClient {

    // Klien OkHttp dasar tanpa authenticator. Dipakai bersama oleh API dan
    // pemanggil `/auth/refresh` supaya proses pembaruan token tidak memicu
    // percobaan pembaruan berulang.
    fun baseClient(): OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(20, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .callTimeout(45, TimeUnit.SECONDS)
        .build()

    fun create(
        baseUrl: String,
        tokenProvider: () -> String?,
        json: Json,
        authenticator: Authenticator? = null,
    ): TalaudApi {
        val builder = baseClient().newBuilder()
            .addInterceptor(AuthInterceptor(tokenProvider))
        if (authenticator != null) builder.authenticator(authenticator)

        return Retrofit.Builder()
            .baseUrl(baseUrl)
            .client(builder.build())
            .addConverterFactory(json.asConverterFactory(JSON_MEDIA_TYPE))
            .build()
            .create(TalaudApi::class.java)
    }
}
