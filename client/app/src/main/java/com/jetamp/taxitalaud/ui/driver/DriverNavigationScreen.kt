package com.jetamp.taxitalaud.ui.driver

import android.widget.Toast
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Navigation
import androidx.compose.material3.Button
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.RouteResponse
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.openExternalNavigation
import com.jetamp.taxitalaud.util.Format
import com.jetamp.taxitalaud.util.toGeoPoints

// Layar navigasi penuh untuk driver: peta satu layar dengan garis rute menuju
// titik jemput (saat menuju penumpang) atau titik tujuan (saat mengantar),
// menyerupai mode mengemudi aplikasi peta.
@Composable
internal fun DriverNavigationScreen(
    trip: Trip,
    driverLocation: GeoPoint?,
    onExit: () -> Unit,
    onAdvance: () -> Unit,
    loadRoute: suspend (GeoPoint, GeoPoint) -> RouteResponse?,
) {
    val context = LocalContext.current
    val headingToPickup = trip.status == "DRIVER_ASSIGNED" || trip.status == "DRIVER_ARRIVING"
    val target = if (headingToPickup) trip.pickup else trip.dropoff
    val targetAddress = (if (headingToPickup) trip.pickupAddress else trip.dropoffAddress)
        .ifBlank { if (headingToPickup) "Titik jemput" else "Titik tujuan" }
    val from = driverLocation ?: trip.pickup

    var route by remember { mutableStateOf<List<GeoPoint>>(emptyList()) }
    var distanceKm by remember { mutableStateOf(0.0) }
    var durationMin by remember { mutableStateOf(0.0) }

    // Muat garis rute navigasi dari posisi driver menuju tujuan tahap ini.
    LaunchedEffect(trip.id, trip.status, from.lat, from.lng) {
        val loaded = loadRoute(from, target) ?: return@LaunchedEffect
        val points = loaded.geometry.toGeoPoints()
        if (points.isNotEmpty()) route = points
        distanceKm = loaded.distanceKm
        durationMin = loaded.durationMin
    }

    val action = DriverViewModel.actionLabel(trip.status)

    Dialog(
        onDismissRequest = onExit,
        properties = DialogProperties(usePlatformDefaultWidth = false),
    ) {
        Surface(color = MaterialTheme.colorScheme.background, modifier = Modifier.fillMaxSize()) {
            Box(Modifier.fillMaxSize()) {
                MapCanvas(
                    geofence = null,
                    pickup = if (headingToPickup) trip.pickup else null,
                    dropoff = if (headingToPickup) null else trip.dropoff,
                    driver = from,
                    route = route,
                    modifier = Modifier.fillMaxSize(),
                )

                Column(Modifier.fillMaxSize()) {
                    // Panel atas: tujuan tahap ini, jarak, dan tombol keluar.
                    Surface(color = MaterialTheme.colorScheme.primary) {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .statusBarsPadding()
                                .padding(start = 16.dp, end = 4.dp, top = 10.dp, bottom = 10.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Column(Modifier.weight(1f)) {
                                Text(
                                    text = if (headingToPickup) "Menuju titik jemput" else "Menuju tujuan",
                                    style = MaterialTheme.typography.labelMedium,
                                    color = Color.White.copy(alpha = 0.85f),
                                )
                                Text(
                                    text = targetAddress,
                                    style = MaterialTheme.typography.titleMedium,
                                    color = Color.White,
                                    fontWeight = FontWeight.Bold,
                                    maxLines = 2,
                                )
                                Text(
                                    text = "${Format.km(distanceKm)} · ${Format.minutes(durationMin)}",
                                    style = MaterialTheme.typography.bodySmall,
                                    color = Color.White.copy(alpha = 0.85f),
                                )
                            }
                            IconButton(onClick = onExit, modifier = Modifier.testTag("btn_exit_nav")) {
                                Icon(
                                    imageVector = Icons.Filled.Close,
                                    contentDescription = "Keluar navigasi",
                                    tint = Color.White,
                                )
                            }
                        }
                    }

                    Spacer(Modifier.weight(1f))

                    // Panel bawah: aksi maju dan opsi buka aplikasi peta eksternal.
                    Surface(shadowElevation = 8.dp) {
                        Column(
                            modifier = Modifier
                                .fillMaxWidth()
                                .navigationBarsPadding()
                                .padding(16.dp),
                        ) {
                            if (action != null) {
                                Button(
                                    onClick = onAdvance,
                                    shape = MaterialTheme.shapes.medium,
                                    modifier = Modifier
                                        .fillMaxWidth()
                                        .height(52.dp)
                                        .testTag("btn_nav_advance"),
                                ) {
                                    Text(action, fontWeight = FontWeight.SemiBold)
                                }
                                Spacer(Modifier.height(10.dp))
                            }
                            OutlinedButton(
                                onClick = {
                                    val opened = openExternalNavigation(context, target)
                                    if (!opened) {
                                        Toast.makeText(
                                            context,
                                            "Tidak ada aplikasi peta yang dapat membuka navigasi.",
                                            Toast.LENGTH_SHORT,
                                        ).show()
                                    }
                                },
                                shape = MaterialTheme.shapes.medium,
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .height(52.dp)
                                    .testTag("btn_open_maps"),
                            ) {
                                Icon(Icons.Filled.Navigation, contentDescription = null)
                                Spacer(Modifier.width(8.dp))
                                Text("Buka di Google Maps", fontWeight = FontWeight.SemiBold)
                            }
                        }
                    }
                }
            }
        }
    }
}
