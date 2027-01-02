package com.jetamp.taxitalaud.ui.passenger

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.jetamp.taxitalaud.data.model.CreateTripRequest
import com.jetamp.taxitalaud.data.model.GeoPlace
import com.jetamp.taxitalaud.data.model.GeoPoint
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.repo.TalaudRepository
import com.jetamp.taxitalaud.di.AppGraph
import com.jetamp.taxitalaud.platform.LocationProvider
import com.jetamp.taxitalaud.realtime.RealtimeClient
import com.jetamp.taxitalaud.util.TALAUD_CENTER
import com.jetamp.taxitalaud.util.toGeoPoints
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.json.Json
import java.util.UUID

// Mengatur alur pemesanan penumpang: pilih titik, estimasi tarif, pesan, lacak.
// Logika pendukung dipisah agar tiap berkas fokus satu tanggung jawab:
// pelacakan realtime di PassengerTripTracking, pembayaran di PassengerPaymentFlow,
// dan penilaian di PassengerRatingFlow. State layar ada di PassengerUiState.
class PassengerViewModel(
    internal val repo: TalaudRepository = AppGraph.container.repository,
    internal val realtime: RealtimeClient = AppGraph.container.realtime,
    internal val location: LocationProvider = AppGraph.container.location,
    internal val json: Json = AppGraph.container.json,
) : ViewModel() {

    internal val uiState = MutableStateFlow(PassengerUiState())
    val state: StateFlow<PassengerUiState> = uiState.asStateFlow()

    // Trip yang sengaja dilewati penumpang agar tak ditawarkan lagi pada sesi ini.
    internal val dismissedRatings = mutableSetOf<String>()

    // Trip yang geometri rutenya sudah diminta agar tidak berulang saat pembaruan realtime.
    internal var routeForTrip: String? = null

    // Id pengguna yang state-nya sedang ditampilkan. ViewModel ini bersifat
    // activity-scoped (dipakai ulang lintas login), jadi tanpa pengikatan ini
    // pesanan akun sebelumnya akan bocor ke akun berikutnya.
    private var boundUserId: String? = null

    init {
        observeRealtime()
        refresh()
        loadWallet()
        loadProfile()
    }

    // Mengikat state ke pengguna aktif. Bila id berubah (mis. logout lalu masuk
    // dengan akun lain), state lama dibersihkan dan dimuat ulang sehingga pesanan
    // atau riwayat pengguna sebelumnya tidak pernah tampil untuk pengguna baru.
    fun bindUser(userId: String) {
        if (boundUserId == userId) return
        val firstBind = boundUserId == null
        boundUserId = userId
        // Pengikatan pertama: init sudah memuat data untuk sesi yang sama.
        if (firstBind) return
        routeForTrip = null
        dismissedRatings.clear()
        uiState.value = PassengerUiState()
        refresh()
        loadWallet()
        loadProfile()
    }

    // Memuat geofence, daftar POI, pengumuman, dan riwayat perjalanan.
    fun refresh() {
        viewModelScope.launch {
            uiState.update { it.copy(loading = true, error = null) }
            // POI dimuat sendiri agar kegagalan sumber lain (pengumuman/riwayat)
            // tidak ikut mengosongkan daftar lokasi di layar pemilihan titik.
            runCatching { repo.pois() }.onSuccess { pois ->
                uiState.update { it.copy(pois = pois.items, islands = pois.islands) }
            }
            runCatching {
                val geofence = repo.geofence()
                val announcements = repo.announcements()
                val history = repo.history()
                Triple(geofence, announcements, history)
            }.onSuccess { (geofence, announcements, history) ->
                uiState.update {
                    it.copy(
                        loading = false,
                        geofence = geofence,
                        announcements = announcements.items,
                        history = history.items,
                        pendingRating = it.pendingRating ?: firstUnrated(history.items, dismissedRatings),
                    )
                }
            }.onFailure { fail(it) }
        }
    }

    // Memuat profil akun (email, telepon, status) untuk halaman Akun. Kegagalan
    // tidak dilaporkan sebagai galat global: halaman Akun tetap tampil memakai
    // data sesi yang tersimpan di perangkat.
    fun loadProfile() {
        viewModelScope.launch {
            runCatching { repo.me() }
                .onSuccess { me -> uiState.update { it.copy(profile = me) } }
        }
    }

    fun selectPickup(poi: Poi) {
        uiState.update {
            it.copy(
                pickup = GeoPoint(poi.lat, poi.lng),
                pickupLabel = poi.name,
                route = emptyList(),
                error = null,
            )
        }
        // Titik lengkap: langsung hitung ulang tarif agar penumpang tahu harga
        // sebelum menekan tombol pesan.
        autoEstimate()
    }

    fun selectDropoff(poi: Poi) {
        uiState.update {
            it.copy(
                dropoff = GeoPoint(poi.lat, poi.lng),
                dropoffLabel = poi.name,
                route = emptyList(),
                error = null,
            )
        }
        autoEstimate()
    }

    // Menyimpan detail alamat tujuan yang diketik penumpang (patokan, dll.).
    fun setDropoffDetail(text: String) {
        uiState.update { it.copy(dropoffDetail = text) }
    }

    // Menetapkan titik jemput dari hasil pemilihan di peta/alamat. Label yang
    // disimpan adalah alamat yang dapat dibaca manusia, bukan koordinat.
    fun setPickup(point: GeoPoint, address: String) {
        if (point.lat == 0.0 && point.lng == 0.0) {
            uiState.update { it.copy(error = "Titik jemput tidak valid.") }
            return
        }
        uiState.update {
            it.copy(
                pickup = point,
                pickupLabel = address.ifBlank { "Titik jemput" },
                route = emptyList(),
                error = null,
            )
        }
        autoEstimate()
    }

    // Menetapkan titik tujuan dari hasil pemilihan di peta/alamat.
    fun setDropoff(point: GeoPoint, address: String) {
        if (point.lat == 0.0 && point.lng == 0.0) {
            uiState.update { it.copy(error = "Titik tujuan tidak valid.") }
            return
        }
        uiState.update {
            it.copy(
                dropoff = point,
                dropoffLabel = address.ifBlank { "Titik tujuan" },
                route = emptyList(),
                error = null,
            )
        }
        autoEstimate()
    }

    // Pencarian alamat (geocoding). Mengembalikan daftar tempat yang dapat dipilih.
    suspend fun searchAddress(query: String): List<GeoPlace> =
        runCatching { repo.geoSearch(query) }.getOrDefault(emptyList())

    // Menamai sebuah titik menjadi alamat (reverse geocoding) untuk pengisian otomatis.
    suspend fun reverseAddress(point: GeoPoint): String =
        runCatching { repo.geoReverse(point).displayName }.getOrDefault("")

    // Memakai titik GPS perangkat saat ini sebagai titik jemput.
    fun useMyLocationAsPickup() {
        viewModelScope.launch {
            val point = location.current()
            uiState.update {
                it.copy(
                    pickup = point ?: TALAUD_CENTER,
                    pickupLabel = if (point != null) "Lokasi saya" else "Pusat Melonguane",
                    route = emptyList(),
                    error = null,
                )
            }
            autoEstimate()
        }
    }

    // Mengisi titik jemput dengan lokasi GPS perangkat saat layar penumpang
    // dibuka, selama penumpang belum memilih titik sendiri. Ini membuat peta
    // dan tarif langsung memakai posisi pengguna, bukan pusat kota.
    fun applyDeviceLocationIfAvailable() {
        if (uiState.value.pickup != null) return
        viewModelScope.launch {
            val point = location.current() ?: return@launch
            uiState.update {
                if (it.pickup != null) it
                else it.copy(pickup = point, pickupLabel = "Lokasi saya", error = null)
            }
            autoEstimate()
        }
    }

    fun setVehicleType(type: String) {
        uiState.update {
            it.copy(vehicleType = type, route = emptyList(), voucherPreview = null)
        }
        // Layanan berganti: tarif ikut dihitung ulang agar harga selalu terlihat.
        autoEstimate()
    }

    // Menetapkan metode pembayaran pilihan penumpang.
    fun setPaymentMethod(method: String) {
        uiState.update { it.copy(paymentMethod = method) }
    }

    // Menyimpan keterangan barang yang mau dikirim (layanan GoKirim).
    fun setCargoDescription(text: String) {
        uiState.update { it.copy(cargoDescription = text) }
    }

    // Menyimpan nama penerima paket (layanan GoKirim).
    fun setCargoRecipientName(text: String) {
        uiState.update { it.copy(cargoRecipientName = text) }
    }

    // Menyimpan nomor telepon penerima paket (layanan GoKirim).
    fun setCargoRecipientPhone(text: String) {
        uiState.update { it.copy(cargoRecipientPhone = text) }
    }

    // Menetapkan jenis perahu yang diinginkan untuk charter laut.
    fun setBoatType(type: String) {
        uiState.update { it.copy(boatType = type) }
    }

    // Menyalakan/mematikan pemakaian poin bonus saat memesan (opt-in).
    // Bila dimatikan, poin sama sekali tidak dipakai untuk memotong harga.
    fun toggleUsePoints(enabled: Boolean) {
        uiState.update { it.copy(usePoints = enabled) }
    }

    // Menyimpan kode voucher yang diketik penumpang. Pemeriksaan sebelumnya
    // dibatalkan karena kodenya sudah berubah.
    fun setVoucherCode(code: String) {
        uiState.update { it.copy(voucherCode = code, voucherPreview = null) }
    }

    // Memeriksa kode voucher terhadap tarif estimasi saat ini lalu menyimpan
    // potongannya. Voucher dipakai saat memesan bila pemeriksaan berhasil.
    fun applyVoucher() {
        val current = uiState.value
        val code = current.voucherCode.trim()
        val fare = current.estimate?.quote?.total ?: 0L
        if (code.isBlank()) {
            uiState.update { it.copy(error = "Masukkan kode voucher terlebih dahulu.") }
            return
        }
        if (fare <= 0) {
            uiState.update { it.copy(error = "Hitung estimasi tarif sebelum memakai voucher.") }
            return
        }
        viewModelScope.launch {
            uiState.update { it.copy(voucherChecking = true, error = null) }
            runCatching { repo.previewVoucher(code, fare) }
                .onSuccess { preview ->
                    uiState.update {
                        it.copy(
                            voucherChecking = false,
                            voucherCode = preview.code,
                            voucherPreview = preview,
                            info = "Voucher ${preview.code} diterapkan.",
                        )
                    }
                }
                .onFailure { error ->
                    uiState.update { it.copy(voucherChecking = false, voucherPreview = null) }
                    fail(error)
                }
        }
    }

    // Menghapus voucher yang sedang diterapkan.
    fun clearVoucher() {
        uiState.update { it.copy(voucherCode = "", voucherPreview = null, error = null) }
    }

    // Menghitung ulang tarif atas permintaan penumpang (tombol "Muat ulang tarif").
    fun estimate() {
        val current = uiState.value
        val pickup = current.pickup
        val dropoff = current.dropoff
        if (pickup == null || dropoff == null) {
            uiState.update { it.copy(error = "Pilih titik jemput dan tujuan terlebih dahulu.") }
            return
        }
        runEstimate(pickup, dropoff, current.vehicleType)
    }

    // Menghitung tarif otomatis begitu titik jemput & tujuan sudah lengkap (atau
    // saat layanan berganti) sehingga penumpang tahu harganya sebelum memesan.
    // Tidak melaporkan kesalahan bila titik belum lengkap — cukup diam.
    private fun autoEstimate() {
        val current = uiState.value
        val pickup = current.pickup ?: return
        val dropoff = current.dropoff ?: return
        runEstimate(pickup, dropoff, current.vehicleType)
    }

    // Inti perhitungan tarif: memanggil server, lalu menyegarkan pratinjau rute,
    // membatalkan voucher lama (tarif berubah), dan memilih metode pembayaran aktif.
    private fun runEstimate(pickup: GeoPoint, dropoff: GeoPoint, vehicleType: String) {
        viewModelScope.launch {
            uiState.update { it.copy(loading = true, error = null) }
            runCatching { repo.estimate(pickup, dropoff, vehicleType) }
                .onSuccess { resp ->
                    uiState.update {
                        it.copy(
                            loading = false,
                            estimate = resp,
                            // Pratinjau rute di peta sebelum memesan.
                            route = resp.routeGeometry.toGeoPoints(),
                            // Tarif berubah: potongan voucher lama tidak lagi sahih.
                            voucherPreview = null,
                            // Pilih metode aktif pertama bila penumpang belum menentukan.
                            paymentMethod = it.paymentMethod.ifBlank { resp.paymentMethods.firstOrNull() ?: "" },
                        )
                    }
                }
                .onFailure { fail(it) }
        }
    }

    // Membuat pesanan. Menghitung estimasi lebih dulu bila belum ada.
    fun book() {
        val current = uiState.value
        val pickup = current.pickup
        val dropoff = current.dropoff
        if (pickup == null || dropoff == null) {
            uiState.update { it.copy(error = "Pilih titik jemput dan tujuan terlebih dahulu.") }
            return
        }
        // Layanan antar paket wajib mencantumkan keterangan barang yang dikirim.
        if (current.vehicleType == "GO_KIRIM" && current.cargoDescription.isBlank()) {
            uiState.update { it.copy(error = "Isi keterangan barang yang mau dikirim dulu.") }
            return
        }
        // Charter laut wajib menentukan jenis perahu yang dipakai.
        if (current.vehicleType == "CHARTER_LAUT" && current.boatType.isBlank()) {
            uiState.update { it.copy(error = "Pilih jenis perahu untuk charter laut.") }
            return
        }
        viewModelScope.launch {
            uiState.update { it.copy(loading = true, error = null, info = null) }
            runCatching {
                val estimate = current.estimate ?: repo.estimate(pickup, dropoff, current.vehicleType)
                val request = CreateTripRequest(
                    pickup = pickup,
                    dropoff = dropoff,
                    pickupAddress = current.pickupLabel,
                    // Gabungkan nama titik tujuan dengan detail alamat dari penumpang.
                    dropoffAddress = listOf(current.dropoffLabel, current.dropoffDetail.trim())
                        .filter { it.isNotBlank() }
                        .joinToString(" — "),
                    vehicleType = current.vehicleType,
                    // Pakai pilihan penumpang; bila kosong ikuti metode aktif pertama.
                    paymentMethod = current.paymentMethod.ifBlank { estimate.paymentMethods.firstOrNull() ?: "" },
                    // Voucher dipakai hanya bila sudah diperiksa berhasil (potongannya sahih).
                    voucherCode = current.voucherPreview?.code ?: "",
                    // Keterangan barang untuk GoKirim (dikosongkan untuk layanan lain).
                    cargoDescription = current.cargoDescription.trim().takeIf { current.vehicleType == "GO_KIRIM" } ?: "",
                    cargoRecipientName = current.cargoRecipientName.trim().takeIf { current.vehicleType == "GO_KIRIM" } ?: "",
                    cargoRecipientPhone = current.cargoRecipientPhone.trim().takeIf { current.vehicleType == "GO_KIRIM" } ?: "",
                    // Jenis perahu hanya untuk charter laut.
                    boatType = current.boatType.takeIf { current.vehicleType == "CHARTER_LAUT" } ?: "",
                    // Opt-in pemakaian poin bonus.
                    usePoints = current.usePoints,
                )
                repo.createTrip(request, UUID.randomUUID().toString()) to estimate
            }.onSuccess { (response, estimate) ->
                val trip = response.trip
                realtime.subscribeTrip(trip.id)
                uiState.update {
                    it.copy(
                        loading = false,
                        estimate = estimate,
                        activeTrip = trip,
                        // Mulai trip baru: kosongkan posisi & rute penjemputan lama.
                        driverPoint = null,
                        pickupRoute = emptyList(),
                        // Voucher sudah terpakai pada pesanan ini.
                        voucherCode = "",
                        voucherPreview = null,
                        // Pratinjau rute dari estimasi; geometri trip dimuat menyusul.
                        route = estimate.routeGeometry.toGeoPoints(),
                        info = "Pesanan dibuat. Mencari driver terdekat…",
                    )
                }
                loadRoute(trip.id)
            }.onFailure { fail(it) }
        }
    }

    fun cancelActiveTrip(reason: String = "Dibatalkan penumpang") {
        val trip = uiState.value.activeTrip ?: return
        viewModelScope.launch {
            uiState.update { it.copy(loading = true, error = null) }
            runCatching { repo.cancelTrip(trip.id, reason, UUID.randomUUID().toString()) }
                .onSuccess { response ->
                    val updated = response.trip
                    routeForTrip = null
                    uiState.update {
                        it.copy(
                            loading = false,
                            activeTrip = null,
                            route = emptyList(),
                            driverPoint = null,
                            pickupRoute = emptyList(),
                            history = mergeHistory(it.history, updated),
                            info = "Perjalanan dibatalkan.",
                        )
                    }
                }
                .onFailure { fail(it) }
        }
    }

    fun dismissMessages() {
        uiState.update { it.copy(error = null, info = null) }
    }

    internal fun fail(error: Throwable) {
        uiState.update {
            it.copy(
                loading = false,
                error = error.message ?: "Terjadi kesalahan tak terduga.",
            )
        }
    }
}
