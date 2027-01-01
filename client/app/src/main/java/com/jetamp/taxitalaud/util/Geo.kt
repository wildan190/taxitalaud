package com.jetamp.taxitalaud.util

import com.jetamp.taxitalaud.data.model.GeoPoint
import kotlin.math.asin
import kotlin.math.cos
import kotlin.math.min
import kotlin.math.pow
import kotlin.math.sin
import kotlin.math.sqrt

// Jarak lingkaran besar (haversine) dalam kilometer antara dua titik.
fun distanceKm(a: GeoPoint, b: GeoPoint): Double {
    val earthRadiusKm = 6371.0
    val dLat = Math.toRadians(b.lat - a.lat)
    val dLng = Math.toRadians(b.lng - a.lng)
    val lat1 = Math.toRadians(a.lat)
    val lat2 = Math.toRadians(b.lat)
    val h = sin(dLat / 2).pow(2) + cos(lat1) * cos(lat2) * sin(dLng / 2).pow(2)
    return 2 * earthRadiusKm * asin(min(1.0, sqrt(h)))
}

// Titik tengah sederhana antara dua koordinat (untuk memusatkan peta).
fun midpoint(a: GeoPoint, b: GeoPoint): GeoPoint =
    GeoPoint((a.lat + b.lat) / 2.0, (a.lng + b.lng) / 2.0)

// Apakah `point` berada di dalam bbox wilayah Talaud.
fun insideBbox(point: GeoPoint, minLat: Double, minLng: Double, maxLat: Double, maxLng: Double): Boolean =
    point.lat in minLat..maxLat && point.lng in minLng..maxLng

// Mengubah geometri rute dari server (daftar pasangan [lat, lng]) menjadi
// daftar titik peta. Titik yang tidak lengkap diabaikan.
fun List<List<Double>>.toGeoPoints(): List<GeoPoint> =
    mapNotNull { pair -> if (pair.size >= 2) GeoPoint(pair[0], pair[1]) else null }

// Pusat default Talaud (Melonguane) bila lokasi perangkat belum tersedia.
val TALAUD_CENTER = GeoPoint(4.0083, 126.6833)
