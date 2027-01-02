package com.jetamp.taxitalaud.di

import android.content.Context
import com.jetamp.taxitalaud.BuildConfig
import com.jetamp.taxitalaud.data.local.TokenStore
import com.jetamp.taxitalaud.data.remote.ApiClient
import com.jetamp.taxitalaud.data.remote.TalaudApi
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.platform.LocationProvider
import com.jetamp.taxitalaud.push.DeviceRegistrar
import com.jetamp.taxitalaud.realtime.RealtimeClient
import kotlinx.serialization.json.Json

// Wadah dependensi aplikasi (DI manual, tanpa pustaka pihak ketiga).
class AppContainer(context: Context) {

    val json: Json = Json {
        ignoreUnknownKeys = true
        explicitNulls = false
        coerceInputValues = true
        isLenient = true
    }

    val tokenStore: TokenStore = TokenStore(context)

    val api: TalaudApi = ApiClient.create(
        baseUrl = BuildConfig.API_BASE_URL,
        tokenProvider = { tokenStore.accessToken() },
        json = json,
    )

    val repository: TalaudRepository = TalaudRepository(api, json)

    val realtime: RealtimeClient = RealtimeClient(BuildConfig.API_BASE_URL, json)

    // Pendaftaran token FCM perangkat ke backend (untuk notifikasi push).
    val deviceRegistrar: DeviceRegistrar = DeviceRegistrar(repository, tokenStore)

    val location: LocationProvider = LocationProvider(context)
}

// Penampung global yang diinisialisasi oleh Application, dipakai ViewModel.
object AppGraph {
    lateinit var container: AppContainer
}
