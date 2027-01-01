package domain

import "testing"

func TestTripStatusCanTransitionTo(t *testing.T) {
	cases := []struct {
		from TripStatus
		to   TripStatus
		want bool
	}{
		{TripRequested, TripDriverAssigned, true},
		{TripRequested, TripCancelled, true},
		{TripRequested, TripInProgress, false},
		{TripDriverAssigned, TripDriverArriving, true},
		{TripDriverAssigned, TripCancelled, true},
		{TripDriverArriving, TripInProgress, true},
		{TripInProgress, TripCompleted, true},
		{TripInProgress, TripCancelled, true},
		{TripCompleted, TripCancelled, false},
		{TripCompleted, TripInProgress, false},
		{TripCancelled, TripRequested, false},
	}

	for _, tc := range cases {
		t.Run(string(tc.from)+"->"+string(tc.to), func(t *testing.T) {
			if got := tc.from.CanTransitionTo(tc.to); got != tc.want {
				t.Fatalf("CanTransitionTo(%s -> %s) = %v, ingin %v", tc.from, tc.to, got, tc.want)
			}
		})
	}
}

func TestTripStatusHelpers(t *testing.T) {
	if !TripCompleted.IsTerminal() || !TripCancelled.IsTerminal() {
		t.Fatal("COMPLETED dan CANCELLED harus berstatus terminal")
	}
	if TripInProgress.IsTerminal() {
		t.Fatal("IN_PROGRESS bukan status terminal")
	}
	if !TripRequested.IsActive() || !TripInProgress.IsActive() {
		t.Fatal("status non-terminal harus dianggap aktif")
	}
	if TripCompleted.IsActive() {
		t.Fatal("status terminal tidak boleh dianggap aktif")
	}
}

func TestParseTripStatus(t *testing.T) {
	status, err := ParseTripStatus("IN_PROGRESS")
	if err != nil {
		t.Fatalf("ParseTripStatus menolak nilai yang sah: %v", err)
	}
	if status != TripInProgress {
		t.Fatalf("status = %s, ingin IN_PROGRESS", status)
	}

	if _, err := ParseTripStatus("TERBANG"); err == nil {
		t.Fatal("status tak dikenal harusnya ditolak")
	}
}
