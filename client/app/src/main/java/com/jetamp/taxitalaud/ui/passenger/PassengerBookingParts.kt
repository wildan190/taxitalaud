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
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.LocalOffer
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.MyLocation
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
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
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.components.StatBlock
import com.jetamp.taxitalaud.ui.theme.Green
import com.jetamp.taxitalaud.ui.theme.GreenSoft
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeSoft

// Panel dua baris pemilih titik (jemput & tujuan) dengan ikon berwarna.
// Label dapat disesuaikan per layanan (mis. "Ambil barang" untuk GoKirim).
@Composable
internal fun LocationPanel(
    pickupLabel: String,
    dropoffLabel: String,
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
                label = pickupLabel,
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
                label = dropoffLabel,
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

// Kartu pilihan metode pembayaran: ikon besar, judul, dan keterangan singkat.
@Composable
internal fun PaymentOption(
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
internal fun paymentSubtitle(method: String): String = when (method.uppercase()) {
    "CASH" -> "Bayar tunai ke driver"
    "MIDTRANS" -> "E-wallet / kartu"
    "WALLET" -> "Pakai saldo dompet"
    else -> "Metode pembayaran"
}

// Ringkasan jarak, waktu, dan tarif pada panel berwarna lembut.
@Composable
internal fun FareSummary(
    distance: String,
    duration: String,
    fareTitle: String,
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
                    text = fareTitle,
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
internal fun VoucherAppliedPanel(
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
