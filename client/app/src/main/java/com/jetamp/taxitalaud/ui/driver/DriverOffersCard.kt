package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.Button
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.Offer
import com.jetamp.taxitalaud.ui.components.SectionCard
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
    SectionCard(title = "Tawaran Order") {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = if (!enabled) "Aktifkan mode online untuk menerima order." else "${offers.size} tawaran menunggu",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.weight(1f),
            )
            IconButton(onClick = onRefresh) {
                Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang tawaran")
            }
        }

        if (offers.isEmpty()) {
            Text(
                text = "Belum ada tawaran.",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            return@SectionCard
        }

        offers.forEach { offer ->
            Column(Modifier.fillMaxWidth().padding(vertical = 8.dp)) {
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
                Spacer(Modifier.height(4.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(
                        text = Format.km(offer.distanceKm),
                        style = MaterialTheme.typography.labelMedium,
                    )
                    Text(
                        text = "≈ ${Format.km(offer.driverDistanceKm)} ke jemput",
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Text(
                        text = Format.rupiah(offer.fareIdr),
                        style = MaterialTheme.typography.labelMedium,
                        fontWeight = FontWeight.Bold,
                        color = MaterialTheme.colorScheme.primary,
                    )
                }
                Spacer(Modifier.height(8.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Button(
                        onClick = { onAccept(offer.tripId) },
                        enabled = enabled,
                        modifier = Modifier
                            .weight(1f)
                            .testTag("btn_accept_${offer.tripId}"),
                    ) {
                        Text("Terima")
                    }
                    OutlinedButton(
                        onClick = { onReject(offer.tripId) },
                        enabled = enabled,
                        modifier = Modifier.weight(1f),
                    ) {
                        Text("Tolak")
                    }
                }
            }
            HorizontalDivider()
        }
    }
}
