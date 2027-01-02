package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Payments
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.data.model.EarningsResponse
import com.jetamp.taxitalaud.ui.components.FarePanel
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.StatBlock
import com.jetamp.taxitalaud.util.Format

// Kartu rekap pendapatan harian driver.
@Composable
internal fun DriverEarningsCard(
    earnings: EarningsResponse?,
    onRefresh: () -> Unit,
) {
    SectionCard(
        title = "Pendapatan Hari Ini",
        subtitle = earnings?.date ?: "Belum ada data",
        icon = Icons.Filled.Payments,
        trailing = {
            IconButton(onClick = onRefresh) {
                Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang pendapatan")
            }
        },
    ) {
        FarePanel(
            label = "Total pendapatan",
            amount = Format.rupiah(earnings?.totalFareIdr ?: 0),
        )

        Spacer(Modifier.height(14.dp))
        HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
        Spacer(Modifier.height(12.dp))
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(24.dp),
        ) {
            StatBlock(
                label = "Trip selesai",
                value = (earnings?.completedTrips ?: 0).toString(),
                modifier = Modifier.weight(1f),
            )
            StatBlock(
                label = "Trip dibatalkan",
                value = (earnings?.cancelledTrips ?: 0).toString(),
                modifier = Modifier.weight(1f),
            )
        }
    }
}
