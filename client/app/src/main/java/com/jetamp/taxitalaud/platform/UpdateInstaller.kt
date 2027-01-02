package com.jetamp.taxitalaud.platform

import android.app.DownloadManager
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.net.Uri
import android.os.Environment
import android.provider.Settings
import androidx.core.content.ContextCompat
import com.jetamp.taxitalaud.data.model.AppUpdate

// Mengunduh APK rilis (dari GitHub Releases) memakai DownloadManager lalu
// membuka pemasang paket. Dipakai karena aplikasi tidak dipasarkan di Play
// Store sehingga pembaruan dipasang manual.
class UpdateInstaller(private val context: Context) {

    private val downloads =
        context.getSystemService(Context.DOWNLOAD_SERVICE) as DownloadManager

    private var receiver: BroadcastReceiver? = null
    private var downloadId: Long = INVALID_ID

    // Apakah aplikasi ini diizinkan memasang paket dari sumber tidak dikenal
    // (Android 8+). Tanpa izin ini pemasangan tidak dapat dibuka.
    fun canInstallPackages(): Boolean = context.packageManager.canRequestPackageInstalls()

    // Membuka pengaturan izin "pasang aplikasi tidak dikenal" untuk aplikasi ini.
    fun openInstallSettings() {
        val intent = Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES)
            .setData(Uri.parse("package:${context.packageName}"))
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        runCatching { context.startActivity(intent) }
    }

    // Memulai unduhan APK. `onReady` dipanggil (di thread utama) setelah berkas
    // selesai diunduh sehingga UI dapat menawarkan pemasangan.
    fun download(update: AppUpdate, onReady: () -> Unit) {
        val request = DownloadManager.Request(Uri.parse(update.apkUrl))
            .setTitle("Taxi Talaud ${update.version}")
            .setDescription("Mengunduh pembaruan aplikasi")
            .setMimeType(APK_MIME)
            .setNotificationVisibility(
                DownloadManager.Request.VISIBILITY_VISIBLE_NOTIFY_COMPLETED,
            )
            .setDestinationInExternalPublicDir(
                Environment.DIRECTORY_DOWNLOADS,
                "taxi-talaud-${update.version}.apk",
            )
        downloadId = downloads.enqueue(request)
        registerReceiver(downloadId, onReady)
    }

    // Membuka pemasang paket untuk APK yang sudah diunduh. Mengembalikan false
    // bila berkas belum siap (UI dapat menawarkan unduh ulang).
    fun installDownloaded(): Boolean {
        if (downloadId == INVALID_ID) return false
        val uri = downloads.getUriForDownloadedFile(downloadId) ?: return false
        val intent = Intent(Intent.ACTION_VIEW)
            .setDataAndType(uri, APK_MIME)
            .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK)
        return runCatching { context.startActivity(intent) }.isSuccess
    }

    // Melepas penerima siaran (dipanggil saat ViewModel dibersihkan).
    fun dispose() = unregisterReceiver()

    private fun registerReceiver(id: Long, onReady: () -> Unit) {
        unregisterReceiver()
        val listener = object : BroadcastReceiver() {
            override fun onReceive(ctx: Context?, intent: Intent?) {
                val completed = intent?.getLongExtra(DownloadManager.EXTRA_DOWNLOAD_ID, INVALID_ID)
                if (completed == id) {
                    unregisterReceiver()
                    onReady()
                }
            }
        }
        receiver = listener
        ContextCompat.registerReceiver(
            context,
            listener,
            IntentFilter(DownloadManager.ACTION_DOWNLOAD_COMPLETE),
            ContextCompat.RECEIVER_EXPORTED,
        )
    }

    private fun unregisterReceiver() {
        receiver?.let { runCatching { context.unregisterReceiver(it) } }
        receiver = null
    }

    private companion object {
        const val INVALID_ID = -1L
        const val APK_MIME = "application/vnd.android.package-archive"
    }
}
