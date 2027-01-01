package com.jetamp.taxitalaud.ui.driver

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Scaffold
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.jetamp.taxitalaud.data.local.Session
import com.jetamp.taxitalaud.ui.components.MessageBanner
import com.jetamp.taxitalaud.ui.components.TalaudTopBar

// Layar utama driver: toggle online, daftar order, trip aktif, dan pendapatan.
@Composable
fun DriverScreen(
    session: Session,
    onSwitchRole: (String) -> Unit,
    onLogout: () -> Unit,
    viewModel: DriverViewModel = viewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val approved = state.driver?.status == "APPROVED"
    var navigationOpen by remember { mutableStateOf(false) }

    Scaffold(
        topBar = {
            TalaudTopBar(
                title = "Mode Driver",
                session = session,
                onSwitchRole = onSwitchRole,
                onLogout = onLogout,
                connected = state.realtimeConnected,
            )
        },
    ) { padding ->
        LazyColumn(
            modifier = Modifier
                .fillMaxWidth()
                .padding(padding)
                .padding(horizontal = 16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            item { Spacer(Modifier.height(4.dp)) }
            item {
                state.error?.let {
                    MessageBanner(it, isError = true, onDismiss = viewModel::dismissMessages)
                }
                state.info?.let {
                    MessageBanner(it, isError = false, onDismiss = viewModel::dismissMessages)
                }
            }
            if (state.loading) {
                item { LinearProgressIndicator(Modifier.fillMaxWidth()) }
            }

            item {
                state.driver?.let { driver -> DriverProfileCard(driver) }
            }

            item {
                DriverOnlineCard(
                    online = state.online,
                    approved = approved,
                    onToggle = viewModel::toggleOnline,
                    onSendLocation = viewModel::sendLocation,
                )
            }

            state.activeTrip?.let { trip ->
                item {
                    DriverActiveTripCard(
                        trip = trip,
                        route = state.route,
                        onNavigate = { navigationOpen = true },
                        onAdvance = viewModel::advanceTrip,
                        onCancel = { viewModel.cancelTrip() },
                    )
                }
            }

            item {
                DriverOffersCard(
                    offers = state.offers,
                    enabled = approved && state.online,
                    onAccept = viewModel::acceptOffer,
                    onReject = viewModel::rejectOffer,
                    onRefresh = viewModel::loadOffers,
                )
            }

            item { DriverEarningsCard(state.earnings, onRefresh = viewModel::loadEarnings) }
            item { DriverHistoryCard(state.history) }
            item { Spacer(Modifier.height(24.dp)) }
        }
    }

    // Layar navigasi penuh (garis rute menuju jemput/tujuan) saat driver memintanya.
    state.activeTrip?.let { trip ->
        if (navigationOpen) {
            DriverNavigationScreen(
                trip = trip,
                driverLocation = viewModel.location.lastKnown(),
                onExit = { navigationOpen = false },
                onAdvance = viewModel::advanceTrip,
                loadRoute = { from, to -> runCatching { viewModel.repo.geoRoute(from, to) }.getOrNull() },
            )
        }
    }
}
