package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocalOffer
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.Offer
import com.jetamp.taxitalaud.ui.components.IconBadge
import com.jetamp.taxitalaud.ui.components.PrimaryButton
import com.jetamp.taxitalaud.ui.components.SecondaryButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.theme.Orange
import com.jetamp.taxitalaud.ui.theme.OrangeSoft
import com.jetamp.taxitalaud.util.Format

// Kartu daftar tawaran order: judul, penghitung, tombol muat ulang, terima/tolak.
@Composable
internal fun DriverOffersCard(
    offers: List<Offer>,
    enabled: Boolean,
    onAccept: (String) -> Unit,
    onReject: (String) -> Unit,
    onRefresh: () -> Unit,
) {
    SectionCard(
        title = "Tawaran Order",
        subtitle = if (enabled) {
            if (offers.isEmpty()) "Belum ada tawaran masuk" else "${offers.size} tawaran menunggu"
        } else {
            "Aktifkan mode online untuk menerima order"
        },
        icon = Icons.Filled.LocalOffer,
        trailing = {
            IconButton(onClick = onRefresh) {
                Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang tawaran")
            }
        },
    ) {
        if (offers.isEmpty()) {
            Text(
                text = "Belum ada tawaran.",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(vertical = 4.dp),
            )
            return@SectionCard
        }

        offers.forEach { offer ->
            Surface(
                color = MaterialTheme.colorScheme.surfaceVariant,
                shape = MaterialTheme.shapes.medium,
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(vertical = 6.dp),
            ) {
                Column(Modifier.padding(14.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        IconBadge(
                            icon = Icons.Filled.Person,
                            tint = Orange,
                            container = OrangeSoft,
                            size = 38.dp,
                        )
                        Spacer(Modifier.width(10.dp))
                        Column(Modifier.weight(1f)) {
                            Text(
                                text = offer.passengerName.ifBlank { "Penumpang" },
                                style = MaterialTheme.typography.bodyLarge,
                                fontWeight = FontWeight.SemiBold,
                            )
                            Text(
                                text = "${offer.pickupAddress.ifBlank { "—" }} → ${offer.dropoffAddress.ifBlank { "—" }}",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                    Spacer(Modifier.height(10.dp))
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Text(
                            text = "${Format.km(offer.distanceKm)} · ≈ ${Format.km(offer.driverDistanceKm)} ke jemput",
                            style = MaterialTheme.typography.labelMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.weight(1f),
                        )
                        Spacer(Modifier.width(8.dp))
                        Text(
                            text = Format.rupiah(offer.fareIdr),
                            style = MaterialTheme.typography.titleMedium,
                            fontWeight = FontWeight.Bold,
                            color = MaterialTheme.colorScheme.primary,
                        )
                    }
                    Spacer(Modifier.height(10.dp))
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        PrimaryButton(
                            text = "Terima",
                            onClick = { onAccept(offer.tripId) },
                            enabled = enabled,
                            modifier = Modifier
                                .weight(1f)
                                .testTag("btn_accept_${offer.tripId}"),
                        )
                        SecondaryButton(
                            text = "Tolak",
                            onClick = { onReject(offer.tripId) },
                            enabled = enabled,
                            modifier = Modifier.weight(1f),
                        )
                    }
                }
            }
        }
    }
}
