package com.jetamp.taxitalaud.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// DTO wilayah: titik koordinat, geofence Talaud, POI, dan pengumuman.
// Mengikuti kontrak OpenAPI di `api-go/docs/openapi.yaml`.

@Serializable
data class GeoPoint(val lat: Double = 0.0, val lng: Double = 0.0)

@Serializable
data class Bbox(
    @SerialName("min_lat") val minLat: Double = 0.0,
    @SerialName("min_lng") val minLng: Double = 0.0,
    @SerialName("max_lat") val maxLat: Double = 0.0,
    @SerialName("max_lng") val maxLng: Double = 0.0,
)

@Serializable
data class Geofence(
    val name: String = "TALAUD",
    val bbox: Bbox = Bbox(),
    // Setiap cincin polygon: daftar titik [lat, lng].
    val polygons: List<List<List<Double>>> = emptyList(),
    @SerialName("updated_at") val updatedAt: String? = null,
)

@Serializable
data class Poi(
    val id: String = "",
    val name: String = "",
    val category: String = "",
    val island: String = "",
    val address: String = "",
    val lat: Double = 0.0,
    val lng: Double = 0.0,
)

@Serializable
data class PoiPage(val items: List<Poi> = emptyList(), val islands: List<String> = emptyList())

// Hasil geocoding alamat: satu tempat dengan alamat yang dapat dibaca manusia.
// Dipakai agar pengguna memilih lokasi lewat alamat, bukan koordinat.
@Serializable
data class GeoPlace(
    @SerialName("display_name") val displayName: String = "",
    val lat: Double = 0.0,
    val lng: Double = 0.0,
)

@Serializable
data class GeoSearchResponse(val items: List<GeoPlace> = emptyList())

@Serializable
data class Announcement(
    val id: String = "",
    val title: String = "",
    val body: String = "",
    val audience: String = "ALL",
    val severity: String = "INFO",
    val active: Boolean = true,
    @SerialName("published_at") val publishedAt: String? = null,
)

@Serializable
data class AnnouncementPage(val items: List<Announcement> = emptyList())
