package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Row
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import com.jetamp.taxitalaud.data.model.EarningsResponse
import com.jetamp.taxitalaud.ui.components.KeyValueRow
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.util.Format

// Kartu rekap pendapatan harian driver.
@Composable
internal fun DriverEarningsCard(
    earnings: EarningsResponse?,
    onRefresh: () -> Unit,
) {
    SectionCard(title = "Pendapatan Hari Ini") {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = earnings?.date ?: "—",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.weight(1f),
            )
            IconButton(onClick = onRefresh) {
                Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang pendapatan")
            }
        }
        KeyValueRow("Trip selesai", (earnings?.completedTrips ?: 0).toString())
        KeyValueRow("Trip dibatalkan", (earnings?.cancelledTrips ?: 0).toString())
        KeyValueRow("Total pendapatan", Format.rupiah(earnings?.totalFareIdr ?: 0), emphasis = true)
    }
}
