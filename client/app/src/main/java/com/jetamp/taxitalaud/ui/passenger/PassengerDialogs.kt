package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.model.Trip

// Dialog pemilih titik dari daftar POI, dengan opsi memasukkan koordinat manual.
@Composable
internal fun PoiPickerDialog(
    title: String,
    pois: List<Poi>,
    onPick: (Poi) -> Unit,
    onManual: () -> Unit,
    onDismiss: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = {
            Column {
                if (pois.isEmpty()) {
                    Text(
                        text = "Daftar lokasi belum tersedia.",
                        style = MaterialTheme.typography.bodyMedium,
                    )
                } else {
                    LazyColumn(modifier = Modifier.heightIn(max = 360.dp)) {
                        items(pois) { poi ->
                            Column(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(vertical = 8.dp),
                            ) {
                                Text(poi.name, style = MaterialTheme.typography.bodyLarge)
                                Text(
                                    text = "${poi.category} · ${poi.island}",
                                    style = MaterialTheme.typography.labelSmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                            }
                        }
                    }
                }
                Spacer(Modifier.height(8.dp))
                HorizontalDivider()
                Spacer(Modifier.height(4.dp))
                TextButton(onClick = onManual, modifier = Modifier.testTag("btn_manual_coord")) {
                    Text("Masukkan koordinat manual")
                }
            }
        },
        confirmButton = {},
        dismissButton = {
            TextButton(onClick = onDismiss) { Text("Tutup") }
        },
    )
}

// Dialog masukan koordinat manual (mis. untuk menguji penolakan geofence).
@Composable
internal fun ManualCoordinateDialog(
    title: String,
    onConfirm: (Double, Double) -> Unit,
    onDismiss: () -> Unit,
) {
    var lat by remember { mutableStateOf("") }
    var lng by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = {
            Column {
                Text(
                    text = "Gunakan koordinat di luar Talaud untuk menguji penolakan geofence.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(12.dp))
                OutlinedTextField(
                    value = lat,
                    onValueChange = { lat = it },
                    label = { Text("Latitude") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("field_lat"),
                )
                Spacer(Modifier.height(8.dp))
                OutlinedTextField(
                    value = lng,
                    onValueChange = { lng = it },
                    label = { Text("Longitude") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("field_lng"),
                )
            }
        },
        confirmButton = {
            TextButton(
                onClick = {
                    val latValue = lat.replace(',', '.').toDoubleOrNull()
                    val lngValue = lng.replace(',', '.').toDoubleOrNull()
                    if (latValue != null && lngValue != null) onConfirm(latValue, lngValue)
                },
                modifier = Modifier.testTag("btn_manual_confirm"),
            ) {
                Text("Gunakan")
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) { Text("Batal") }
        },
    )
}

// Dialog penilaian penumpang atas perjalanan yang baru selesai (1–5 bintang).
@Composable
internal fun RatingDialog(
    trip: Trip,
    submitting: Boolean,
    onDismiss: () -> Unit,
    onSubmit: (Int, String) -> Unit,
) {
    var score by remember { mutableStateOf(5) }
    var comment by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = { if (!submitting) onDismiss() },
        title = { Text("Nilai perjalanan") },
        text = {
            Column {
                Text(
                    text = "Bagaimana perjalanan Anda bersama ${trip.driverName.ifBlank { "driver" }}?",
                    style = MaterialTheme.typography.bodyMedium,
                )
                Spacer(Modifier.height(12.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    (1..5).forEach { star ->
                        IconButton(
                            onClick = { score = star },
                            enabled = !submitting,
                            modifier = Modifier.testTag("btn_star_$star"),
                        ) {
                            Icon(
                                imageVector = Icons.Filled.Star,
                                contentDescription = "$star bintang",
                                tint = if (star <= score) RatingStarColor else MaterialTheme.colorScheme.outline,
                            )
                        }
                    }
                }
                Spacer(Modifier.height(8.dp))
                OutlinedTextField(
                    value = comment,
                    onValueChange = { comment = it },
                    label = { Text("Komentar (opsional)") },
                    enabled = !submitting,
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("field_rating_comment"),
                )
            }
        },
        confirmButton = {
            TextButton(
                onClick = { onSubmit(score, comment) },
                enabled = !submitting,
                modifier = Modifier.testTag("btn_submit_rating"),
            ) {
                Text(if (submitting) "Menyimpan…" else "Kirim")
            }
        },
        dismissButton = {
            TextButton(
                onClick = onDismiss,
                enabled = !submitting,
                modifier = Modifier.testTag("btn_skip_rating"),
            ) {
                Text("Nanti")
            }
        },
    )
}
