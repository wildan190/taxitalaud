package com.jetamp.taxitalaud.ui.components

import android.content.Context
import android.graphics.drawable.Drawable
import android.graphics.drawable.GradientDrawable
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Geofence
import org.osmdroid.config.Configuration
import org.osmdroid.tileprovider.tilesource.TileSourceFactory
import org.osmdroid.util.BoundingBox
import org.osmdroid.views.MapView
import org.osmdroid.views.overlay.Marker
import org.osmdroid.views.overlay.Polygon
import org.osmdroid.views.overlay.Polyline
import org.osmdroid.util.GeoPoint as OsmPoint
import java.io.File

private val PickupColor = Color(0xFF1565C0)
private val DropoffColor = Color(0xFFC62828)
private val DriverColor = Color(0xFFEF6C00)
private val RouteColor = Color(0xFF1A73E8)

// Batas wilayah Kabupaten Kepulauan Talaud (dipakai bila geofence belum dimuat).
private const val DEFAULT_MIN_LAT = 3.63
private const val DEFAULT_MIN_LNG = 126.55
private const val DEFAULT_MAX_LAT = 5.60
private const val DEFAULT_MAX_LNG = 127.17

// Kuota cache ubin: cukup besar agar area yang pernah dibuka tersimpan lama.
// Trade-off: memakai ruang penyimpanan perangkat lebih banyak, namun peta
// tetap tampil saat sinyal hilang. Ubin lama ditrim otomatis saat melewati batas.
private const val TILE_CACHE_MAX_BYTES = 200L * 1024 * 1024
private const val TILE_CACHE_TRIM_BYTES = 150L * 1024 * 1024
// Masa berlaku ubin dibuat panjang (30 hari) agar tidak cepat kedaluwarsa offline.
private const val TILE_CACHE_TTL_MS = 30L * 24 * 60 * 60 * 1000

// Peta berbasis ubin OpenStreetMap melalui osmdroid: gratis dan tanpa API key.
// Menggambar polygon geofence Talaud beserta penanda jemput, tujuan, posisi
// driver, dan garis rute perjalanan, lalu memusatkan kamera pada seluruh objek.
// Ubin yang pernah dibuka disimpan di cache aplikasi sehingga area tersebut
// tetap tampil saat sinyal hilang (cache tidak diunduh massal, hanya hasil
// penelusuran pengguna).
@Composable
fun MapCanvas(
    geofence: Geofence?,
    pickup: GeoPoint?,
    dropoff: GeoPoint?,
    driver: GeoPoint?,
    modifier: Modifier = Modifier,
    route: List<GeoPoint> = emptyList(),
) {
    val context = LocalContext.current
    val mapView = remember { createMapView(context) }

    DisposableEffect(mapView) {
        mapView.onResume()
        onDispose {
            mapView.onPause()
            mapView.onDetach()
        }
    }

    // Kunci isi peta: penggambaran ulang hanya saat data berubah, sehingga
    // kamera tidak ter-reset ketika pengguna sedang menggeser peta.
    val renderKey = "$geofence|$pickup|$dropoff|$driver|$route"

    AndroidView(
        factory = { mapView },
        modifier = modifier.clip(RoundedCornerShape(12.dp)),
        update = { view ->
            if (view.tag != renderKey) {
                view.tag = renderKey
                renderMap(view, geofence, pickup, dropoff, driver, route)
            }
        },
    )
}

// Menyiapkan MapView osmdroid: tile OpenStreetMap, cache besar & tahan lama di
// direktori aplikasi, dan identitas User-Agent sesuai kebijakan penggunaan
// ubin OSM. Konfigurasi cache membuat peta berfungsi luring untuk area yang
// pernah dibuka.
internal fun createMapView(context: Context): MapView {
    val config = Configuration.getInstance()
    config.load(context, context.getSharedPreferences("osmdroid", Context.MODE_PRIVATE))
    config.userAgentValue = context.packageName
    val baseDir = File(context.cacheDir, "osmdroid").apply { mkdirs() }
    config.osmdroidBasePath = baseDir
    config.osmdroidTileCache = File(baseDir, "tiles")
    // Cache ubin permanen: kuota besar, trim saat melewati batas, masa berlaku panjang.
    config.setTileFileSystemCacheMaxBytes(TILE_CACHE_MAX_BYTES)
    config.setTileFileSystemCacheTrimBytes(TILE_CACHE_TRIM_BYTES)
    config.setExpirationOverrideDuration(TILE_CACHE_TTL_MS)

    return MapView(context).apply {
        setTileSource(TileSourceFactory.MAPNIK)
        setMultiTouchControls(true)
    }
}

// Menggambar ulang seluruh overlay geofence, rute, dan penanda pada peta.
private fun renderMap(
    mapView: MapView,
    geofence: Geofence?,
    pickup: GeoPoint?,
    dropoff: GeoPoint?,
    driver: GeoPoint?,
    route: List<GeoPoint>,
) {
    mapView.overlays.clear()
    val focusPoints = mutableListOf<OsmPoint>()

    geofence?.polygons?.forEach { ring ->
        if (ring.size >= 3) {
            val points: List<OsmPoint> = ring.map { OsmPoint(it[0], it[1]) }
            val polygon = Polygon(mapView).apply {
                setPoints(points)
                fillPaint.color = 0x332E7D32
                outlinePaint.color = 0xFF2E7D32.toInt()
                outlinePaint.strokeWidth = 2f
            }
            mapView.overlays.add(polygon)
            // Polygon geofence sengaja TIDAK ikut menentukan fokus kamera: bila
            // seluruh titiknya dipakai, kamera akan selalu menampilkan seantero
            // Talaud sehingga tidak pernah bergerak ke titik jemput/driver.
            // Geofence hanya jadi overlay; bbox-nya dipakai sebagai cadangan saat
            // peta benar-benar kosong (lihat fitToContent).
        }
    }

    // Garis rute perjalanan digambar sebelum penanda agar penanda tetap di atas.
    if (route.size >= 2) {
        val routePoints: List<OsmPoint> = route.map { OsmPoint(it.lat, it.lng) }
        val polyline = Polyline(mapView).apply {
            setPoints(routePoints)
            outlinePaint.color = RouteColor.toArgb()
            outlinePaint.strokeWidth = 8f
        }
        mapView.overlays.add(polyline)
        focusPoints.addAll(routePoints)
    }

    pickup?.let {
        mapView.overlays.add(buildMarker(mapView, it, PickupColor.toArgb(), "Jemput"))
        focusPoints.add(OsmPoint(it.lat, it.lng))
    }
    dropoff?.let {
        mapView.overlays.add(buildMarker(mapView, it, DropoffColor.toArgb(), "Tujuan"))
        focusPoints.add(OsmPoint(it.lat, it.lng))
    }
    driver?.let {
        mapView.overlays.add(buildMarker(mapView, it, DriverColor.toArgb(), "Driver"))
        focusPoints.add(OsmPoint(it.lat, it.lng))
    }

    mapView.invalidate()
    fitToContent(mapView, focusPoints, geofence)
}

// Memusatkan kamera pada geofence/penanda; jatuh ke bbox Talaud bila kosong.
private fun fitToContent(mapView: MapView, focusPoints: List<OsmPoint>, geofence: Geofence?) {
    val box: BoundingBox? = when {
        focusPoints.size >= 2 -> BoundingBox.fromGeoPoints(focusPoints)
        focusPoints.isEmpty() && geofence != null && geofence.bbox.maxLat != 0.0 ->
            BoundingBox(geofence.bbox.maxLat, geofence.bbox.maxLng, geofence.bbox.minLat, geofence.bbox.minLng)
        focusPoints.isEmpty() ->
            BoundingBox(DEFAULT_MAX_LAT, DEFAULT_MAX_LNG, DEFAULT_MIN_LAT, DEFAULT_MIN_LNG)
        else -> null
    }

    mapView.post {
        if (box != null) {
            mapView.zoomToBoundingBox(box, false, 48)
        } else {
            mapView.controller.setZoom(14.0)
            mapView.controller.setCenter(focusPoints.first())
        }
    }
}

// Penanda bulat berwarna dengan garis tepi putih.
private fun buildMarker(mapView: MapView, point: GeoPoint, color: Int, title: String): Marker =
    Marker(mapView).apply {
        position = OsmPoint(point.lat, point.lng)
        icon = dotDrawable(mapView.context, color)
        setAnchor(Marker.ANCHOR_CENTER, Marker.ANCHOR_CENTER)
        this.title = title
    }

private fun dotDrawable(context: Context, color: Int): Drawable {
    val density = context.resources.displayMetrics.density
    val diameter = (16 * density).toInt()
    return GradientDrawable().apply {
        shape = GradientDrawable.OVAL
        setColor(color)
        setStroke((2 * density).toInt(), android.graphics.Color.WHITE)
        setSize(diameter, diameter)
    }
}

// Keterangan warna penanda peta.
@Composable
fun MapLegend(modifier: Modifier = Modifier) {
    Row(modifier = modifier, verticalAlignment = Alignment.CenterVertically) {
        LegendDot(PickupColor, "Jemput", MaterialTheme.colorScheme)
        Spacer(Modifier.width(12.dp))
        LegendDot(DropoffColor, "Tujuan", MaterialTheme.colorScheme)
        Spacer(Modifier.width(12.dp))
        LegendDot(DriverColor, "Driver", MaterialTheme.colorScheme)
    }
}

@Composable
private fun LegendDot(color: Color, label: String, scheme: androidx.compose.material3.ColorScheme) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Box(Modifier.size(10.dp).clip(CircleShape).background(color))
        Spacer(Modifier.width(4.dp))
        Text(label, style = MaterialTheme.typography.labelMedium, color = scheme.onSurfaceVariant)
    }
}
