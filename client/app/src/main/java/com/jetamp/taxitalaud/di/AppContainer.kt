package com.jetamp.taxitalaud.di

import android.content.Context
import com.jetamp.taxitalaud.BuildConfig
import com.jetamp.taxitalaud.data.local.TokenStore
import com.jetamp.taxitalaud.data.remote.ApiClient
import com.jetamp.taxitalaud.data.remote.TalaudApi
import com.jetamp.taxitalaud.data.remote.TokenAuthenticator
import com.jetamp.taxitalaud.data.remote.TokenRefresher
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.data.repo.UpdateChecker
import com.jetamp.taxitalaud.platform.LocationProvider
import com.jetamp.taxitalaud.push.DeviceRegistrar
import com.jetamp.taxitalaud.realtime.RealtimeClient
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient

// Wadah dependensi aplikasi (DI manual, tanpa pustaka pihak ketiga).
class AppContainer(context: Context) {

    private val baseUrl: String = BuildConfig.API_BASE_URL

    val json: Json = Json {
        ignoreUnknownKeys = true
        explicitNulls = false
        coerceInputValues = true
        isLenient = true
    }

    val tokenStore: TokenStore = TokenStore(context)

    // Klien OkHttp dasar tanpa authenticator, dipakai bersama oleh API dan
    // pemanggil `/auth/refresh` (lihat TokenRefresher).
    private val httpClient: OkHttpClient = ApiClient.baseClient()

    val realtime: RealtimeClient = RealtimeClient(baseUrl, json)

    // Pembaruan token otomatis memakai refresh token; menyambung ulang WebSocket
    // begitu token baru tersimpan.
    private val tokenRefresher = TokenRefresher(
        baseUrl = baseUrl,
        tokenStore = tokenStore,
        json = json,
        client = httpClient,
        onRefreshed = { realtime.reconnectWithFreshToken() },
    )

    val api: TalaudApi = ApiClient.create(
        baseUrl = baseUrl,
        tokenProvider = { tokenStore.accessToken() },
        json = json,
        authenticator = TokenAuthenticator(tokenRefresher),
    )

    val repository: TalaudRepository = TalaudRepository(api, json)

    // Pendaftaran token FCM perangkat ke backend (untuk notifikasi push).
    val deviceRegistrar: DeviceRegistrar = DeviceRegistrar(repository, tokenStore)

    val location: LocationProvider = LocationProvider(context)

    // Pemeriksa pembaruan aplikasi lewat GitHub Releases (di luar Play Store).
    val updateChecker: UpdateChecker = UpdateChecker(
        repo = BuildConfig.GITHUB_REPO,
        client = httpClient,
        json = json,
    )
}

// Penampung global yang diinisialisasi oleh Application, dipakai ViewModel.
object AppGraph {
    lateinit var container: AppContainer
}
