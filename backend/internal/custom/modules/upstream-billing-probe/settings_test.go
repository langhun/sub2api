package upstreambillingprobe

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSettingsReaderUsesDefaultsWhenValueMissing(t *testing.T) {
	settings, err := NewSettingsService(nil).Get(context.Background())
	require.NoError(t, err)
	require.Equal(t, Settings{Enabled: true, IntervalMinutes: 30}, settings)
}
