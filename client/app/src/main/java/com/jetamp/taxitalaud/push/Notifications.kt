package com.jetamp.taxitalaud.push

import android.Manifest
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import com.jetamp.taxitalaud.MainActivity
import com.jetamp.taxitalaud.R

// Kanal & penampil notifikasi pembaruan perjalanan (order, status driver, dsb.).
// Dipakai baik untuk notifikasi lokal (saat aplikasi di latar depan) maupun
// sebagai kanal bawaan bagi notifikasi FCM yang ditampilkan sistem.
object Notifications {

    // Harus sama dengan channel_id yang dipakai backend FCM (api-go, push).
    const val CHANNEL_ID = "trip_updates"

    private const val CHANNEL_NAME = "Pembaruan Perjalanan"
    private const val CHANNEL_DESC = "Notifikasi order, status driver, dan perjalanan."
    private const val NOTIFICATION_ID = 1001

    // Membuat kanal notifikasi (idempoten). Panggil sebelum menampilkan
    // notifikasi pada Android 8+ agar suara & prioritas ditentukan aplikasi.
    fun ensureChannel(context: Context) {
        val manager = context.getSystemService(NotificationManager::class.java) ?: return
        if (manager.getNotificationChannel(CHANNEL_ID) != null) return
        val channel = NotificationChannel(
            CHANNEL_ID,
            CHANNEL_NAME,
            NotificationManager.IMPORTANCE_HIGH,
        ).apply {
            description = CHANNEL_DESC
            enableVibration(true)
        }
        manager.createNotificationChannel(channel)
    }

    // Menampilkan notifikasi pembaruan perjalanan. `tag` dipakai untuk
    // memisahkan notifikasi antar perjalanan sehingga perjalanan berbeda tidak
    // saling menimpa (mis. tag = trip_id).
    fun show(context: Context, title: String, body: String, tag: String? = null) {
        if (title.isBlank() && body.isBlank()) return
        ensureChannel(context)
        if (!hasPermission(context)) return

        val intent = Intent(context, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP
        }
        val pending = PendingIntent.getActivity(
            context,
            tag?.hashCode() ?: NOTIFICATION_ID,
            intent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )

        val notification = NotificationCompat.Builder(context, CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_stat_notify)
            .setContentTitle(title)
            .setContentText(body)
            .setStyle(NotificationCompat.BigTextStyle().bigText(body))
            .setAutoCancel(true)
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setContentIntent(pending)
            .build()

        runCatching {
            NotificationManagerCompat.from(context)
                .notify(tag ?: "trip", NOTIFICATION_ID, notification)
        }
    }

    // Notifikasi hanya dapat ditampilkan bila izin POST_NOTIFICATIONS diberikan
    // (Android 13+). Pada versi lebih lama izin ini otomatis diberikan.
    private fun hasPermission(context: Context): Boolean {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return true
        return ContextCompat.checkSelfPermission(
            context,
            Manifest.permission.POST_NOTIFICATIONS,
        ) == PackageManager.PERMISSION_GRANTED
    }
}
