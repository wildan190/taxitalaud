package com.jetamp.taxitalaud.ui.components

import android.content.Context
import android.content.Intent
import android.net.Uri
import android.widget.Toast
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Navigation
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.GeoPoint

// Membuka aplikasi peta eksternal menuju titik tujuan tanpa API key.
// Urutan upaya: skema navigasi Google, skema geo generik, lalu URL OSM.
// Mengembalikan true bila salah satu berhasil diluncurkan.
fun openExternalNavigation(context: Context, point: GeoPoint): Boolean {
    val coords = "${point.lat},${point.lng}"
    val candidates = listOf(
        Intent(Intent.ACTION_VIEW, Uri.parse("google.navigation:q=$coords")),
        Intent(Intent.ACTION_VIEW, Uri.parse("geo:$coords?q=$coords")),
        Intent(
            Intent.ACTION_VIEW,
            Uri.parse("https://www.openstreetmap.org/directions?from=&to=${point.lat}%2C${point.lng}"),
        ),
    )
    for (intent in candidates) {
        intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        val canHandle = context.packageManager.resolveActivity(intent, 0) != null
        if (canHandle && runCatching { context.startActivity(intent) }.isSuccess) {
            return true
        }
    }
    return false
}

// Tombol untuk membuka navigasi eksternal menuju titik tujuan trip.
// Bila tidak ada aplikasi yang dapat menangani, tampilkan pesan singkat.
@Composable
fun NavigateButton(
    destination: GeoPoint?,
    modifier: Modifier = Modifier,
) {
    val context = LocalContext.current
    val valid = destination != null && !(destination.lat == 0.0 && destination.lng == 0.0)

    OutlinedButton(
        onClick = {
            val point = destination
            val opened = point != null && openExternalNavigation(context, point)
            if (!opened) {
                Toast.makeText(
                    context,
                    "Tidak ada aplikasi peta yang dapat membuka navigasi.",
                    Toast.LENGTH_SHORT,
                ).show()
            }
        },
        enabled = valid,
        modifier = modifier.testTag("btn_navigate"),
    ) {
        Icon(Icons.Filled.Navigation, contentDescription = null)
        Spacer(Modifier.width(8.dp))
        Text("Buka navigasi")
    }
}
