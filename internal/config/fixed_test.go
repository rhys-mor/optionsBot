package config

import "testing"

func TestFixedStopCapPct(t *testing.T) {
	if FixedStopCapPct <= 0 {
		t.Fatalf("FixedStopCapPct should be positive, got %d", FixedStopCapPct)
	}
}