package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.automirrored.filled.ReceiptLong
import androidx.compose.material.icons.filled.AccountBalanceWallet
import androidx.compose.material.icons.filled.AddCircle
import androidx.compose.material.icons.filled.AirportShuttle
import androidx.compose.material.icons.filled.Badge
import androidx.compose.material.icons.filled.Campaign
import androidx.compose.material.icons.filled.DirectionsBoat
import androidx.compose.material.icons.filled.DirectionsCar
import androidx.compose.material.icons.filled.Explore
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.Inventory2
import androidx.compose.material.icons.filled.LocalOffer
import androidx.compose.material.icons.filled.LocalTaxi
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Sailing
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.filled.Tune
import androidx.compose.material.icons.filled.TwoWheeler
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.local.Session
import com.jetamp.taxitalaud.data.model.Announcement
import com.jetamp.taxitalaud.data.model.MeResponse
import com.jetamp.taxitalaud.data.model.PointEntry
import com.jetamp.taxitalaud.data.model.Poi
import com.jetamp.taxitalaud.data.model.TopUp
import com.jetamp.taxitalaud.data.model.Trip
import com.jetamp.taxitalaud.ui.components.BrandLogo
import com.jetamp.taxitalaud.ui.components.ConnectionDot
import com.jetamp.taxitalaud.ui.components.DangerButton
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.components.PrimaryButton
import com.jetamp.taxitalaud.ui.components.SecondaryButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatusPill
import com.jetamp.taxitalaud.ui.components.roleLabel
import com.jetamp.taxitalaud.ui.components.shortName
import com.jetamp.taxitalaud.ui.theme.Green
import com.jetamp.taxitalaud.ui.theme.GreenSoft
import com.jetamp.taxitalaud.util.Format

// ─── Layar Beranda penumpang bergaya "TAXI TALAUD" ───────────────────────────
// Susunan mengikuti desain: header oranye, kartu dompet OrangePay, kartu
// pencarian, kisi layanan transportasi, lalu tujuan populer dan pengumuman.

// Ruang bawah header yang dipakai kartu dompet untuk menumpuk. Dibuat cukup
// besar agar seluruh teks header selalu berada di atas kartu saldo (tidak
// tertutupi), berapa pun tinggi kartunya.
private val HeaderBottomSpace = 112.dp

// Seberapa jauh kartu dompet melewati tepi bawah header.
private val WalletOverlap = 28.dp

// Warna khas tiap layanan agar tiap kotak mudah dikenali sekilas.
private val OceanBlue = Color(0xFF2563EB)
private val OceanBlueSoft = Color(0xFFE8F0FE)
private val SailBlue = Color(0xFF1E40AF)
private val SailBlueSoft = Color(0xFFE4ECFB)
private val AmberTile = Color(0xFFB45309)
private val AmberTileSoft = Color(0xFFFBF1E1)
private val GrassGreen = Color(0xFF0F9D58)
private val GrassGreenSoft = Color(0xFFE6F5EC)
private val CreamTile = Color(0xFFFFF3E6)
private val PeachTile = Color(0xFFFDECE3)
private val GoOjekOrange = Color(0xFFE8551F)

// Tab pada bilah navigasi bawah.
internal enum class PassengerTab(val label: String, val icon: ImageVector) {
    HOME("Beranda", Icons.Filled.Home),
    ACTIVITY("Aktivitas", Icons.AutoMirrored.Filled.ReceiptLong),
    WALLET("OrangePay", Icons.Filled.AccountBalanceWallet),
    ACCOUNT("Akun", Icons.Filled.Person),
}

// Satu layanan transportasi pada kisi "Layanan Transportasi". `vehicleType`
// adalah jenis layanan yang dikirim ke server saat memesan (TAXI, OJEK,
// TAKSI_LAUT, TAKSI_XL, CHARTER_LAUT, atau GO_KIRIM).
internal data class TransportService(
    val key: String,
    val label: String,
    val subtitle: String,
    val badge: String?,
    val icon: ImageVector,
    val tint: Color,
    val container: Color,
    val vehicleType: String,
)

private val Services = listOf(
    TransportService("gotaksi", "GoTaksi", "Mobil AC", "HEMAT", Icons.Filled.LocalTaxi, Color(0xFFEE4D2D), CreamTile, "TAXI"),
    TransportService("goojek", "GoOjek", "Motor Cepat", null, Icons.Filled.TwoWheeler, GoOjekOrange, PeachTile, "OJEK"),
    TransportService("taksilaut", "Taksi Laut", "Speedboat", "LAUT", Icons.Filled.DirectionsBoat, OceanBlue, OceanBlueSoft, "TAKSI_LAUT"),
    TransportService("taksixl", "Taksi XL", "6 Kursi", null, Icons.Filled.AirportShuttle, AmberTile, AmberTileSoft, "TAKSI_XL"),
    TransportService("charterlaut", "Charter Laut", "Pilih Perahu", null, Icons.Filled.Sailing, SailBlue, SailBlueSoft, "CHARTER_LAUT"),
    TransportService("gokirim", "GoKirim", "Antar Paket", null, Icons.Filled.Inventory2, GrassGreen, GrassGreenSoft, "GO_KIRIM"),
)

// ─── Beranda ────────────────────────────────────────────────────────────────

@Composable
internal fun PassengerHome(
    session: Session,
    state: PassengerUiState,
    onOpenBooking: () -> Unit,
    onSelectService: (String) -> Unit,
    onSearchDestination: () -> Unit,
    onSelectDestination: (Poi) -> Unit,
    onOpenAccount: () -> Unit,
    onOpenWallet: () -> Unit,
    onTopUp: () -> Unit,
    onDismissMessages: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .verticalScroll(rememberScrollState()),
    ) {
        // Header oranye dengan kartu dompet yang menumpuk di tepi bawahnya.
        Box(Modifier.fillMaxWidth()) {
            HomeHeader(
                greeting = "Halo, ${shortName(session.fullName)}!",
                connected = state.realtimeConnected,
                onBook = onOpenBooking,
                onSettings = onOpenAccount,
            )
            OrangePayCard(
                balance = state.walletBalance,
                points = state.pointsBalance,
                onTopUp = onTopUp,
                onCheckPoints = onOpenWallet,
                modifier = Modifier
                    .align(Alignment.BottomCenter)
                    .offset(y = WalletOverlap)
                    .padding(horizontal = 16.dp),
            )
        }
        Spacer(Modifier.height(WalletOverlap + 16.dp))

        Column(Modifier.padding(horizontal = 16.dp)) {
            state.error?.let { MessageBanner(it, isError = true, onDismiss = onDismissMessages) }
            state.info?.let { MessageBanner(it, isError = false, onDismiss = onDismissMessages) }

            SearchTripCard(onSearch = onSearchDestination)
            Spacer(Modifier.height(16.dp))
            TransportServicesSection(onSelect = { onSelectService(it.vehicleType) })
            Spacer(Modifier.height(20.dp))
            PopularDestinationsSection(pois = state.pois, onPick = onSelectDestination)
            if (state.announcements.isNotEmpty()) {
                Spacer(Modifier.height(20.dp))
                AnnouncementsCard(state.announcements)
            }
            Spacer(Modifier.height(24.dp))
        }
    }
}

// ─── Header oranye ──────────────────────────────────────────────────────────

@Composable
private fun HomeHeader(
    greeting: String,
    connected: Boolean,
    onBook: () -> Unit,
    onSettings: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(bottomStart = 28.dp, bottomEnd = 28.dp))
            .background(MaterialTheme.colorScheme.primary)
            .statusBarsPadding()
            .padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = HeaderBottomSpace),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            BrandLogo(size = 46.dp)
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    text = "TAXI TALAUD",
                    color = Color.White,
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.ExtraBold,
                )
                Spacer(Modifier.height(2.dp))
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(
                        imageVector = Icons.Filled.LocationOn,
                        contentDescription = null,
                        tint = Color.White.copy(alpha = 0.9f),
                        modifier = Modifier.size(13.dp),
                    )
                    Spacer(Modifier.width(3.dp))
                    Text(
                        text = "Melonguane, Kep. Talaud",
                        color = Color.White.copy(alpha = 0.9f),
                        style = MaterialTheme.typography.labelSmall,
                    )
                    Spacer(Modifier.width(6.dp))
                    ConnectionDot(connected = connected)
                }
            }
            HeaderCircleButton(
                icon = Icons.Filled.DirectionsCar,
                contentDescription = "Pesan kendaraan",
                onClick = onBook,
            )
            Spacer(Modifier.width(10.dp))
            HeaderCircleButton(
                icon = Icons.Filled.Tune,
                contentDescription = "Pengaturan akun",
                onClick = onSettings,
            )
        }
        Spacer(Modifier.height(18.dp))
        Text(
            text = greeting,
            color = Color.White,
            style = MaterialTheme.typography.headlineMedium,
            fontWeight = FontWeight.Bold,
        )
        Spacer(Modifier.height(2.dp))
        Text(
            text = "Pesan Taksi, Ojek, atau Speedboat dalam satu sentuhan",
            color = Color.White.copy(alpha = 0.92f),
            style = MaterialTheme.typography.bodySmall,
        )
    }
}

// Tombol bulat semi-transparan pada header.
@Composable
private fun HeaderCircleButton(
    icon: ImageVector,
    contentDescription: String,
    onClick: () -> Unit,
) {
    Box(
        modifier = Modifier
            .size(42.dp)
            .clip(CircleShape)
            .background(Color.White.copy(alpha = 0.18f))
            .clickable(onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Icon(
            imageVector = icon,
            contentDescription = contentDescription,
            tint = Color.White,
            modifier = Modifier.size(22.dp),
        )
    }
}

// ─── Kartu dompet OrangePay ─────────────────────────────────────────────────

@Composable
private fun OrangePayCard(
    balance: Long?,
    points: Long?,
    onTopUp: () -> Unit,
    onCheckPoints: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Surface(
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(22.dp),
        color = MaterialTheme.colorScheme.surface,
        shadowElevation = 6.dp,
    ) {
        Row(
            modifier = Modifier.padding(16.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(Modifier.weight(1f)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Box(
                        modifier = Modifier
                            .size(26.dp)
                            .clip(RoundedCornerShape(8.dp))
                            .background(MaterialTheme.colorScheme.primaryContainer),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(
                            imageVector = Icons.Filled.AccountBalanceWallet,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.primary,
                            modifier = Modifier.size(16.dp),
                        )
                    }
                    Spacer(Modifier.width(8.dp))
                    Text(
                        text = "OrangePay",
                        style = MaterialTheme.typography.bodyMedium,
                        fontWeight = FontWeight.Bold,
                    )
                }
                Spacer(Modifier.height(10.dp))
                Text(
                    text = Format.rupiah(balance ?: 0L),
                    style = MaterialTheme.typography.headlineSmall,
                    fontWeight = FontWeight.ExtraBold,
                    modifier = Modifier.testTag("text_wallet_balance"),
                )
                Spacer(Modifier.height(2.dp))
                Text(
                    text = "${points ?: 0L} Poin • Ketuk cek mutasi",
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.primary,
                    fontWeight = FontWeight.SemiBold,
                    modifier = Modifier
                        .testTag("text_points_balance")
                        .clickable(onClick = onCheckPoints),
                )
            }
            Box(
                modifier = Modifier
                    .width(1.dp)
                    .height(64.dp)
                    .background(MaterialTheme.colorScheme.outlineVariant),
            )
            Spacer(Modifier.width(12.dp))
            WalletAction(
                icon = Icons.Filled.AddCircle,
                label = "Isi Saldo",
                onClick = onTopUp,
                testTag = "btn_topup",
            )
            Spacer(Modifier.width(6.dp))
            WalletAction(icon = Icons.Filled.LocalOffer, label = "Promo", onClick = {})
        }
    }
}

// Aksi kecil pada kartu dompet (ikon bulat + label).
@Composable
private fun WalletAction(
    icon: ImageVector,
    label: String,
    onClick: () -> Unit,
    testTag: String? = null,
) {
    Column(
        modifier = Modifier
            .then(if (testTag != null) Modifier.testTag(testTag) else Modifier)
            .clickable(onClick = onClick)
            .padding(horizontal = 4.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Box(
            modifier = Modifier
                .size(38.dp)
                .clip(CircleShape)
                .background(MaterialTheme.colorScheme.primaryContainer),
            contentAlignment = Alignment.Center,
        ) {
            Icon(
                imageVector = icon,
                contentDescription = null,
                tint = MaterialTheme.colorScheme.primary,
                modifier = Modifier.size(20.dp),
            )
        }
        Spacer(Modifier.height(6.dp))
        Text(
            text = label,
            style = MaterialTheme.typography.labelSmall,
            fontWeight = FontWeight.SemiBold,
        )
    }
}

// ─── Kartu pencarian tujuan ─────────────────────────────────────────────────

// Kartu pencarian tujuan: judul besar, keterangan, lalu tombol cari tujuan yang
// langsung membuka layar pemilihan tujuan.
@Composable
private fun SearchTripCard(onSearch: () -> Unit) {
    Surface(
        modifier = Modifier
            .fillMaxWidth()
            .testTag("card_search_trip"),
        shape = RoundedCornerShape(20.dp),
        color = MaterialTheme.colorScheme.surface,
        border = BorderStroke(1.5.dp, MaterialTheme.colorScheme.primary.copy(alpha = 0.5f)),
        shadowElevation = 2.dp,
    ) {
        Column(Modifier.padding(16.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(
                    modifier = Modifier
                        .size(46.dp)
                        .clip(CircleShape)
                        .background(MaterialTheme.colorScheme.primaryContainer),
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(
                        imageVector = Icons.Filled.Explore,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.primary,
                        modifier = Modifier.size(24.dp),
                    )
                }
                Spacer(Modifier.width(12.dp))
                Column(Modifier.weight(1f)) {
                    Text(
                        text = "Mau pergi ke mana hari ini?",
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.Bold,
                    )
                    Spacer(Modifier.height(2.dp))
                    Text(
                        text = "Cari tujuan darat atau dermaga antarpulau…",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
            Spacer(Modifier.height(12.dp))
            Button(
                onClick = onSearch,
                shape = RoundedCornerShape(14.dp),
                contentPadding = PaddingValues(horizontal = 20.dp, vertical = 12.dp),
                modifier = Modifier
                    .fillMaxWidth()
                    .testTag("btn_search_destination"),
            ) {
                Icon(
                    imageVector = Icons.Filled.Search,
                    contentDescription = null,
                    modifier = Modifier.size(18.dp),
                )
                Spacer(Modifier.width(8.dp))
                Text("Cari tujuan", fontWeight = FontWeight.SemiBold)
            }
        }
    }
}

// ─── Kisi layanan transportasi ──────────────────────────────────────────────

@Composable
private fun TransportServicesSection(onSelect: (TransportService) -> Unit) {
    Surface(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(22.dp),
        color = MaterialTheme.colorScheme.surface,
    ) {
        Column(Modifier.padding(16.dp)) {
            Text(
                text = "Layanan Transportasi",
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold,
            )
            Spacer(Modifier.height(14.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Services.take(3).forEach { service ->
                    ServiceTile(
                        service = service,
                        onClick = { onSelect(service) },
                        modifier = Modifier.weight(1f),
                    )
                }
            }
            Spacer(Modifier.height(12.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Services.drop(3).forEach { service ->
                    ServiceTile(
                        service = service,
                        onClick = { onSelect(service) },
                        modifier = Modifier.weight(1f),
                    )
                }
            }
        }
    }
}

// Satu kotak layanan: ikon berwarna, nama, keterangan, dan lencana opsional.
@Composable
private fun ServiceTile(
    service: TransportService,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Box(modifier) {
        Surface(
            modifier = Modifier
                .fillMaxWidth()
                .testTag("service_${service.key}")
                .clickable(onClick = onClick),
            shape = RoundedCornerShape(18.dp),
            color = service.container,
            border = BorderStroke(1.dp, service.tint.copy(alpha = 0.22f)),
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 6.dp, vertical = 14.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Box(
                    modifier = Modifier
                        .size(46.dp)
                        .clip(RoundedCornerShape(14.dp))
                        .background(service.tint),
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(
                        imageVector = service.icon,
                        contentDescription = null,
                        tint = Color.White,
                        modifier = Modifier.size(24.dp),
                    )
                }
                Spacer(Modifier.height(10.dp))
                Text(
                    text = service.label,
                    style = MaterialTheme.typography.labelLarge,
                    fontWeight = FontWeight.Bold,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Spacer(Modifier.height(1.dp))
                Text(
                    text = service.subtitle,
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
        // Lencana menonjol di sudut kanan atas kotak.
        service.badge?.let { badge ->
            Surface(
                modifier = Modifier
                    .align(Alignment.TopEnd)
                    .offset(x = 4.dp, y = (-6).dp),
                shape = RoundedCornerShape(8.dp),
                color = service.tint,
            ) {
                Text(
                    text = badge,
                    modifier = Modifier.padding(horizontal = 8.dp, vertical = 2.dp),
                    color = Color.White,
                    style = MaterialTheme.typography.labelSmall,
                    fontWeight = FontWeight.Bold,
                )
            }
        }
    }
}

// ─── Tujuan & dermaga populer ───────────────────────────────────────────────

@Composable
private fun PopularDestinationsSection(pois: List<Poi>, onPick: (Poi) -> Unit) {
    Column(Modifier.fillMaxWidth()) {
        Text(
            text = "Tujuan & Dermaga Populer",
            style = MaterialTheme.typography.titleMedium,
            fontWeight = FontWeight.Bold,
        )
        Spacer(Modifier.height(2.dp))
        Text(
            text = "Ketuk lokasi untuk langsung cek rute & estimasi ongkos",
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.height(12.dp))
        Surface(
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(22.dp),
            color = MaterialTheme.colorScheme.surface,
        ) {
            if (pois.isEmpty()) {
                Text(
                    text = "Daftar lokasi belum tersedia.",
                    modifier = Modifier.padding(16.dp),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            } else {
                Column {
                    pois.take(6).forEachIndexed { index, poi ->
                        if (index > 0) {
                            HorizontalDivider(
                                modifier = Modifier.padding(start = 68.dp),
                                color = MaterialTheme.colorScheme.outlineVariant,
                            )
                        }
                        DestinationRow(poi = poi, onClick = { onPick(poi) })
                    }
                }
            }
        }
    }
}

@Composable
private fun DestinationRow(poi: Poi, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(horizontal = 14.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconBadge(
            icon = Icons.Filled.LocationOn,
            tint = MaterialTheme.colorScheme.primary,
            container = MaterialTheme.colorScheme.primaryContainer,
            size = 42.dp,
        )
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = poi.name.ifBlank { "Lokasi" },
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.SemiBold,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            val detail = listOf(poi.category, poi.island).filter { it.isNotBlank() }.joinToString(" · ")
            if (detail.isNotBlank()) {
                Spacer(Modifier.height(2.dp))
                Text(
                    text = detail,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
        Icon(
            imageVector = Icons.AutoMirrored.Filled.KeyboardArrowRight,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

// ─── Pengumuman ─────────────────────────────────────────────────────────────

@Composable
private fun AnnouncementsCard(announcements: List<Announcement>) {
    SectionCard(
        title = "Pengumuman",
        subtitle = "Informasi terbaru seputar layanan",
        icon = Icons.Filled.Campaign,
    ) {
        announcements.take(3).forEachIndexed { index, announcement ->
            if (index > 0) {
                HorizontalDivider(
                    modifier = Modifier.padding(vertical = 10.dp),
                    color = MaterialTheme.colorScheme.outlineVariant,
                )
            }
            Text(
                text = announcement.title,
                style = MaterialTheme.typography.bodyMedium,
                fontWeight = FontWeight.SemiBold,
            )
            Spacer(Modifier.height(2.dp))
            Text(
                text = announcement.body,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

// ─── Tab lain pada bilah bawah ──────────────────────────────────────────────

@Composable
internal fun PassengerActivityTab(history: List<Trip>) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState()),
    ) {
        TabHeader(title = "Aktivitas", subtitle = "Riwayat perjalanan Anda")
        Column(Modifier.padding(16.dp)) {
            PassengerHistoryCard(history)
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
internal fun PassengerWalletTab(
    balance: Long?,
    points: Long?,
    pointsHistory: List<PointEntry>,
    topUps: List<TopUp>,
    onTopUp: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState()),
    ) {
        TabHeader(title = "OrangePay", subtitle = "Dompet digital Taxi Talaud")
        Column(Modifier.padding(16.dp)) {
            OrangePayCard(
                balance = balance,
                points = points,
                onTopUp = onTopUp,
                onCheckPoints = {},
            )
            Spacer(Modifier.height(16.dp))
            PointsHistoryCard(pointsHistory)
            Spacer(Modifier.height(16.dp))
            TopUpHistoryCard(topUps)
            Spacer(Modifier.height(16.dp))
            SectionCard(
                title = "Tentang OrangePay",
                subtitle = "Bayar perjalanan tanpa uang tunai",
                icon = Icons.Filled.AccountBalanceWallet,
            ) {
                Text(
                    text = "Saldo dan poin terhubung ke akun Anda. Isi saldo lalu pakai untuk " +
                        "membayar taksi, ojek, maupun taksi laut tanpa uang tunai. Setiap " +
                        "transaksi memberi 10 poin bonus per kelipatan Rp10.000 yang bisa " +
                        "memotong harga perjalanan berikutnya.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
internal fun PassengerAccountTab(
    session: Session,
    profile: MeResponse?,
    walletBalance: Long?,
    connected: Boolean,
    onOpenWallet: () -> Unit,
    onOpenActivity: () -> Unit,
    onSwitchRole: (String) -> Unit,
    onLogout: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState()),
    ) {
        TabHeader(title = "Akun", subtitle = "Kelola profil, dompet, dan peran Anda")
        Column(Modifier.padding(16.dp)) {
            AccountHeroCard(session = session, profile = profile, connected = connected)
            Spacer(Modifier.height(16.dp))

            SectionCard(
                title = "Informasi Akun",
                subtitle = "Data akun yang terhubung",
                icon = Icons.Filled.Badge,
            ) {
                KeyValueRow("Nama lengkap", session.fullName.ifBlank { "Pengguna" })
                HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                KeyValueRow("Email", profile?.email?.takeIf { it.isNotBlank() } ?: "—")
                HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                KeyValueRow("Nomor telepon", profile?.phone?.takeIf { it.isNotBlank() } ?: "—")
                HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                KeyValueRow("Status akun", accountStatusLabel(profile?.status ?: "ACTIVE"))
                HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                KeyValueRow(
                    label = "Peran",
                    value = session.roles.joinToString(", ") { roleLabel(it) }
                        .ifBlank { roleLabel(session.activeRole) },
                )
            }
            Spacer(Modifier.height(16.dp))

            SectionCard(
                title = "Pintasan",
                subtitle = "Akses cepat fitur akun Anda",
                icon = Icons.Filled.AccountBalanceWallet,
            ) {
                AccountMenuRow(
                    icon = Icons.Filled.AccountBalanceWallet,
                    title = "OrangePay",
                    subtitle = walletBalance?.let { "Saldo ${Format.rupiah(it)}" } ?: "Dompet digital",
                    onClick = onOpenWallet,
                )
                HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                AccountMenuRow(
                    icon = Icons.AutoMirrored.Filled.ReceiptLong,
                    title = "Aktivitas",
                    subtitle = "Riwayat perjalanan Anda",
                    onClick = onOpenActivity,
                )
            }
            Spacer(Modifier.height(16.dp))

            SectionCard(
                title = "Peran & Sesi",
                subtitle = "Peran aktif: ${roleLabel(session.activeRole)}",
                icon = Icons.Filled.Person,
            ) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    ConnectionDot(connected = connected)
                    Spacer(Modifier.width(8.dp))
                    Text(
                        text = if (connected) "Terhubung ke server" else "Tidak terhubung",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                Spacer(Modifier.height(16.dp))
                if (session.activeRole != "PASSENGER" && session.isPassenger) {
                    PrimaryButton(
                        text = "Mode Penumpang",
                        onClick = { onSwitchRole("PASSENGER") },
                        leadingIcon = Icons.Filled.Person,
                    )
                    Spacer(Modifier.height(10.dp))
                }
                if (session.activeRole != "DRIVER" && session.isDriver) {
                    SecondaryButton(
                        text = "Mode Driver",
                        onClick = { onSwitchRole("DRIVER") },
                        leadingIcon = Icons.Filled.LocalTaxi,
                    )
                    Spacer(Modifier.height(10.dp))
                }
                DangerButton(
                    text = "Keluar",
                    onClick = onLogout,
                    modifier = Modifier.testTag("btn_logout"),
                )
            }
            Spacer(Modifier.height(24.dp))
        }
    }
}

// Kartu identitas utama halaman Akun: avatar inisial, nama, kontak, dan status.
@Composable
private fun AccountHeroCard(session: Session, profile: MeResponse?, connected: Boolean) {
    val status = profile?.status ?: "ACTIVE"
    val active = status.uppercase() == "ACTIVE"
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = MaterialTheme.shapes.large,
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 1.dp),
    ) {
        Column(Modifier.padding(18.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                AccountAvatar(name = session.fullName)
                Spacer(Modifier.width(14.dp))
                Column(Modifier.weight(1f)) {
                    Text(
                        text = session.fullName.ifBlank { "Pengguna" },
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.Bold,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    Spacer(Modifier.height(2.dp))
                    Text(
                        text = profile?.email?.takeIf { it.isNotBlank() }
                            ?: profile?.phone?.takeIf { it.isNotBlank() }
                            ?: roleLabel(session.activeRole),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
            Spacer(Modifier.height(14.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                StatusPill(
                    text = accountStatusLabel(status),
                    container = if (active) Green else MaterialTheme.colorScheme.error,
                )
                Spacer(Modifier.width(10.dp))
                ConnectionDot(connected = connected)
                Spacer(Modifier.width(6.dp))
                Text(
                    text = if (connected) "Terhubung" else "Tidak terhubung",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

// Avatar bulat berisi inisial nama pengguna (maksimal dua huruf).
@Composable
private fun AccountAvatar(name: String) {
    Box(
        modifier = Modifier
            .size(56.dp)
            .clip(CircleShape)
            .background(MaterialTheme.colorScheme.primary),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            text = initialsOf(name),
            color = Color.White,
            style = MaterialTheme.typography.titleLarge,
            fontWeight = FontWeight.Bold,
        )
    }
}

// Baris menu yang bisa ditekan pada kartu Pintasan (ikon, judul, subjudul, panah).
@Composable
private fun AccountMenuRow(
    icon: ImageVector,
    title: String,
    subtitle: String,
    onClick: () -> Unit,
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(MaterialTheme.shapes.medium)
            .clickable(onClick = onClick)
            .padding(vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconBadge(
            icon = icon,
            tint = MaterialTheme.colorScheme.primary,
            container = MaterialTheme.colorScheme.primaryContainer,
            size = 40.dp,
        )
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = title,
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.Medium,
            )
            Text(
                text = subtitle,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        Icon(
            imageVector = Icons.AutoMirrored.Filled.KeyboardArrowRight,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

// Dua huruf awal dari nama untuk ditampilkan pada avatar.
private fun initialsOf(name: String): String =
    name.trim().split(" ").filter { it.isNotBlank() }.take(2)
        .map { it.first().uppercaseChar() }
        .joinToString("")
        .ifBlank { "?" }

// Label status akun berbahasa Indonesia.
private fun accountStatusLabel(status: String): String = when (status.uppercase()) {
    "ACTIVE" -> "Aktif"
    "PENDING" -> "Menunggu verifikasi"
    "SUSPENDED" -> "Ditangguhkan"
    "BANNED", "BLOCKED" -> "Diblokir"
    else -> status.ifBlank { "Aktif" }
}

// Header oranye ringkas untuk tab selain Beranda.
@Composable
private fun TabHeader(title: String, subtitle: String) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .background(MaterialTheme.colorScheme.primary)
            .statusBarsPadding()
            .padding(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 20.dp),
    ) {
        Text(
            text = title,
            color = Color.White,
            style = MaterialTheme.typography.headlineSmall,
            fontWeight = FontWeight.Bold,
        )
        Spacer(Modifier.height(2.dp))
        Text(
            text = subtitle,
            color = Color.White.copy(alpha = 0.9f),
            style = MaterialTheme.typography.bodySmall,
        )
    }
}

// ─── Bilah navigasi bawah ───────────────────────────────────────────────────

@Composable
internal fun PassengerBottomBar(
    selected: PassengerTab,
    onSelect: (PassengerTab) -> Unit,
) {
    Surface(
        modifier = Modifier.fillMaxWidth(),
        color = MaterialTheme.colorScheme.surface,
        shadowElevation = 12.dp,
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .navigationBarsPadding()
                .padding(vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            PassengerTab.entries.forEach { tab ->
                val active = tab == selected
                Column(
                    modifier = Modifier
                        .weight(1f)
                        .clickable { onSelect(tab) }
                        .padding(vertical = 4.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    Box(
                        modifier = Modifier
                            .clip(RoundedCornerShape(50))
                            .background(
                                if (active) MaterialTheme.colorScheme.primaryContainer else Color.Transparent,
                            )
                            .padding(horizontal = 18.dp, vertical = 5.dp),
                    ) {
                        Icon(
                            imageVector = tab.icon,
                            contentDescription = tab.label,
                            tint = if (active) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.size(22.dp),
                        )
                    }
                    Spacer(Modifier.height(3.dp))
                    Text(
                        text = tab.label,
                        style = MaterialTheme.typography.labelSmall,
                        color = if (active) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
                        fontWeight = if (active) FontWeight.Bold else FontWeight.Medium,
                    )
                }
            }
        }
    }
}
