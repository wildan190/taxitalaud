package com.jetamp.taxitalaud.ui.passenger

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AccountBalanceWallet
import androidx.compose.material.icons.filled.LocalOffer
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.MyLocation
import androidx.compose.material.icons.filled.Payments
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import com.jetamp.taxitalaud.ui.components.MapCanvas
import com.jetamp.taxitalaud.ui.components.MapLegend
import com.jetamp.taxitalaud.ui.components.PrimaryButton
import com.jetamp.taxitalaud.ui.components.SecondaryButton
import com.jetamp.taxitalaud.ui.components.SectionCard
import com.jetamp.taxitalaud.ui.components.SectionLabel
import com.jetamp.taxitalaud.util.Format

// Kartu rencana perjalanan. Tampilannya menyesuaikan layanan yang dipilih:
// GoTaksi/GoOjek/Taksi XL (kendaraan), Taksi Laut (perahu cepat), Charter Laut
// (pilih jenis perahu), dan GoKirim (keterangan barang + data penerima).
@Composable
internal fun PassengerBookingCard(
    state: PassengerUiState,
    onPickPickup: () -> Unit,
    onPickDropoff: () -> Unit,
    onDropoffDetail: (String) -> Unit,
    onUseMyLocation: () -> Unit,
    onVehicleType: (String) -> Unit,
    onCargoDescription: (String) -> Unit,
    onCargoRecipientName: (String) -> Unit,
    onCargoRecipientPhone: (String) -> Unit,
    onBoatType: (String) -> Unit,
    onUsePoints: (Boolean) -> Unit,
    onPaymentMethod: (String) -> Unit,
    onVoucherCode: (String) -> Unit,
    onApplyVoucher: () -> Unit,
    onClearVoucher: () -> Unit,
    onEstimate: () -> Unit,
    onBook: () -> Unit,
    onRefresh: () -> Unit,
) {
    val profile = bookingServiceProfile(state.vehicleType)
    val delivery = profile.kind == ServiceKind.DELIVERY
    // Metode pembayaran yang bisa dipilih: dari server bila tersedia, jika belum ada pakai bawaan.
    val availableMethods = state.estimate?.paymentMethods?.takeIf { it.isNotEmpty() }
        ?: listOf("CASH", "MIDTRANS")
    // Peringatan bila saldo dompet tak cukup untuk tarif saat metode WALLET dipilih.
    val fare = state.estimate?.quote?.total ?: 0L
    val walletBalance = state.walletBalance
    val walletInsufficient = state.paymentMethod == "WALLET" && fare > 0 &&
        walletBalance != null && walletBalance < fare

    SectionCard(
        title = profile.title,
        subtitle = profile.subtitle,
        icon = profile.icon,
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
                .height(180.dp),
        )
        Spacer(Modifier.height(10.dp))
        MapLegend()
        Spacer(Modifier.height(16.dp))

        // Spanduk khas layanan agar tiap layanan terasa berbeda.
        ServiceBanner(profile)
        Spacer(Modifier.height(16.dp))

        LocationPanel(
            pickupLabel = if (delivery) "Ambil barang" else "Jemput",
            dropoffLabel = if (delivery) "Antar ke" else "Tujuan",
            pickupValue = state.pickupLabel.ifBlank { if (delivery) "Pilih titik ambil barang" else "Pilih titik jemput" },
            dropoffValue = state.dropoffLabel.ifBlank { if (delivery) "Pilih alamat pengantaran" else "Pilih tujuan" },
            onPickPickup = onPickPickup,
            onPickDropoff = onPickDropoff,
        )

        Spacer(Modifier.height(12.dp))
        OutlinedTextField(
            value = state.dropoffDetail,
            onValueChange = onDropoffDetail,
            label = {
                Text(
                    if (delivery) "Patokan alamat penerima (opsional)"
                    else "Detail alamat tujuan (opsional)",
                )
            },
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
        SectionLabel("Layanan")
        Spacer(Modifier.height(10.dp))
        ServiceChipsRow(selectedType = state.vehicleType, onSelect = onVehicleType)

        // Isian khusus tiap jenis layanan.
        when (profile.kind) {
            ServiceKind.CHARTER -> {
                Spacer(Modifier.height(18.dp))
                SectionLabel("Jenis perahu")
                Spacer(Modifier.height(10.dp))
                BoatTypeSelector(selected = state.boatType, onSelect = onBoatType)
            }
            ServiceKind.DELIVERY -> {
                Spacer(Modifier.height(18.dp))
                SectionLabel("Detail paket")
                Spacer(Modifier.height(10.dp))
                CargoFields(
                    description = state.cargoDescription,
                    recipientName = state.cargoRecipientName,
                    recipientPhone = state.cargoRecipientPhone,
                    onDescription = onCargoDescription,
                    onRecipientName = onCargoRecipientName,
                    onRecipientPhone = onCargoRecipientPhone,
                )
            }
            else -> Unit
        }

        Spacer(Modifier.height(18.dp))
        SectionLabel("Metode pembayaran")
        Spacer(Modifier.height(10.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            availableMethods.forEach { method ->
                PaymentOption(
                    title = Format.paymentMethod(method),
                    subtitle = paymentSubtitle(method),
                    icon = if (method == "CASH") Icons.Filled.Payments else Icons.Filled.AccountBalanceWallet,
                    selected = state.paymentMethod == method,
                    onClick = { onPaymentMethod(method) },
                    modifier = Modifier
                        .weight(1f)
                        .testTag("chip_payment_$method"),
                )
            }
        }

        if (walletInsufficient) {
            Spacer(Modifier.height(10.dp))
            WalletInsufficientNotice(fare = fare, balance = walletBalance ?: 0L)
        }

        Spacer(Modifier.height(18.dp))
        PointsOptInToggle(
            usePoints = state.usePoints,
            pointsBalance = state.pointsBalance,
            onToggle = onUsePoints,
        )

        state.estimate?.let { estimate ->
            Spacer(Modifier.height(18.dp))
            FareSummary(
                distance = Format.km(estimate.quote.distanceKm),
                duration = Format.minutes(estimate.quote.durationMin),
                fareTitle = if (delivery) "Ongkos kirim ${profile.label}" else "Estimasi tarif ${profile.label}",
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
                text = "Muat ulang tarif",
                onClick = onEstimate,
                enabled = !state.loading,
                modifier = Modifier
                    .weight(1f)
                    .testTag("btn_estimate"),
            )
            PrimaryButton(
                text = if (delivery) "Kirim" else "Pesan",
                onClick = onBook,
                enabled = !state.loading,
                modifier = Modifier
                    .weight(1f)
                    .testTag("btn_book"),
            )
        }
    }
}
