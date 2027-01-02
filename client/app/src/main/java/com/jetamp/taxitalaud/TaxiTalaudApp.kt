package com.jetamp.taxitalaud

import android.app.Application
import com.jetamp.taxitalaud.di.AppContainer
import com.jetamp.taxitalaud.di.AppGraph
import com.jetamp.taxitalaud.push.Notifications

// Titik masuk proses aplikasi. Merakit dependensi sekali untuk seluruh proses.
class TaxiTalaudApp : Application() {
    override fun onCreate() {
        super.onCreate()
        val container = AppContainer(this)
        AppGraph.container = container
        // Siapkan kanal notifikasi push sejak awal agar notifikasi FCM yang
        // ditampilkan sistem (saat aplikasi di latar belakang) memakai kanal
        // "trip_updates" milik aplikasi.
        Notifications.ensureChannel(this)
        // Pulihkan koneksi realtime saat aplikasi dibuka dengan sesi tersimpan.
        // Tanpa ini, WebSocket hanya tersambung setelah login ulang sehingga
        // pembaruan trip tidak mengalir pada cold start. Token dibaca lewat
        // penyedia agar sambung ulang memakai token yang sudah diperbarui.
        if (container.tokenStore.current() != null) {
            container.realtime.connect { container.tokenStore.accessToken() }
        }
        // Daftarkan ulang token push perangkat bila sesi tersimpan; berguna saat
        // token berputar sementara aplikasi tidak berjalan.
        container.deviceRegistrar.register()
    }
}
