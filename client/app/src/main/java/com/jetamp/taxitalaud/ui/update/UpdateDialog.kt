package com.jetamp.taxitalaud.ui.update

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.AppUpdate

// Dialog pembaruan aplikasi: menampilkan versi baru + catatan rilis, lalu
// mengunduh APK dari GitHub Releases dan memasangnya. Bila APK per-ABI tidak
// ditemukan, pengguna diarahkan ke halaman rilis.
@Composable
fun UpdateDialog(
    update: AppUpdate,
    downloading: Boolean,
    downloaded: Boolean,
    onDownload: () -> Unit,
    onInstall: () -> Unit,
    onOpenRelease: () -> Unit,
    onDismiss: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        modifier = Modifier.testTag("update_dialog"),
        title = { Text("Pembaruan tersedia") },
        text = {
            Column {
                Text(
                    text = "Versi ${update.version} sudah tersedia. Perbarui aplikasi " +
                        "untuk mendapatkan fitur dan perbaikan terbaru.",
                    style = MaterialTheme.typography.bodyMedium,
                )
                if (update.notes.isNotBlank()) {
                    Spacer(Modifier.height(12.dp))
                    Text(
                        text = update.notes,
                        style = MaterialTheme.typography.bodySmall,
                        modifier = Modifier
                            .heightIn(max = 220.dp)
                            .verticalScroll(rememberScrollState()),
                    )
                }
            }
        },
        confirmButton = {
            when {
                downloaded -> TextButton(
                    onClick = onInstall,
                    modifier = Modifier.testTag("update_install"),
                ) {
                    Text("Pasang sekarang")
                }

                update.apkUrl.isBlank() -> TextButton(
                    onClick = onOpenRelease,
                    modifier = Modifier.testTag("update_open_release"),
                ) {
                    Text("Buka halaman rilis")
                }

                else -> TextButton(
                    onClick = onDownload,
                    enabled = !downloading,
                    modifier = Modifier.testTag("update_download"),
                ) {
                    Text(if (downloading) "Mengunduh…" else "Unduh pembaruan")
                }
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss, modifier = Modifier.testTag("update_later")) {
                Text("Nanti")
            }
        },
    )
}
