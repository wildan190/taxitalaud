package com.jetamp.taxitalaud.data.remote

import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory
import java.util.concurrent.TimeUnit

// Pabrik Retrofit + OkHttp untuk API Taxi Talaud.
// Timeout longgar agar koneksi antar-pulau yang lambat/putus-nyambung tetap toleran.
object ApiClient {

    fun create(baseUrl: String, tokenProvider: () -> String?, json: Json): TalaudApi {
        val client = OkHttpClient.Builder()
            .addInterceptor(AuthInterceptor(tokenProvider))
            .connectTimeout(20, TimeUnit.SECONDS)
            .readTimeout(30, TimeUnit.SECONDS)
            .callTimeout(45, TimeUnit.SECONDS)
            .build()

        return Retrofit.Builder()
            .baseUrl(baseUrl)
            .client(client)
            .addConverterFactory(json.asConverterFactory(JSON_MEDIA_TYPE))
            .build()
            .create(TalaudApi::class.java)
    }
}
