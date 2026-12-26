package settings

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFromValuesKeepsLegacyDinoSetting(t *testing.T) {
	config := FromValues(map[string]string{KeyDefaultHomepage: "DINO"})
	require.Equal(t, HomepageDino, config.DefaultHomepage)
}

func TestFromValuesKeepsPixelSetting(t *testing.T) {
	config := FromValues(map[string]string{KeyDefaultHomepage: "PIXEL"})
	require.Equal(t, HomepagePixel, config.DefaultHomepage)
}

func TestFromValuesDefaultsInvalidLegacySetting(t *testing.T) {
	config := FromValues(map[string]string{KeyDefaultHomepage: "unknown"})
	require.Equal(t, HomepageDefault, config.DefaultHomepage)
}

func TestFromValuesKeepsNewAppleHomepagesAndRandom(t *testing.T) {
	cases := []struct {
		raw      string
		expected string
	}{
		{"EDITORIAL", HomepageEditorial},
		{"portal", HomepagePortal},
		{"Gateway", HomepageGateway},
		{"showcase", HomepageShowcase},
		{"RANDOM", HomepageRandom},
	}
	for _, tc := range cases {
		config := FromValues(map[string]string{KeyDefaultHomepage: tc.raw})
		require.Equal(t, tc.expected, config.DefaultHomepage)
		values, err := Values(config)
		require.NoError(t, err)
		require.Equal(t, tc.expected, values[KeyDefaultHomepage])
	}
}

func TestValuesRejectsUnsupportedHomepage(t *testing.T) {
	_, err := Values(Config{DefaultHomepage: "other"})
	require.Error(t, err)
}
