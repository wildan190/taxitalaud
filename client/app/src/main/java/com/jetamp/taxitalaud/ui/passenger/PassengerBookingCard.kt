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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.filled.AccountBalanceWallet
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Explore
import androidx.compose.material.icons.filled.LocalOffer
import androidx.compose.material.icons.filled.LocalTaxi
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.MyLocation
import androidx.compose.material.icons.filled.Payments
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.TwoWheeler
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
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
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.MapLegend
import com.jetamp.taxitalaud.ui.components.PrimaryButton
import com.jetamp.taxitalaud.ui.components.SecondaryButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.SectionLabel
import com.jetamp.taxitalaud.ui.components.StatBlock
import com.jetamp.taxitalaud.ui.theme.Green
import com.jetamp.taxitalaud.ui.theme.GreenSoft
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeSoft
import com.jetamp.taxitalaud.util.Format

// Kartu rencana perjalanan: pilih titik, jenis kendaraan, metode bayar, estimasi.
@Composable
internal fun PassengerBookingCard(
    state: PassengerUiState,
    onPickPickup: () -> Unit,
    onPickDropoff: () -> Unit,
    onDropoffDetail: (String) -> Unit,
    onUseMyLocation: () -> Unit,
    onVehicleType: (String) -> Unit,
    onPaymentMethod: (String) -> Unit,
    onVoucherCode: (String) -> Unit,
    onApplyVoucher: () -> Unit,
    onClearVoucher: () -> Unit,
    onEstimate: () -> Unit,
    onBook: () -> Unit,
    onRefresh: () -> Unit,
) {
    // Metode pembayaran yang bisa dipilih: dari server bila tersedia, jika belum ada pakai bawaan.
    val availableMethods = state.estimate?.paymentMethods?.takeIf { it.isNotEmpty() }
        ?: listOf("CASH", "MIDTRANS")

    SectionCard(
        title = "Mau ke mana hari ini?",
        subtitle = "Tentukan titik jemput dan tujuan Anda",
        icon = Icons.Filled.Explore,
        modifier = Modifier.testTag("card_booking"),
    ) {
        MapCanvas(
            geofence = state.geofence,
            pickup = state.pickup,
            dropoff = state.dropoff,
            driver = null,
            route = state.route,
            modifier = Modifier
                .fillMaxWidth()
                .height(190.dp),
        )
        Spacer(Modifier.height(10.dp))
        MapLegend()
        Spacer(Modifier.height(16.dp))

        LocationPanel(
            pickupValue = state.pickupLabel.ifBlank { "Pilih titik jemput" },
            dropoffValue = state.dropoffLabel.ifBlank { "Pilih tujuan" },
            onPickPickup = onPickPickup,
            onPickDropoff = onPickDropoff,
        )

        Spacer(Modifier.height(12.dp))
        OutlinedTextField(
            value = state.dropoffDetail,
            onValueChange = onDropoffDetail,
            label = { Text("Detail alamat tujuan (opsional)") },
            placeholder = { Text("Patokan, warna rumah, dsb.") },
            leadingIcon = {
                Icon(Icons.Filled.LocationOn, contentDescription = null, modifier = Modifier.size(20.dp))
            },
            singleLine = true,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier
                .fillMaxWidth()
                .testTag("field_dropoff_detail"),
        )

        Spacer(Modifier.height(10.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            SecondaryButton(
                text = "Lokasi saya",
                onClick = onUseMyLocation,
                leadingIcon = Icons.Filled.MyLocation,
                modifier = Modifier.weight(1f),
            )
            Spacer(Modifier.width(8.dp))
            IconButton(onClick = onRefresh) {
                Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang")
            }
        }

        Spacer(Modifier.height(18.dp))
        SectionLabel("Jenis kendaraan")
        Spacer(Modifier.height(10.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            VehicleOption(
                title = "Taksi",
                subtitle = "Mobil",
                icon = Icons.Filled.LocalTaxi,
                selected = state.vehicleType == "TAXI",
                onClick = { onVehicleType("TAXI") },
                modifier = Modifier
                    .weight(1f)
                    .testTag("chip_vehicle_TAXI"),
            )
            VehicleOption(
                title = "Ojek",
                subtitle = "Motor",
                icon = Icons.Filled.TwoWheeler,
                selected = state.vehicleType == "OJEK",
                onClick = { onVehicleType("OJEK") },
                modifier = Modifier
                    .weight(1f)
                    .testTag("chip_vehicle_OJEK"),
            )
        }

        Spacer(Modifier.height(18.dp))
        SectionLabel("Metode pembayaran")
        Spacer(Modifier.height(10.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            availableMethods.forEach { method ->
                PaymentOption(
                    title = Format.paymentMethod(method),
                    subtitle = paymentSubtitle(method),
                    icon = if (method == "CASH") {
                        Icons.Filled.Payments
                    } else {
                        Icons.Filled.AccountBalanceWallet
                    },
                    selected = state.paymentMethod == method,
                    onClick = { onPaymentMethod(method) },
                    modifier = Modifier
                        .weight(1f)
                        .testTag("chip_payment_$method"),
                )
            }
        }

        state.estimate?.let { estimate ->
            Spacer(Modifier.height(18.dp))
            FareSummary(
                distance = Format.km(estimate.quote.distanceKm),
                duration = Format.minutes(estimate.quote.durationMin),
                vehicleLabel = Format.vehicleType(estimate.quote.vehicleType),
                fare = Format.rupiah(estimate.quote.total),
            )

            Spacer(Modifier.height(18.dp))
            SectionLabel("Kode voucher")
            Spacer(Modifier.height(10.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                OutlinedTextField(
                    value = state.voucherCode,
                    onValueChange = onVoucherCode,
                    label = { Text("Kode voucher (opsional)") },
                    placeholder = { Text("mis. HEMAT20") },
                    leadingIcon = {
                        Icon(
                            Icons.Filled.LocalOffer,
                            contentDescription = null,
                            modifier = Modifier.size(20.dp),
                        )
                    },
                    singleLine = true,
                    shape = MaterialTheme.shapes.medium,
                    modifier = Modifier
                        .weight(1f)
                        .testTag("field_voucher"),
                )
                Spacer(Modifier.width(8.dp))
                SecondaryButton(
                    text = "Terapkan",
                    onClick = onApplyVoucher,
                    enabled = !state.voucherChecking && !state.loading,
                    modifier = Modifier.testTag("btn_apply_voucher"),
                )
            }

            state.voucherPreview?.let { voucher ->
                Spacer(Modifier.height(10.dp))
                VoucherAppliedPanel(
                    code = voucher.code,
                    description = voucher.description,
                    discount = Format.rupiah(voucher.discountIdr),
                    total = Format.rupiah(voucher.totalIdr),
                    onClear = onClearVoucher,
                )
            }
        }

        Spacer(Modifier.height(18.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            SecondaryButton(
                text = "Estimasi",
                onClick = onEstimate,
                enabled = !state.loading,
                modifier = Modifier
                    .weight(1f)
                    .testTag("btn_estimate"),
            )
            PrimaryButton(
                text = "Pesan",
                onClick = onBook,
                enabled = !state.loading,
                modifier = Modifier
                    .weight(1f)
                    .testTag("btn_book"),
            )
        }
    }
}

// Panel dua baris pemilih titik (jemput & tujuan) dengan ikon berwarna.
@Composable
private fun LocationPanel(
    pickupValue: String,
    dropoffValue: String,
    onPickPickup: () -> Unit,
    onPickDropoff: () -> Unit,
) {
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = MaterialTheme.colorScheme.surface,
        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outline),
        modifier = Modifier.fillMaxWidth(),
    ) {
        Column {
            PointPickerRow(
                label = "Jemput",
                value = pickupValue,
                icon = Icons.Filled.MyLocation,
                iconTint = Green,
                iconContainer = GreenSoft,
                testTag = "btn_select_pickup",
                onClick = onPickPickup,
            )
            HorizontalDivider(
                modifier = Modifier.padding(start = 64.dp),
                color = MaterialTheme.colorScheme.outlineVariant,
            )
            PointPickerRow(
                label = "Tujuan",
                value = dropoffValue,
                icon = Icons.Filled.LocationOn,
                iconTint = Orange,
                iconContainer = OrangeSoft,
                testTag = "btn_select_dropoff",
                onClick = onPickDropoff,
            )
        }
    }
}

// Tombol pemilih satu titik (jemput / tujuan) beserta labelnya.
@Composable
private fun PointPickerRow(
    label: String,
    value: String,
    icon: ImageVector,
    iconTint: Color,
    iconContainer: Color,
    testTag: String,
    onClick: () -> Unit,
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .testTag(testTag)
            .clickable(onClick = onClick)
            .padding(horizontal = 14.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconBadge(icon = icon, tint = iconTint, container = iconContainer)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = label,
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Text(
                text = value,
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.SemiBold,
                color = MaterialTheme.colorScheme.onSurface,
            )
        }
        Icon(
            imageVector = Icons.AutoMirrored.Filled.KeyboardArrowRight,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

// Kartu pilihan jenis kendaraan yang dapat ditekan, dengan tanda centang saat terpilih.
@Composable
private fun VehicleOption(
    title: String,
    subtitle: String,
    icon: ImageVector,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = if (selected) OrangeSoft else MaterialTheme.colorScheme.surface,
        border = BorderStroke(
            width = if (selected) 1.5.dp else 1.dp,
            color = if (selected) Orange else MaterialTheme.colorScheme.outline,
        ),
        modifier = modifier.clickable(onClick = onClick),
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                imageVector = icon,
                contentDescription = null,
                tint = if (selected) Orange else MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.size(26.dp),
            )
            Spacer(Modifier.width(10.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    text = title,
                    style = MaterialTheme.typography.bodyLarge,
                    fontWeight = FontWeight.SemiBold,
                    color = if (selected) Orange else MaterialTheme.colorScheme.onSurface,
                )
                Text(
                    text = subtitle,
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (selected) {
                Box(
                    modifier = Modifier
                        .size(20.dp)
                        .clip(CircleShape)
                        .background(Orange),
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(
                        imageVector = Icons.Filled.Check,
                        contentDescription = null,
                        tint = Color.White,
                        modifier = Modifier.size(14.dp),
                    )
                }
            }
        }
    }
}

// Kartu pilihan metode pembayaran: ikon besar, judul, dan keterangan singkat.
@Composable
private fun PaymentOption(
    title: String,
    subtitle: String,
    icon: ImageVector,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = if (selected) OrangeSoft else MaterialTheme.colorScheme.surface,
        border = BorderStroke(
            width = if (selected) 1.5.dp else 1.dp,
            color = if (selected) Orange else MaterialTheme.colorScheme.outline,
        ),
        modifier = modifier.clickable(onClick = onClick),
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                imageVector = icon,
                contentDescription = null,
                tint = if (selected) Orange else MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.size(26.dp),
            )
            Spacer(Modifier.width(10.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    text = title,
                    style = MaterialTheme.typography.bodyLarge,
                    fontWeight = FontWeight.SemiBold,
                    color = if (selected) Orange else MaterialTheme.colorScheme.onSurface,
                )
                Text(
                    text = subtitle,
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (selected) {
                Box(
                    modifier = Modifier
                        .size(20.dp)
                        .clip(CircleShape)
                        .background(Orange),
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(
                        imageVector = Icons.Filled.Check,
                        contentDescription = null,
                        tint = Color.White,
                        modifier = Modifier.size(14.dp),
                    )
                }
            }
        }
    }
}

// Keterangan singkat tiap metode pembayaran.
private fun paymentSubtitle(method: String): String = when (method.uppercase()) {
    "CASH" -> "Bayar tunai ke driver"
    "MIDTRANS" -> "E-wallet / kartu"
    else -> "Metode pembayaran"
}

// Ringkasan jarak, waktu, dan tarif pada panel berwarna lembut.
@Composable
private fun FareSummary(
    distance: String,
    duration: String,
    vehicleLabel: String,
    fare: String,
) {
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = MaterialTheme.colorScheme.primaryContainer,
        modifier = Modifier.fillMaxWidth(),
    ) {
        Column(Modifier.padding(16.dp)) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
            ) {
                StatBlock(
                    label = "Jarak",
                    value = distance,
                    valueColor = MaterialTheme.colorScheme.onPrimaryContainer,
                )
                StatBlock(
                    label = "Perkiraan waktu",
                    value = duration,
                    valueColor = MaterialTheme.colorScheme.onPrimaryContainer,
                )
            }
            Spacer(Modifier.height(12.dp))
            HorizontalDivider(color = Orange.copy(alpha = 0.25f))
            Spacer(Modifier.height(12.dp))
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "Estimasi tarif $vehicleLabel",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onPrimaryContainer,
                )
                Text(
                    text = fare,
                    style = MaterialTheme.typography.titleLarge,
                    color = MaterialTheme.colorScheme.primary,
                )
            }
        }
    }
}

// Panel yang menampilkan voucher yang berhasil diterapkan beserta potongannya.
@Composable
private fun VoucherAppliedPanel(
    code: String,
    description: String,
    discount: String,
    total: String,
    onClear: () -> Unit,
) {
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = GreenSoft,
        border = BorderStroke(1.dp, Green),
        modifier = Modifier
            .fillMaxWidth()
            .testTag("panel_voucher"),
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(
                imageVector = Icons.Filled.LocalOffer,
                contentDescription = null,
                tint = Green,
                modifier = Modifier.size(22.dp),
            )
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    text = code,
                    style = MaterialTheme.typography.bodyLarge,
                    fontWeight = FontWeight.SemiBold,
                    color = Green,
                )
                Text(
                    text = description.ifBlank { "Potongan $discount" },
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Text(
                    text = "Hemat $discount · Total $total",
                    style = MaterialTheme.typography.labelMedium,
                    color = Green,
                )
            }
            IconButton(
                onClick = onClear,
                modifier = Modifier.testTag("btn_clear_voucher"),
            ) {
                Icon(
                    imageVector = Icons.Filled.Close,
                    contentDescription = "Hapus voucher",
                    tint = Green,
                )
            }
        }
    }
}
