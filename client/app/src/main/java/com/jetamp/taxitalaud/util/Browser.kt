package com.jetamp.taxitalaud.util

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.browser.customtabs.CustomTabsIntent

// Membuka URL di peramban: utamakan Chrome Custom Tab bila tersedia,
// jika tidak fallback ke Intent.ACTION_VIEW biasa.
// Mengembalikan true bila berhasil membuka; false bila tidak ada aplikasi
// yang bisa menangani URL (agar pemanggil bisa menampilkan pesan galat).
fun openUrlInBrowser(context: Context, url: String): Boolean {
    val uri = Uri.parse(url)
    return try {
        CustomTabsIntent.Builder().build().launchUrl(context, uri)
        true
    } catch (e: ActivityNotFoundException) {
        try {
            val intent = Intent(Intent.ACTION_VIEW, uri).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            context.startActivity(intent)
            true
        } catch (e2: ActivityNotFoundException) {
            false
        }
    }
}
