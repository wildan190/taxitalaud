package com.jetamp.taxitalaud.push

import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import com.jetamp.taxitalaud.di.AppGraph

// Menerima pesan FCM untuk pembaruan perjalanan.
//
// Saat aplikasi di latar depan, notifikasi ber-payload "notification" tidak
// ditampilkan otomatis oleh sistem, sehingga ditampilkan di sini. Saat aplikasi
// di latar belakang, sistem sudah menampilkan notifikasi dari payload tersebut
// (kanal ditentukan lewat meta-data di AndroidManifest).
class TalaudMessagingService : FirebaseMessagingService() {

    override fun onMessageReceived(message: RemoteMessage) {
        val title = message.notification?.title ?: message.data["title"].orEmpty()
        val body = message.notification?.body ?: message.data["body"].orEmpty()
        // Tag per perjalanan agar notifikasi trip yang sama saling memperbarui.
        val tag = message.data["trip_id"]
        Notifications.show(this, title, body, tag)
    }

    override fun onNewToken(token: String) {
        // Token perangkat berubah: daftarkan ulang ke backend bila sesi aktif.
        runCatching { AppGraph.container.deviceRegistrar.register() }
    }
}
