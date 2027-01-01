package com.jetamp.taxitalaud.realtime

import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.data.model.TripResponse
import com.jetamp.taxitalaud.data.model.WsMessage
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject

// Mengambil objek trip dari payload peristiwa WebSocket (bila ada).
// Dipakai bersama oleh alur penumpang dan driver.
//
// Hanya peristiwa "trip.updated" yang membawa objek trip. Peristiwa lain
// (mis. "trip.offer", "driver.location") memakai skema berbeda; karena decoder
// toleran terhadap kunci tak dikenal dan field punya nilai bawaan, payload itu
// bisa salah ditafsirkan sebagai trip palsu (id kosong, status REQUESTED).
fun WsMessage.tripOrNull(json: Json): Trip? {
    if (type != "trip.updated") return null
    val element = data ?: return null
    runCatching { json.decodeFromJsonElement(TripResponse.serializer(), element) }
        .getOrNull()
        ?.let { return it.trip }
    return runCatching { json.decodeFromJsonElement(Trip.serializer(), element) }.getOrNull()
}

// Mengambil titik lokasi driver dari peristiwa "driver.location".
// Payload: {"driver_id": "...", "point": {"lat": .., "lng": ..}}.
fun WsMessage.driverLocationOrNull(json: Json): GeoPoint? {
    if (type != "driver.location") return null
    val obj = data as? JsonObject ?: return null
    val point = obj["point"] ?: return null
    return runCatching { json.decodeFromJsonElement(GeoPoint.serializer(), point) }.getOrNull()
}
