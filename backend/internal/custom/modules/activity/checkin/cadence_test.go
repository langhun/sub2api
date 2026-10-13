package checkin

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSuspiciousDailyCadenceRequiresFourPriorSamples(t *testing.T) {
	start := time.Date(2026, 10, 1, 8, 30, 0, 0, time.UTC)
	samples := []time.Time{
		start.Add(72 * time.Hour),
		start.Add(48 * time.Hour),
		start.Add(24 * time.Hour),
		start,
	}

	require.True(t, suspiciousDailyCadence(samples, start.Add(96*time.Hour)))
}

func TestSuspiciousDailyCadenceRejectsIrregularIntervals(t *testing.T) {
	start := time.Date(2026, 10, 1, 8, 30, 0, 0, time.UTC)
	samples := []time.Time{
		start.Add(72*time.Hour + 2*time.Minute),
		start.Add(48*time.Hour + 2*time.Minute),
		start.Add(24 * time.Hour),
		start,
	}

	require.False(t, suspiciousDailyCadence(samples, start.Add(96*time.Hour+2*time.Minute)))
}

func TestSuspiciousDailyCadenceRequiresNextRequestNearExpectedTime(t *testing.T) {
	start := time.Date(2026, 10, 1, 8, 30, 0, 0, time.UTC)
	samples := []time.Time{
		start.Add(72 * time.Hour),
		start.Add(48 * time.Hour),
		start.Add(24 * time.Hour),
		start,
	}

	require.False(t, suspiciousDailyCadence(samples, start.Add(96*time.Hour+31*time.Second)))
}
