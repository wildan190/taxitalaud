package com.jetamp.taxitalaud.ui.driver

import com.jetamp.taxitalaud.MainDispatcherRule
import com.jetamp.taxitalaud.data.model.Driver
import com.jetamp.taxitalaud.data.model.EarningsResponse
import com.jetamp.taxitalaud.data.model.Offer
import com.jetamp.taxitalaud.data.model.OfferPage
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.data.model.TripPage
import com.jetamp.taxitalaud.data.model.TripResponse
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.platform.LocationProvider
import com.jetamp.taxitalaud.realtime.RealtimeClient
import io.mockk.coEvery
import io.mockk.mockk
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test

// Mesin status alur driver: online/offline, terima order, perbarui status trip.
class DriverViewModelTest {

    @get:Rule
    val mainDispatcherRule = MainDispatcherRule()

    private val json = Json { ignoreUnknownKeys = true }
    private val repo = mockk<TalaudRepository>()
    private val realtime = RealtimeClient("http://localhost:8080/", json)
    private val location = mockk<LocationProvider>(relaxed = true)

    private val approvedDriver = Driver(
        userId = "d1", fullName = "Driver Taksi Contoh", phone = "+6281200000002",
        licenseNumber = "SIM-0001", vehicleType = "TAXI", vehiclePlate = "DB 1234 XA",
        status = "APPROVED", isOnline = false, rating = 4.9, totalTrips = 12,
    )
    private val offer = Offer(
        tripId = "t1", driverId = "d1", vehicleType = "TAXI",
        passengerName = "Penumpang Contoh",
        pickupAddress = "Bandara Melonguane", dropoffAddress = "Pasar Melonguane",
        distanceKm = 6.0, fareIdr = 30_000, driverDistanceKm = 1.2,
    )

    private fun stubDriver(offers: List<Offer> = emptyList()) {
        coEvery { repo.driverMe() } returns approvedDriver
        coEvery { repo.driverOffers() } returns OfferPage(items = offers)
        coEvery { repo.earnings(any()) } returns EarningsResponse(
            date = "2026-12-31", totalTrips = 3, totalFareIdr = 150_000,
            completedTrips = 3, cancelledTrips = 0,
        )
        coEvery { repo.driverHistory(any()) } returns TripPage()
    }

    @Test
    fun `urutan status driver benar`() {
        assertEquals("DRIVER_ARRIVING", DriverViewModel.nextStatus("DRIVER_ASSIGNED"))
        assertEquals("IN_PROGRESS", DriverViewModel.nextStatus("DRIVER_ARRIVING"))
        assertEquals("COMPLETED", DriverViewModel.nextStatus("IN_PROGRESS"))
        assertNull(DriverViewModel.nextStatus("COMPLETED"))
        assertNull(DriverViewModel.nextStatus("REQUESTED"))
    }

    @Test
    fun `label aksi mengikuti status trip`() {
        assertEquals("Mulai menuju lokasi", DriverViewModel.actionLabel("DRIVER_ASSIGNED"))
        assertEquals("Mulai perjalanan", DriverViewModel.actionLabel("DRIVER_ARRIVING"))
        assertEquals("Turunkan penumpang", DriverViewModel.actionLabel("IN_PROGRESS"))
        assertNull(DriverViewModel.actionLabel("COMPLETED"))
    }

    @Test
    fun `refresh memuat profil driver dan pendapatan`() {
        stubDriver()

        val viewModel = DriverViewModel(repo, realtime, location, json)

        assertEquals("Driver Taksi Contoh", viewModel.state.value.driver?.fullName)
        assertEquals("APPROVED", viewModel.state.value.driver?.status)
        assertEquals(false, viewModel.state.value.online)
        assertEquals(150_000L, viewModel.state.value.earnings?.totalFareIdr)
    }

    @Test
    fun `menerima tawaran membuat trip aktif dan menghapus tawaran`() {
        stubDriver(offers = listOf(offer))
        coEvery { repo.acceptOffer("t1") } returns TripResponse(
            trip = Trip(id = "t1", status = "DRIVER_ASSIGNED", vehicleType = "TAXI"),
        )
        val viewModel = DriverViewModel(repo, realtime, location, json)

        viewModel.acceptOffer("t1")

        assertEquals("t1", viewModel.state.value.activeTrip?.id)
        assertEquals("DRIVER_ASSIGNED", viewModel.state.value.activeTrip?.status)
        assertTrue(viewModel.state.value.offers.isEmpty())
    }

    @Test
    fun `ganti akun mengosongkan order akun sebelumnya`() {
        stubDriver(offers = listOf(offer))
        coEvery { repo.acceptOffer("t1") } returns TripResponse(
            trip = Trip(id = "t1", status = "DRIVER_ASSIGNED", vehicleType = "TAXI"),
        )
        val viewModel = DriverViewModel(repo, realtime, location, json)
        viewModel.bindUser("user-budi")
        viewModel.acceptOffer("t1")
        assertEquals("t1", viewModel.state.value.activeTrip?.id)

        // Driver lain masuk: order akun sebelumnya tidak boleh ikut tampil.
        stubDriver()
        viewModel.bindUser("user-andi")

        assertNull(viewModel.state.value.activeTrip)
        assertTrue(viewModel.state.value.offers.isEmpty())
    }
}
