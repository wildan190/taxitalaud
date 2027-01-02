package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AirportShuttle
import androidx.compose.material.icons.filled.DirectionsBoat
import androidx.compose.material.icons.filled.Inventory2
import androidx.compose.material.icons.filled.LocalTaxi
import androidx.compose.material.icons.filled.Sailing
import androidx.compose.material.icons.filled.Stars
import androidx.compose.material.icons.filled.TwoWheeler
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.text.KeyboardOptions

// Gaya tiap layanan sehingga layar pemesanan terasa berbeda satu sama lain.
internal enum class ServiceKind { CAR, BIKE, XL, SEA_TAXI, CHARTER, DELIVERY }

// Profil tampilan satu layanan: judul, keterangan, warna, ikon, dan jenis khusus.
internal data class ServiceProfile(
    val vehicleType: String,
    val label: String,
    val title: String,
    val subtitle: String,
    val hint: String,
    val icon: ImageVector,
    val tint: Color,
    val container: Color,
    val kind: ServiceKind,
)

private val BookingCream = Color(0xFFFFF3E6)
private val BookingPeach = Color(0xFFFDECE3)
private val BookingAmber = Color(0xFFFBF1E1)
private val BookingOcean = Color(0xFFE8F0FE)
private val BookingSail = Color(0xFFE4ECFB)
private val BookingGrass = Color(0xFFE6F5EC)

// Seluruh layanan yang bisa dipesan, urut sesuai tampilan di beranda.
internal val BookingServices = listOf(
    ServiceProfile(
        vehicleType = "TAXI", label = "GoTaksi", title = "Pesan GoTaksi",
        subtitle = "Mobil ber-AC untuk perjalanan darat",
        hint = "Pilih titik jemput dan tujuan Anda, lalu pesan taksi terdekat.",
        icon = Icons.Filled.LocalTaxi, tint = Color(0xFFEE4D2D), container = BookingCream,
        kind = ServiceKind.CAR,
    ),
    ServiceProfile(
        vehicleType = "OJEK", label = "GoOjek", title = "Pesan GoOjek",
        subtitle = "Motor cepat dan hemat",
        hint = "Cocok untuk rute pendek dan jalan yang sempit.",
        icon = Icons.Filled.TwoWheeler, tint = Color(0xFFE8551F), container = BookingPeach,
        kind = ServiceKind.BIKE,
    ),
    ServiceProfile(
        vehicleType = "TAKSI_XL", label = "Taksi XL", title = "Pesan Taksi XL",
        subtitle = "6 kursi untuk rombongan",
        hint = "Muat keluarga besar dan bagasi lebih banyak.",
        icon = Icons.Filled.AirportShuttle, tint = Color(0xFFB45309), container = BookingAmber,
        kind = ServiceKind.XL,
    ),
    ServiceProfile(
        vehicleType = "TAKSI_LAUT", label = "Taksi Laut", title = "Pesan Taksi Laut",
        subtitle = "Speedboat antarpulau",
        hint = "Menyeberang antar pulau di Kepulauan Talaud.",
        icon = Icons.Filled.DirectionsBoat, tint = Color(0xFF2563EB), container = BookingOcean,
        kind = ServiceKind.SEA_TAXI,
    ),
    ServiceProfile(
        vehicleType = "CHARTER_LAUT", label = "Charter Laut", title = "Charter Laut",
        subtitle = "Sewa satu perahu untuk satu trip",
        hint = "Pilih jenis perahu yang Anda inginkan di bawah.",
        icon = Icons.Filled.Sailing, tint = Color(0xFF1E40AF), container = BookingSail,
        kind = ServiceKind.CHARTER,
    ),
    ServiceProfile(
        vehicleType = "GO_KIRIM", label = "GoKirim", title = "Kirim Paket (GoKirim)",
        subtitle = "Antar barang cepat & aman",
        hint = "Isi keterangan barang dan data penerima paket.",
        icon = Icons.Filled.Inventory2, tint = Color(0xFF0F9D58), container = BookingGrass,
        kind = ServiceKind.DELIVERY,
    ),
)

// Mengambil profil layanan dari jenis kendaraan; GoTaksi dipakai sebagai bawaan.
internal fun bookingServiceProfile(vehicleType: String): ServiceProfile =
    BookingServices.firstOrNull { it.vehicleType == vehicleType } ?: BookingServices.first()

// Spanduk berwarna khas layanan di bagian atas kartu pemesanan.
@Composable
internal fun ServiceBanner(profile: ServiceProfile) {
    Surface(
        shape = RoundedCornerShape(16.dp),
        color = profile.container,
        border = BorderStroke(1.dp, profile.tint.copy(alpha = 0.25f)),
        modifier = Modifier
            .fillMaxWidth()
            .testTag("banner_service_${profile.vehicleType}"),
    ) {
        Row(
            modifier = Modifier.padding(14.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Box(
                modifier = Modifier
                    .size(44.dp)
                    .clip(RoundedCornerShape(13.dp))
                    .background(profile.tint),
                contentAlignment = Alignment.Center,
            ) {
                Icon(
                    imageVector = profile.icon,
                    contentDescription = null,
                    tint = Color.White,
                    modifier = Modifier.size(24.dp),
                )
            }
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    text = profile.label,
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.Bold,
                    color = profile.tint,
                )
                Spacer(Modifier.height(2.dp))
                Text(
                    text = profile.hint,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

// Deretan chip untuk berpindah jenis layanan tanpa kembali ke beranda.
@Composable
internal fun ServiceChipsRow(selectedType: String, onSelect: (String) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        BookingServices.chunked(2).forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                row.forEach { profile ->
                    ServiceChip(
                        profile = profile,
                        selected = profile.vehicleType == selectedType,
                        onClick = { onSelect(profile.vehicleType) },
                        modifier = Modifier
                            .weight(1f)
                            .testTag("chip_vehicle_${profile.vehicleType}"),
                    )
                }
            }
        }
    }
}

// Satu chip jenis layanan dengan ikon berwarna.
@Composable
private fun ServiceChip(
    profile: ServiceProfile,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Surface(
        shape = RoundedCornerShape(14.dp),
        color = if (selected) profile.container else MaterialTheme.colorScheme.surface,
        border = BorderStroke(
            width = if (selected) 1.5.dp else 1.dp,
            color = if (selected) profile.tint else MaterialTheme.colorScheme.outlineVariant,
        ),
        modifier = modifier.clickable(onClick = onClick),
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 12.dp, vertical = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                imageVector = profile.icon,
                contentDescription = null,
                tint = if (selected) profile.tint else MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.size(22.dp),
            )
            Spacer(Modifier.width(8.dp))
            Text(
                text = profile.label,
                style = MaterialTheme.typography.labelLarge,
                fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium,
                color = if (selected) profile.tint else MaterialTheme.colorScheme.onSurface,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

// Pilihan jenis perahu untuk layanan Charter Laut.
@Composable
internal fun BoatTypeSelector(selected: String, onSelect: (String) -> Unit) {
    val boats = listOf(
        "SPEEDBOAT" to "Speedboat",
        "KATINTING" to "Katinting",
        "PERAHU_TRADISIONAL" to "Perahu Tradisional",
        "KAPAL_FERI" to "Kapal Feri",
    )
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        boats.chunked(2).forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                row.forEach { (type, label) ->
                    ChoiceChip(
                        label = label,
                        selected = selected == type,
                        onClick = { onSelect(type) },
                        modifier = Modifier
                            .weight(1f)
                            .testTag("chip_boat_$type"),
                    )
                }
            }
        }
    }
}

// Chip pilihan sederhana (dipakai untuk jenis perahu).
@Composable
private fun ChoiceChip(
    label: String,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Surface(
        shape = RoundedCornerShape(12.dp),
        color = if (selected) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surface,
        border = BorderStroke(
            width = if (selected) 1.5.dp else 1.dp,
            color = if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.outline,
        ),
        modifier = modifier.clickable(onClick = onClick),
    ) {
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .padding(vertical = 12.dp),
            contentAlignment = Alignment.Center,
        ) {
            Text(
                text = label,
                style = MaterialTheme.typography.labelLarge,
                fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium,
                color = if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface,
            )
        }
    }
}

// Isian khusus layanan GoKirim: keterangan barang dan data penerima.
@Composable
internal fun CargoFields(
    description: String,
    recipientName: String,
    recipientPhone: String,
    onDescription: (String) -> Unit,
    onRecipientName: (String) -> Unit,
    onRecipientPhone: (String) -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        OutlinedTextField(
            value = description,
            onValueChange = onDescription,
            label = { Text("Keterangan barang *") },
            placeholder = { Text("mis. 1 karung beras 25 kg, mudah pecah") },
            leadingIcon = {
                Icon(Icons.Filled.Inventory2, contentDescription = null, modifier = Modifier.size(20.dp))
            },
            minLines = 2,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier
                .fillMaxWidth()
                .testTag("field_cargo_description"),
        )
        OutlinedTextField(
            value = recipientName,
            onValueChange = onRecipientName,
            label = { Text("Nama penerima") },
            placeholder = { Text("Nama penerima paket") },
            singleLine = true,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier
                .fillMaxWidth()
                .testTag("field_cargo_recipient"),
        )
        OutlinedTextField(
            value = recipientPhone,
            onValueChange = onRecipientPhone,
            label = { Text("Nomor telepon penerima") },
            placeholder = { Text("Contoh: +62812xxxxxxx") },
            singleLine = true,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone),
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier
                .fillMaxWidth()
                .testTag("field_cargo_phone"),
        )
    }
}

// Saklar opt-in pemakaian poin bonus untuk memotong harga. Bila dimatikan,
// poin sama sekali tidak dipakai; tarif driver tetap penuh.
@Composable
internal fun PointsOptInToggle(
    usePoints: Boolean,
    pointsBalance: Long?,
    onToggle: (Boolean) -> Unit,
) {
    Surface(
        shape = RoundedCornerShape(14.dp),
        color = MaterialTheme.colorScheme.surfaceVariant,
        modifier = Modifier
            .fillMaxWidth()
            .testTag("toggle_use_points"),
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                imageVector = Icons.Filled.Stars,
                contentDescription = null,
                tint = MaterialTheme.colorScheme.primary,
                modifier = Modifier.size(22.dp),
            )
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    text = "Pakai poin bonus",
                    style = MaterialTheme.typography.bodyLarge,
                    fontWeight = FontWeight.SemiBold,
                )
                Spacer(Modifier.height(2.dp))
                Text(
                    text = "Saldo ${pointsBalance ?: 0L} poin · 10 poin per kelipatan Rp10.000",
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Spacer(Modifier.width(8.dp))
            Switch(checked = usePoints, onCheckedChange = onToggle)
        }
    }
}
