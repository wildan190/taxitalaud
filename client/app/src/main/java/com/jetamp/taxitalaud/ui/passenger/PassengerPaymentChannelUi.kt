package com.jetamp.taxitalaud.ui.passenger

import android.graphics.BitmapFactory
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.util.Format
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.Request
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

// UI pembayaran Midtrans: pemilih kanal dan panel instruksi (VA/bill/QR).
// Kanal Core API ditampilkan langsung di aplikasi tanpa membuka halaman Snap.

// Klien HTTP ringan khusus mengunduh gambar QR QRIS dari Midtrans.
private val qrImageClient by lazy { OkHttpClient() }

// Satu kanal pembayaran yang ditawarkan beserta label & keterangannya.
internal data class PaymentChannelOption(val code: String, val label: String, val hint: String)

// Daftar kanal yang ditampilkan di pemilih pembayaran (urut sesuai permintaan).
internal val PaymentChannelOptions = listOf(
    PaymentChannelOption("QRIS", "QRIS", "Scan kode QR dari e-wallet / m-banking"),
    PaymentChannelOption("MANDIRI", "Mandiri", "Mandiri Virtual Account (e-channel)"),
    PaymentChannelOption("BRI", "BRI", "BRI Virtual Account"),
    PaymentChannelOption("PERMATA", "Permata", "Permata Virtual Account"),
    PaymentChannelOption("CIMB", "CIMB Niaga", "CIMB Niaga Virtual Account"),
    PaymentChannelOption("BNI", "BNI", "BNI Virtual Account"),
    PaymentChannelOption("DANA", "DANA", "Bayar lewat aplikasi DANA"),
)

// Label tampilan sebuah kanal dari kodenya (mis. "CIMB" -> "CIMB Niaga").
internal fun paymentChannelLabel(code: String): String =
    PaymentChannelOptions.firstOrNull { it.code.equals(code, true) }?.label ?: code

// Dialog pemilih kanal pembayaran. `title` membedakan konteks isi saldo/order.
@Composable
internal fun PaymentChannelPickerDialog(
    title: String,
    enabled: Boolean,
    onPick: (String) -> Unit,
    onDismiss: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = { if (enabled) onDismiss() },
        shape = MaterialTheme.shapes.large,
        title = { Text(title, fontWeight = FontWeight.Bold) },
        text = {
            Column(
                modifier = Modifier
                    .heightIn(max = 420.dp)
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                Text(
                    text = "Mau bayar lewat apa?",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                PaymentChannelOptions.forEach { option ->
                    ChannelRow(
                        option = option,
                        enabled = enabled,
                        onClick = { onPick(option.code) },
                    )
                }
            }
        },
        confirmButton = {
            TextButton(
                onClick = onDismiss,
                enabled = enabled,
                modifier = Modifier.testTag("btn_cancel_channel"),
            ) {
                Text("Batal")
            }
        },
    )
}

// Satu baris pilihan kanal pembayaran di dalam dialog.
@Composable
private fun ChannelRow(
    option: PaymentChannelOption,
    enabled: Boolean,
    onClick: () -> Unit,
) {
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = MaterialTheme.colorScheme.surface,
        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outline),
        modifier = Modifier
            .fillMaxWidth()
            .testTag("channel_${option.code}")
            .clickable(enabled = enabled, onClick = onClick),
    ) {
        Column(Modifier.padding(horizontal = 14.dp, vertical = 12.dp)) {
            Text(
                text = option.label,
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.SemiBold,
            )
            Text(
                text = option.hint,
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

// Panel instruksi pembayaran Core API: nominal, kanal, nomor VA/bill atau QR,
// waktu kedaluwarsa, dan tombol cek status. Untuk QRIS ditampilkan gambar QR.
@Composable
internal fun PaymentChargeDialog(
    charge: PaymentChargeInfo,
    onDismiss: () -> Unit,
    onCheckStatus: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        shape = MaterialTheme.shapes.large,
        title = { Text("Pembayaran ${paymentChannelLabel(charge.channel)}", fontWeight = FontWeight.Bold) },
        text = {
            Column(
                modifier = Modifier
                    .heightIn(max = 460.dp)
                    .verticalScroll(rememberScrollState()),
            ) {
                if (charge.amountIdr > 0) {
                    Text(
                        text = "Total ${Format.rupiah(charge.amountIdr)}",
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.Bold,
                    )
                    Spacer(Modifier.height(10.dp))
                }
                if (charge.qrUrl.isNotBlank()) {
                    Text(
                        text = "Scan kode QR ini dengan aplikasi e-wallet / m-banking Anda.",
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Spacer(Modifier.height(12.dp))
                    AsyncQrImage(
                        url = charge.qrUrl,
                        modifier = Modifier
                            .fillMaxWidth()
                            .aspectRatio(1f)
                            .testTag("img_qris"),
                    )
                }
                if (charge.number.isNotBlank()) {
                    ChargeField(
                        label = if (charge.billerCode.isNotBlank()) "Kode Bayar (bill key)" else "Nomor Virtual Account",
                        value = charge.number,
                    )
                }
                if (charge.billerCode.isNotBlank()) {
                    Spacer(Modifier.height(10.dp))
                    ChargeField(label = "Kode Biller", value = charge.billerCode)
                }
                ChargeExpiry(charge.expiresAt)
            }
        },
        confirmButton = {
            TextButton(
                onClick = onCheckStatus,
                modifier = Modifier.testTag("btn_check_payment"),
            ) {
                Text("Sudah bayar, cek status")
            }
        },
        dismissButton = {
            TextButton(
                onClick = onDismiss,
                modifier = Modifier.testTag("btn_close_charge"),
            ) {
                Text("Tutup")
            }
        },
    )
}

// Satu baris nilai instruksi (label + nilai yang dapat disalin).
@Composable
private fun ChargeField(label: String, value: String) {
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = MaterialTheme.colorScheme.surfaceVariant,
        modifier = Modifier.fillMaxWidth(),
    ) {
        Column(Modifier.padding(horizontal = 14.dp, vertical = 12.dp)) {
            Text(
                text = label,
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Spacer(Modifier.height(2.dp))
            // SelectionContainer memudahkan penumpang menyalin nomor VA/biller.
            SelectionContainer {
                Text(
                    text = value,
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.Bold,
                )
            }
        }
    }
}

// Catatan waktu kedaluwarsa pembayaran (bila dikembalikan Midtrans).
@Composable
private fun ChargeExpiry(raw: String?) {
    val label = formatChargeExpiry(raw) ?: "Selesaikan pembayaran sebelum waktu kedaluwarsa."
    Spacer(Modifier.height(12.dp))
    Text(
        text = "Berlaku sampai $label",
        style = MaterialTheme.typography.labelSmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
    )
}

// Gambar QR QRIS yang diunduh dari tautan Midtrans secara asinkron.
@Composable
private fun AsyncQrImage(url: String, modifier: Modifier) {
    val bitmap by produceState<ImageBitmap?>(initialValue = null, key1 = url) {
        value = withContext(Dispatchers.IO) {
            runCatching {
                qrImageClient.newCall(Request.Builder().url(url).build()).execute().use { response ->
                    response.body?.byteStream()?.use { stream ->
                        BitmapFactory.decodeStream(stream)?.asImageBitmap()
                    }
                }
            }.getOrNull()
        }
    }
    val image = bitmap
    if (image != null) {
        Image(bitmap = image, contentDescription = "Kode QR pembayaran", modifier = modifier)
    } else {
        Surface(
            shape = MaterialTheme.shapes.medium,
            color = MaterialTheme.colorScheme.surfaceVariant,
            modifier = modifier,
        ) {
            Row(
                modifier = Modifier.padding(16.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "Memuat kode QR…",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

// Mengubah waktu kedaluwarsa RFC3339 menjadi label lokal (mis. "03 Jan 15:04").
private fun formatChargeExpiry(raw: String?): String? {
    if (raw.isNullOrBlank()) return null
    return runCatching {
        OffsetDateTime.parse(raw)
            .atZoneSameInstant(ZoneId.systemDefault())
            .format(DateTimeFormatter.ofPattern("dd MMM HH:mm", Locale.forLanguageTag("id-ID")))
    }.getOrNull()
}
