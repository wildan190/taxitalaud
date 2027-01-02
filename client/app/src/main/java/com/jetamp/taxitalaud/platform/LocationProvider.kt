package com.jetamp.taxitalaud.platform

import android.Manifest
import android.annotation.SuppressLint
import android.content.Context
import android.content.pm.PackageManager
import android.location.Location
import android.location.LocationManager
import androidx.core.content.ContextCompat
import com.jetamp.taxitalaud.data.model.GeoPoint
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withTimeoutOrNull
import kotlin.coroutines.resume

// Pembaca lokasi perangkat memakai LocationManager bawaan Android (tanpa
// layanan pihak ketiga) sehingga aplikasi tetap berjalan di perangkat hemat
// data / tanpa Google Play Services.
class LocationProvider(private val context: Context) {

    fun hasPermission(): Boolean {
        val fine = ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_FINE_LOCATION)
        val coarse = ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_COARSE_LOCATION)
        return fine == PackageManager.PERMISSION_GRANTED || coarse == PackageManager.PERMISSION_GRANTED
    }

    // Lokasi terakhir yang diketahui (bila izin diberikan), atau null.
    fun lastKnown(): GeoPoint? = bestLastKnown()?.let { GeoPoint(it.latitude, it.longitude) }

    // Titik lokasi terkini untuk dipakai aplikasi. Memakai cache bila masih baru;
    // bila cache kosong atau kedaluwarsa, minta satu pembaruan segar dari GPS
    // atau jaringan supaya tidak jatuh ke titik tengah peta.
    suspend fun current(
        maxCacheAgeMillis: Long = CACHE_MAX_AGE_MS,
        timeoutMillis: Long = REQUEST_TIMEOUT_MS,
    ): GeoPoint? {
        val cached = bestLastKnown()
        if (cached != null && System.currentTimeMillis() - cached.time <= maxCacheAgeMillis) {
            return GeoPoint(cached.latitude, cached.longitude)
        }
        val fresh = if (hasPermission()) requestFresh(timeoutMillis) else null
        return (fresh ?: cached)?.let { GeoPoint(it.latitude, it.longitude) }
    }

    @SuppressLint("MissingPermission")
    private fun bestLastKnown(): Location? {
        if (!hasPermission()) return null
        val manager = context.getSystemService(Context.LOCATION_SERVICE) as? LocationManager ?: return null
        val providers = listOf(
            LocationManager.GPS_PROVIDER,
            LocationManager.NETWORK_PROVIDER,
            LocationManager.PASSIVE_PROVIDER,
        )
        var best: Location? = null
        for (provider in providers) {
            val location = runCatching { manager.getLastKnownLocation(provider) }.getOrNull() ?: continue
            val currentBest = best
            if (currentBest == null || location.time > currentBest.time) best = location
        }
        return best
    }

    // Meminta satu pembaruan lokasi segar dari provider yang aktif.
    @SuppressLint("MissingPermission")
    private suspend fun requestFresh(timeoutMillis: Long): Location? {
        val manager = context.getSystemService(Context.LOCATION_SERVICE) as? LocationManager ?: return null
        val providers = listOf(LocationManager.GPS_PROVIDER, LocationManager.NETWORK_PROVIDER)
        for (provider in providers) {
            if (!manager.isProviderEnabled(provider)) continue
            val location = withTimeoutOrNull(timeoutMillis) { awaitCurrent(manager, provider) }
            if (location != null) return location
        }
        return null
    }

    @SuppressLint("MissingPermission")
    private suspend fun awaitCurrent(manager: LocationManager, provider: String): Location? =
        suspendCancellableCoroutine { continuation ->
            val executor = ContextCompat.getMainExecutor(context)
            runCatching {
                manager.getCurrentLocation(provider, null, executor) { location ->
                    if (continuation.isActive) continuation.resume(location)
                }
            }.onFailure {
                if (continuation.isActive) continuation.resume(null)
            }
        }

    private companion object {
        // Cache dianggap masih layak sampai 5 menit agar tidak menunggu GPS terus.
        const val CACHE_MAX_AGE_MS = 5 * 60 * 1000L
        const val REQUEST_TIMEOUT_MS = 8_000L
    }
}
