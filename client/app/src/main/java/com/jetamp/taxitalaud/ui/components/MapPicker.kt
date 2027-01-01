package com.jetamp.taxitalaud.ui.components

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.util.TALAUD_CENTER
import org.osmdroid.events.MapListener
import org.osmdroid.events.ScrollEvent
import org.osmdroid.events.ZoomEvent
import org.osmdroid.views.MapView
import org.osmdroid.util.GeoPoint as OsmPoint

// Peta pemilih titik: pin tetap di tengah layar, pengguna menggeser peta untuk
// menempatkan pin pada lokasi yang diinginkan. Koordinat di pusat peta
// dilaporkan lewat onCenterChanged setiap kali peta digeser/di-zoom.
// `focus` + `focusKey` memindahkan kamera ke titik tertentu (mis. saat pengguna
// memilih hasil pencarian alamat); `focusKey` harus berubah agar peta bergerak.
@Composable
fun MapPickerMap(
    initial: GeoPoint?,
    modifier: Modifier = Modifier,
    focus: GeoPoint? = null,
    focusKey: Long = 0L,
    onCenterChanged: (GeoPoint) -> Unit,
) {
    val context = LocalContext.current
    val mapView = remember { createMapView(context) }
    val start = initial ?: TALAUD_CENTER

    DisposableEffect(mapView) {
        val listener = object : MapListener {
            override fun onScroll(event: ScrollEvent): Boolean {
                reportCenter(mapView, onCenterChanged)
                return true
            }

            override fun onZoom(event: ZoomEvent): Boolean {
                reportCenter(mapView, onCenterChanged)
                return true
            }
        }
        mapView.addMapListener(listener)
        mapView.onResume()
        onDispose {
            mapView.removeMapListener(listener)
            mapView.onPause()
            mapView.onDetach()
        }
    }

    Box(modifier) {
        AndroidView(
            factory = {
                mapView.apply {
                    controller.setZoom(15.0)
                    controller.setCenter(OsmPoint(start.lat, start.lng))
                    post { reportCenter(this, onCenterChanged) }
                }
            },
            update = { view ->
                if (focus != null && view.tag != focusKey) {
                    view.tag = focusKey
                    view.controller.animateTo(OsmPoint(focus.lat, focus.lng))
                }
            },
            modifier = Modifier.fillMaxSize(),
        )

        // Ujung bawah ikon digeser setengah tinggi agar tepat menunjuk titik pusat.
        Icon(
            imageVector = Icons.Filled.LocationOn,
            contentDescription = "Pin lokasi",
            tint = Orange,
            modifier = Modifier
                .align(Alignment.Center)
                .offset(y = (-26).dp)
                .size(52.dp),
        )
    }
}

// Melaporkan koordinat pusat peta saat ini ke pemanggil.
private fun reportCenter(mapView: MapView, onCenterChanged: (GeoPoint) -> Unit) {
    val center = mapView.mapCenter ?: return
    onCenterChanged(GeoPoint(center.latitude, center.longitude))
}
