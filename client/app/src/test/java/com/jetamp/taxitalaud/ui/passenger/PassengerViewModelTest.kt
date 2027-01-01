package com.jetamp.taxitalaud.ui.passenger

import com.jetamp.taxitalaud.MainDispatcherRule
import com.jetamp.taxitalaud.data.model.AnnouncementPage
import com.jetamp.taxitalaud.data.model.CreateTripRequest
import com.jetamp.taxitalaud.data.model.EstimateResponse
import com.jetamp.taxitalaud.data.model.Geofence
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.model.PoiPage
import com.jetamp.taxitalaud.data.model.Quote
import com.jetamp.taxitalaud.data.model.RatingResponse
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.data.model.TripPage
import com.jetamp.taxitalaud.data.model.TripResponse
import com.jetamp.taxitalaud.data.model.WsMessage
import com.jetamp.taxitalaud.data.remote.ApiException
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.platform.LocationProvider
import com.jetamp.taxitalaud.realtime.RealtimeClient
import com.jetamp.taxitalaud.realtime.tripOrNull
import io.mockk.coEvery
import io.mockk.mockk
import io.mockk.slot
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test

// Mesin status alur pemesanan penumpang.
class PassengerViewModelTest {

    @get:Rule
    val mainDispatcherRule = MainDispatcherRule()

    private val json = Json { ignoreUnknownKeys = true }
    private val repo = mockk<TalaudRepository>()
    private val realtime = RealtimeClient("http://localhost:8080/", json)
    private val location = mockk<LocationProvider>(relaxed = true)

    private val bandara = Poi(
        id = "p1", name = "Bandara Melonguane", category = "AIRPORT",
        island = "Karakelang", lat = 4.0068, lng = 126.6729,
    )
    private val pasar = Poi(
        id = "p2", name = "Pasar Melonguane", category = "MARKET",
        island = "Karakelang", lat = 4.0085, lng = 126.6842,
    )

    private fun stubRegion() {
        coEvery { repo.geofence() } returns Geofence(name = "TALAUD")
        coEvery { repo.pois(any(), any()) } returns PoiPage(
            items = listOf(bandara, pasar),
            islands = listOf("Karakelang"),
        )
        coEvery { repo.announcements() } returns AnnouncementPage()
        coEvery { repo.history(any()) } returns TripPage()
    }

    private fun newViewModel() = PassengerViewModel(repo, realtime, location, json)

    @Test
    fun `refresh memuat daftar POI wilayah talaud`() {
        stubRegion()

        val viewModel = newViewModel()

        assertEquals(2, viewModel.state.value.pois.size)
        assertEquals("Bandara Melonguane", viewModel.state.value.pois.first().name)
        assertNull(viewModel.state.value.error)
    }

    @Test
    fun `estimasi terisi setelah memilih titik jemput dan tujuan`() {
        stubRegion()
        coEvery { repo.estimate(any(), any(), any()) } returns EstimateResponse(
            quote = Quote(
                vehicleType = "TAXI", distanceKm = 7.5, durationMin = 15.0, total = 25_000,
            ),
        )
        val viewModel = newViewModel()

        viewModel.selectPickup(bandara)
        viewModel.selectDropoff(pasar)
        viewModel.estimate()

        assertEquals(25_000L, viewModel.state.value.estimate?.quote?.total)
        assertEquals(7.5, viewModel.state.value.estimate?.quote?.distanceKm ?: 0.0, 0.001)
    }

    @Test
    fun `book membuat trip aktif`() {
        stubRegion()
        coEvery { repo.estimate(any(), any(), any()) } returns EstimateResponse(
            quote = Quote(vehicleType = "TAXI", distanceKm = 7.5, durationMin = 15.0, total = 25_000),
        )
        coEvery { repo.createTrip(any(), any()) } returns TripResponse(
            trip = Trip(
                id = "t1", status = "REQUESTED", vehicleType = "TAXI",
                pickupAddress = "Bandara Melonguane", dropoffAddress = "Pasar Melonguane",
                distanceKm = 7.5, fareIdr = 25_000,
            ),
        )
        val viewModel = newViewModel()

        viewModel.selectPickup(bandara)
        viewModel.selectDropoff(pasar)
        viewModel.book()

        assertEquals("t1", viewModel.state.value.activeTrip?.id)
        assertEquals("REQUESTED", viewModel.state.value.activeTrip?.status)
        assertNull(viewModel.state.value.error)
    }

    @Test
    fun `metode pembayaran aktif dipilih lalu dikirim saat memesan`() {
        stubRegion()
        coEvery { repo.estimate(any(), any(), any()) } returns EstimateResponse(
            quote = Quote(vehicleType = "TAXI", distanceKm = 7.5, durationMin = 15.0, total = 25_000),
            paymentMethods = listOf("CASH", "MIDTRANS"),
        )
        val requestSlot = slot<CreateTripRequest>()
        coEvery { repo.createTrip(capture(requestSlot), any()) } returns TripResponse(
            trip = Trip(
                id = "t1", status = "REQUESTED", vehicleType = "TAXI",
                paymentMethod = "MIDTRANS", fareIdr = 25_000,
            ),
        )
        val viewModel = newViewModel()

        viewModel.selectPickup(bandara)
        viewModel.selectDropoff(pasar)
        viewModel.estimate()
        // Default memakai metode aktif pertama dari server.
        assertEquals("CASH", viewModel.state.value.paymentMethod)

        viewModel.setPaymentMethod("MIDTRANS")
        viewModel.book()

        assertEquals("MIDTRANS", requestSlot.captured.paymentMethod)
        assertEquals("MIDTRANS", viewModel.state.value.activeTrip?.paymentMethod)
    }

    @Test
    fun `titik di luar talaud menampilkan galat geofence`() {
        coEvery { repo.geofence() } throws ApiException(
            ApiException.OUTSIDE_GEOFENCE,
            "Titik berada di luar wilayah Talaud.",
            422,
        )

        val viewModel = newViewModel()

        assertEquals("Titik berada di luar wilayah Talaud.", viewModel.state.value.error)
        assertNull(viewModel.state.value.geofence)
    }

    @Test
    fun `perjalanan selesai tanpa nilai memicu dialog penilaian`() {
        stubRegion()
        coEvery { repo.history(any()) } returns TripPage(
            items = listOf(Trip(id = "t9", status = "COMPLETED", vehicleType = "TAXI", fareIdr = 30_000)),
        )

        val viewModel = newViewModel()

        assertEquals("t9", viewModel.state.value.pendingRating?.id)
    }

    @Test
    fun `submitRating mengirim penilaian dan memperbarui riwayat`() {
        stubRegion()
        coEvery { repo.history(any()) } returns TripPage(
            items = listOf(Trip(id = "t9", status = "COMPLETED", vehicleType = "TAXI", driverName = "Driver Contoh")),
        )
        coEvery { repo.rateTrip("t9", 5, "Mantap") } returns RatingResponse(
            tripId = "t9", score = 5, comment = "Mantap", driverId = "d1",
            driverRating = 4.8, driverRatingCount = 12,
        )

        val viewModel = newViewModel()
        viewModel.submitRating(5, "Mantap")

        assertEquals(5, viewModel.state.value.history.first { it.id == "t9" }.rating)
        assertEquals("Mantap", viewModel.state.value.history.first { it.id == "t9" }.ratingComment)
        assertNull(viewModel.state.value.pendingRating)
    }

    @Test
    fun `tripOrNull mengekstrak trip dari payload websocket`() {
        val raw = """
            {"type":"trip.updated","trip_id":"t1","data":
            {"id":"t1","status":"IN_PROGRESS","vehicle_type":"TAXI",
            "pickup":{"lat":4.0,"lng":126.6},"dropoff":{"lat":4.1,"lng":126.7}}}
        """.trimIndent()
        val message = json.decodeFromString(WsMessage.serializer(), raw)

        val trip = message.tripOrNull(json)

        assertNotNull(trip)
        assertEquals("t1", trip?.id)
        assertEquals("IN_PROGRESS", trip?.status)
    }
}
