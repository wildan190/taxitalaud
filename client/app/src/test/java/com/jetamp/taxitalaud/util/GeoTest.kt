package com.jetamp.taxitalaud.util

import com.jetamp.taxitalaud.data.model.GeoPoint
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

// Geofence Talaud: bbox resmi lat 3.63–5.60, lng 126.55–127.17.
class GeoTest {

    @Test
    fun `jarak melonguane ke beo sekitar 30 km`() {
        val melonguane = GeoPoint(4.0068, 126.6729)
        val beo = GeoPoint(4.2167, 126.7833)
        val km = distanceKm(melonguane, beo)
        assertTrue("jarak wajar: $km", km in 20.0..40.0)
    }

    @Test
    fun `jarak titik yang sama nol`() {
        assertEquals(0.0, distanceKm(TALAUD_CENTER, TALAUD_CENTER), 0.0001)
    }

    @Test
    fun `titik di melonguane berada di dalam bbox talaud`() {
        assertTrue(
            insideBbox(GeoPoint(4.0085, 126.6842), 3.63, 126.55, 5.60, 127.17),
        )
    }

    @Test
    fun `titik di manado berada di luar bbox talaud`() {
        assertFalse(
            insideBbox(GeoPoint(1.4748, 124.8421), 3.63, 126.55, 5.60, 127.17),
        )
    }

    @Test
    fun `pusat talaud berada di dalam bbox`() {
        assertTrue(insideBbox(TALAUD_CENTER, 3.63, 126.55, 5.60, 127.17))
    }
}
