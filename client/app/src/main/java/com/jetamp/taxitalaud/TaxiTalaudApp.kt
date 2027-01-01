package com.jetamp.taxitalaud

import android.app.Application
import com.jetamp.taxitalaud.di.AppContainer
import com.jetamp.taxitalaud.di.AppGraph

// Titik masuk proses aplikasi. Merakit dependensi sekali untuk seluruh proses.
class TaxiTalaudApp : Application() {
    override fun onCreate() {
        super.onCreate()
        val container = AppContainer(this)
        AppGraph.container = container
        // Pulihkan koneksi realtime saat aplikasi dibuka dengan sesi tersimpan.
        // Tanpa ini, WebSocket hanya tersambung setelah login ulang sehingga
        // pembaruan trip tidak mengalir pada cold start.
        container.tokenStore.accessToken()?.let { container.realtime.connect(it) }
    }
}
