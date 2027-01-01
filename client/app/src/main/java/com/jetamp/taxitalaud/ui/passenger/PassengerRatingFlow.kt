package com.jetamp.taxitalaud.ui.passenger

import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

// Alur penilaian penumpang atas perjalanan yang sudah selesai.

// Menyimpan penilaian penumpang atas perjalanan yang menunggu dinilai.
internal fun PassengerViewModel.submitRating(score: Int, comment: String) {
    val trip = uiState.value.pendingRating ?: return
    if (score !in 1..5) {
        uiState.update { it.copy(error = "Pilih nilai 1 sampai 5 bintang.") }
        return
    }
    viewModelScope.launch {
        uiState.update { it.copy(ratingSubmitting = true, error = null) }
        runCatching { repo.rateTrip(trip.id, score, comment) }
            .onSuccess { response ->
                val rated = trip.copy(rating = response.score, ratingComment = response.comment)
                uiState.update {
                    val newHistory = it.history.map { row -> if (row.id == rated.id) rated else row }
                    it.copy(
                        ratingSubmitting = false,
                        history = newHistory,
                        pendingRating = firstUnrated(newHistory, dismissedRatings),
                        info = "Terima kasih! Penilaian Anda tersimpan.",
                    )
                }
            }
            .onFailure { throwable ->
                uiState.update { it.copy(ratingSubmitting = false) }
                fail(throwable)
            }
    }
}

// Melewati penilaian perjalanan saat ini tanpa mengirim apa pun.
internal fun PassengerViewModel.dismissRating() {
    val trip = uiState.value.pendingRating ?: return
    dismissedRatings.add(trip.id)
    uiState.update { it.copy(pendingRating = null) }
}
