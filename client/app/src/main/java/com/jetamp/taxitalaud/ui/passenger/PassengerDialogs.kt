package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.Map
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
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeSoft

// Dialog pemilih titik dari daftar POI. Setiap baris dapat ditekan untuk memilih,
// atau berpindah ke pencarian alamat di peta.
@Composable
internal fun PoiPickerDialog(
    title: String,
    pois: List<Poi>,
    onPick: (Poi) -> Unit,
    onPickOnMap: () -> Unit,
    onDismiss: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        shape = MaterialTheme.shapes.large,
        title = { Text(title, fontWeight = FontWeight.Bold) },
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
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .clickable { onPick(poi) }
                                    .padding(vertical = 8.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                IconBadge(
                                    icon = Icons.Filled.LocationOn,
                                    tint = Orange,
                                    container = OrangeSoft,
                                    size = 34.dp,
                                )
                                Spacer(Modifier.width(12.dp))
                                Column {
                                    Text(
                                        text = poi.name,
                                        style = MaterialTheme.typography.bodyLarge,
                                        fontWeight = FontWeight.Medium,
                                    )
                                    Text(
                                        text = "${poi.category} · ${poi.island}",
                                        style = MaterialTheme.typography.labelSmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    )
                                }
                            }
                        }
                    }
                }
                Spacer(Modifier.height(8.dp))
                HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                Spacer(Modifier.height(4.dp))
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable(onClick = onPickOnMap)
                        .padding(vertical = 10.dp)
                        .testTag("btn_pick_on_map"),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Icon(
                        imageVector = Icons.Filled.Map,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.primary,
                        modifier = Modifier.size(20.dp),
                    )
                    Spacer(Modifier.width(10.dp))
                    Text(
                        text = "Cari alamat di peta",
                        style = MaterialTheme.typography.labelLarge,
                        color = MaterialTheme.colorScheme.primary,
                    )
                }
            }
        },
        confirmButton = {},
        dismissButton = {
            TextButton(onClick = onDismiss) { Text("Tutup") }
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
        shape = MaterialTheme.shapes.large,
        title = { Text("Nilai perjalanan", fontWeight = FontWeight.Bold) },
        text = {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                Text(
                    text = "Bagaimana perjalanan Anda bersama ${trip.driverName.ifBlank { "driver" }}?",
                    style = MaterialTheme.typography.bodyMedium,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.fillMaxWidth(),
                )
                Spacer(Modifier.height(12.dp))
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.Center,
                ) {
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
                                modifier = Modifier.size(32.dp),
                            )
                        }
                    }
                }
                Spacer(Modifier.height(4.dp))
                Text(
                    text = ratingLabel(score),
                    style = MaterialTheme.typography.labelLarge,
                    color = MaterialTheme.colorScheme.primary,
                )
                Spacer(Modifier.height(14.dp))
                OutlinedTextField(
                    value = comment,
                    onValueChange = { comment = it },
                    label = { Text("Komentar (opsional)") },
                    enabled = !submitting,
                    shape = MaterialTheme.shapes.medium,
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

// Label ringkas untuk jumlah bintang yang dipilih.
private fun ratingLabel(score: Int): String = when (score) {
    1 -> "Sangat kurang"
    2 -> "Kurang"
    3 -> "Cukup"
    4 -> "Baik"
    else -> "Sangat baik"
}
