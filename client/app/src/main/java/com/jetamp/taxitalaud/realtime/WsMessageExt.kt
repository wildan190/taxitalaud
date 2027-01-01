package com.jetamp.taxitalaud.realtime

import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.data.model.TripResponse
import com.jetamp.taxitalaud.data.model.WsMessage
import kotlinx.serialization.json.Json

// Mengambil objek trip dari payload peristiwa WebSocket (bila ada).
// Dipakai bersama oleh alur penumpang dan driver.
fun WsMessage.tripOrNull(json: Json): Trip? {
    val element = data ?: return null
    runCatching { json.decodeFromJsonElement(TripResponse.serializer(), element) }
        .getOrNull()
        ?.let { return it.trip }
    return runCatching { json.decodeFromJsonElement(Trip.serializer(), element) }.getOrNull()
}
