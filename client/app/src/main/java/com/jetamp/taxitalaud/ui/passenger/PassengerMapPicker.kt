package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Clear
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.Button
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import com.jetamp.taxitalaud.data.model.GeoPlace
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.ui.components.MapPickerMap
import com.jetamp.taxitalaud.util.TALAUD_CENTER
import kotlinx.coroutines.delay

// Layar pemilih titik berbasis alamat: pengguna mengetik alamat (pin berpindah),
// atau menggeser peta (alamat terisi otomatis). Koordinat tidak pernah diminta.
// Tombol konfirmasi memakai label netral ("Jemput di sini" / "Pilih titik ini");
// aksi penurunan penumpang di titik tujuan dilakukan driver, bukan penumpang.
@Composable
internal fun MapPinPickerScreen(
    title: String,
    confirmLabel: String,
    initial: GeoPoint?,
    initialAddress: String,
    onBack: () -> Unit,
    onSearch: suspend (String) -> List<GeoPlace>,
    onReverse: suspend (GeoPoint) -> String,
    onConfirm: (GeoPoint, String) -> Unit,
) {
    var point by remember { mutableStateOf(initial ?: TALAUD_CENTER) }
    var address by remember { mutableStateOf(initialAddress) }
    var query by remember { mutableStateOf("") }
    var results by remember { mutableStateOf<List<GeoPlace>>(emptyList()) }
    var searching by remember { mutableStateOf(false) }
    var focus by remember { mutableStateOf<GeoPoint?>(null) }
    var focusKey by remember { mutableStateOf(0L) }

    // Isi alamat otomatis dari posisi pin (reverse geocoding) setelah peta berhenti.
    LaunchedEffect(point) {
        delay(700)
        val found = onReverse(point)
        if (found.isNotBlank()) address = found
    }

    // Cari alamat (forward geocoding) setelah pengguna berhenti mengetik.
    LaunchedEffect(query) {
        val text = query.trim()
        if (text.length < 3) {
            results = emptyList()
            searching = false
            return@LaunchedEffect
        }
        delay(450)
        searching = true
        results = onSearch(text)
        searching = false
    }

    Dialog(
        onDismissRequest = onBack,
        properties = DialogProperties(usePlatformDefaultWidth = false),
    ) {
        Surface(
            color = MaterialTheme.colorScheme.background,
            modifier = Modifier.fillMaxSize(),
        ) {
            Column(Modifier.fillMaxSize()) {
                Surface(color = MaterialTheme.colorScheme.primary) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .statusBarsPadding()
                            .padding(horizontal = 4.dp, vertical = 6.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        IconButton(onClick = onBack) {
                            Icon(
                                imageVector = Icons.AutoMirrored.Filled.ArrowBack,
                                contentDescription = "Kembali",
                                tint = Color.White,
                            )
                        }
                        Text(
                            text = title,
                            style = MaterialTheme.typography.titleLarge,
                            color = Color.White,
                            fontWeight = FontWeight.Bold,
                        )
                    }
                }

                Box(Modifier.weight(1f).fillMaxWidth()) {
                    MapPickerMap(
                        initial = initial,
                        focus = focus,
                        focusKey = focusKey,
                        onCenterChanged = { point = it },
                        modifier = Modifier.fillMaxSize(),
                    )
                    Column(
                        modifier = Modifier
                            .align(Alignment.TopCenter)
                            .fillMaxWidth()
                            .padding(12.dp),
                    ) {
                        Surface(
                            color = MaterialTheme.colorScheme.surface,
                            shape = MaterialTheme.shapes.extraLarge,
                            shadowElevation = 4.dp,
                            modifier = Modifier.fillMaxWidth(),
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
                                        .testTag("field_address_search"),
                                    decorationBox = { inner ->
                                        if (query.isEmpty()) {
                                            Text(
                                                text = "Ketik alamat atau nama tempat",
                                                style = MaterialTheme.typography.bodyLarge,
                                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                            )
                                        }
                                        inner()
                                    },
                                )
                                if (query.isNotEmpty()) {
                                    IconButton(onClick = {
                                        query = ""
                                        results = emptyList()
                                    }) {
                                        Icon(Icons.Filled.Clear, contentDescription = "Hapus")
                                    }
                                }
                            }
                        }
                        if (searching) {
                            LinearProgressIndicator(Modifier.fillMaxWidth())
                        }
                        if (results.isNotEmpty()) {
                            Spacer(Modifier.height(6.dp))
                            Surface(
                                shape = MaterialTheme.shapes.medium,
                                shadowElevation = 4.dp,
                                modifier = Modifier.fillMaxWidth(),
                            ) {
                                LazyColumn(Modifier.heightIn(max = 240.dp)) {
                                    items(results) { place ->
                                        Column(
                                            modifier = Modifier
                                                .fillMaxWidth()
                                                .clickable {
                                                    val picked = GeoPoint(place.lat, place.lng)
                                                    point = picked
                                                    address = place.displayName
                                                    query = place.displayName
                                                    results = emptyList()
                                                    focus = picked
                                                    focusKey += 1
                                                }
                                                .padding(horizontal = 14.dp, vertical = 10.dp),
                                        ) {
                                            Text(
                                                text = place.displayName,
                                                style = MaterialTheme.typography.bodyMedium,
                                                maxLines = 2,
                                            )
                                        }
                                        HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                                    }
                                }
                            }
                        }
                        Spacer(Modifier.height(6.dp))
                        Surface(
                            color = MaterialTheme.colorScheme.surface,
                            shape = MaterialTheme.shapes.medium,
                            shadowElevation = 3.dp,
                        ) {
                            Text(
                                text = "Geser peta untuk menempatkan pin",
                                style = MaterialTheme.typography.labelMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.padding(horizontal = 12.dp, vertical = 8.dp),
                            )
                        }
                    }
                }

                Surface(
                    color = MaterialTheme.colorScheme.surface,
                    shadowElevation = 10.dp,
                    shape = RoundedCornerShape(topStart = 22.dp, topEnd = 22.dp),
                ) {
                    Column(
                        modifier = Modifier
                            .fillMaxWidth()
                            .imePadding()
                            .navigationBarsPadding()
                            .padding(horizontal = 20.dp, vertical = 12.dp),
                    ) {
                        Box(
                            modifier = Modifier
                                .align(Alignment.CenterHorizontally)
                                .width(40.dp)
                                .height(4.dp)
                                .clip(RoundedCornerShape(2.dp))
                                .background(MaterialTheme.colorScheme.outlineVariant),
                        )
                        Spacer(Modifier.height(14.dp))
                        Text(
                            text = "Alamat terpilih",
                            style = MaterialTheme.typography.labelSmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        Spacer(Modifier.height(2.dp))
                        Text(
                            text = address.ifBlank { "Mencari alamat…" },
                            style = MaterialTheme.typography.titleMedium,
                            fontWeight = FontWeight.Bold,
                            maxLines = 3,
                        )
                        Spacer(Modifier.height(14.dp))
                        Button(
                            onClick = { onConfirm(point, address) },
                            shape = MaterialTheme.shapes.medium,
                            modifier = Modifier
                                .fillMaxWidth()
                                .height(54.dp)
                                .testTag("btn_confirm_pin"),
                        ) {
                            Text(
                                text = confirmLabel,
                                style = MaterialTheme.typography.titleSmall,
                                fontWeight = FontWeight.SemiBold,
                            )
                        }
                    }
                }
            }
        }
    }
}
