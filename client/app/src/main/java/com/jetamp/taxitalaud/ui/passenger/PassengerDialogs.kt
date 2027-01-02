package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Clear
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.Map
import androidx.compose.material.icons.filled.Place
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import com.jetamp.taxitalaud.data.model.GeoPlace
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeSoft
import kotlinx.coroutines.delay

// Layar pemilih lokasi ala ride-hailing: asal perjalanan ditampilkan di atas,
// kolom pencarian besar, lalu daftar lokasi. Saat pengguna mengetik, alamat
// dicari ke server sehingga saran muncul walau lokasi tak ada di daftar POI.
@Composable
internal fun PoiPickerScreen(
    isDropoff: Boolean,
    originLabel: String,
    pois: List<Poi>,
    onPickPoi: (Poi) -> Unit,
    onPickPlace: (GeoPlace) -> Unit,
    onSearch: suspend (String) -> List<GeoPlace>,
    onPickOnMap: () -> Unit,
    onDismiss: () -> Unit,
) {
    var query by remember { mutableStateOf("") }
    var places by remember { mutableStateOf<List<GeoPlace>>(emptyList()) }
    var searching by remember { mutableStateOf(false) }

    // Panggil geocoding setelah jeda singkat supaya tidak menembak tiap ketikan.
    LaunchedEffect(query) {
        val text = query.trim()
        if (text.length < 2) {
            places = emptyList()
            searching = false
            return@LaunchedEffect
        }
        searching = true
        delay(350)
        places = onSearch(text)
        searching = false
    }

    // Cocokkan juga dengan daftar POI lokal agar lokasi populer tetap di puncak.
    val localMatches = remember(pois, query) {
        val text = query.trim()
        if (text.isEmpty()) {
            pois
        } else {
            pois.filter {
                it.name.contains(text, ignoreCase = true) ||
                    it.category.contains(text, ignoreCase = true) ||
                    it.island.contains(text, ignoreCase = true) ||
                    it.address.contains(text, ignoreCase = true)
            }
        }
    }
    val originCaption = if (isDropoff) "Jemput" else "Titik jemput"
    val searchHint = if (isDropoff) "Mau ke mana?" else "Cari lokasi jemput"
    val isSearching = query.isNotBlank()
    val noResults = !searching && localMatches.isEmpty() && places.isEmpty()

    Dialog(
        onDismissRequest = onDismiss,
        properties = DialogProperties(usePlatformDefaultWidth = false),
    ) {
        Surface(
            color = MaterialTheme.colorScheme.background,
            modifier = Modifier.fillMaxSize(),
        ) {
            // Seluruh isi berada dalam satu daftar gulir agar selalu dirender utuh.
            LazyColumn(
                modifier = Modifier
                    .fillMaxSize()
                    .statusBarsPadding(),
            ) {
                item {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 4.dp, vertical = 6.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        IconButton(onClick = onDismiss) {
                            Icon(
                                imageVector = Icons.AutoMirrored.Filled.ArrowBack,
                                contentDescription = "Kembali",
                            )
                        }
                        Column(Modifier.weight(1f)) {
                            Text(
                                text = originCaption,
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                            Text(
                                text = originLabel.ifBlank { "Belum ditentukan" },
                                style = MaterialTheme.typography.titleMedium,
                                fontWeight = FontWeight.Bold,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                        }
                        TextButton(
                            onClick = onPickOnMap,
                            modifier = Modifier.testTag("btn_pick_on_map"),
                        ) {
                            Icon(
                                imageVector = Icons.Filled.Map,
                                contentDescription = null,
                                modifier = Modifier.size(20.dp),
                            )
                            Spacer(Modifier.width(6.dp))
                            Text("Peta", fontWeight = FontWeight.SemiBold)
                        }
                    }
                }

                item {
                    // Kolom pencarian bergaya kapsul mengambang.
                    Surface(
                        color = MaterialTheme.colorScheme.surface,
                        shape = MaterialTheme.shapes.extraLarge,
                        shadowElevation = 3.dp,
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 16.dp),
                    ) {
                        Row(
                            modifier = Modifier.padding(start = 16.dp, end = 6.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Icon(
                                imageVector = Icons.Filled.Search,
                                contentDescription = null,
                                tint = MaterialTheme.colorScheme.primary,
                                modifier = Modifier.size(22.dp),
                            )
                            Spacer(Modifier.width(12.dp))
                            BasicTextField(
                                value = query,
                                onValueChange = { query = it },
                                singleLine = true,
                                textStyle = MaterialTheme.typography.bodyLarge.copy(
                                    color = MaterialTheme.colorScheme.onSurface,
                                ),
                                cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
                                modifier = Modifier
                                    .weight(1f)
                                    .padding(vertical = 16.dp)
                                    .testTag("field_poi_search"),
                                decorationBox = { inner ->
                                    if (query.isEmpty()) {
                                        Text(
                                            text = searchHint,
                                            style = MaterialTheme.typography.bodyLarge,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                                        )
                                    }
                                    inner()
                                },
                            )
                            if (query.isNotEmpty()) {
                                IconButton(onClick = { query = "" }) {
                                    Icon(Icons.Filled.Clear, contentDescription = "Hapus")
                                }
                            }
                        }
                    }
                }

                item {
                    Text(
                        text = if (isSearching) "Hasil pencarian" else "Lokasi populer di Talaud",
                        style = MaterialTheme.typography.labelLarge,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(start = 20.dp, end = 20.dp, top = 18.dp, bottom = 4.dp),
                    )
                }

                if (searching && localMatches.isEmpty() && places.isEmpty()) {
                    item {
                        Box(
                            modifier = Modifier
                                .fillMaxWidth()
                                .padding(vertical = 40.dp),
                            contentAlignment = Alignment.Center,
                        ) {
                            CircularProgressIndicator(modifier = Modifier.size(28.dp))
                        }
                    }
                }

                items(localMatches) { poi ->
                    PoiRow(poi = poi, onClick = { onPickPoi(poi) })
                }

                items(places) { place ->
                    PlaceRow(place = place, onClick = { onPickPlace(place) })
                }

                if (noResults) {
                    item {
                        Box(
                            modifier = Modifier
                                .fillMaxWidth()
                                .padding(vertical = 40.dp),
                            contentAlignment = Alignment.Center,
                        ) {
                            Text(
                                text = if (isSearching) "Lokasi tidak ditemukan." else "Daftar lokasi belum tersedia.",
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                }

                item { Spacer(Modifier.navigationBarsPadding().height(16.dp)) }
            }
        }
    }
}

// Satu baris pilihan lokasi (POI): lencana ikon, nama tempat, keterangan singkat.
@Composable
private fun PoiRow(poi: Poi, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(horizontal = 20.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconBadge(
            icon = Icons.Filled.LocationOn,
            tint = Orange,
            container = OrangeSoft,
            size = 40.dp,
        )
        Spacer(Modifier.width(14.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = poi.name,
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.SemiBold,
            )
            val detail = poi.address.ifBlank { "${poi.category} · ${poi.island}" }
            if (detail.isNotBlank()) {
                Spacer(Modifier.height(2.dp))
                Text(
                    text = detail,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
    }
}

// Satu baris hasil pencarian alamat dari server (geocoding).
@Composable
private fun PlaceRow(place: GeoPlace, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(horizontal = 20.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconBadge(
            icon = Icons.Filled.Place,
            tint = Orange,
            container = OrangeSoft,
            size = 40.dp,
        )
        Spacer(Modifier.width(14.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = place.displayName.ifBlank { "Lokasi" },
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.SemiBold,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.height(2.dp))
            Text(
                text = "${place.lat}, ${place.lng}",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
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
