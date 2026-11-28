package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildSelectedSet(t *testing.T) {
	tests := []struct {
		name     string
		ids      []string
		wantNil  bool
		wantSize int
	}{
		{name: "nil input returns nil (backward compatible: create all)", ids: nil, wantNil: true},
		{name: "empty slice returns empty map (create none)", ids: []string{}, wantSize: 0},
		{name: "single ID", ids: []string{"abc-123"}, wantSize: 1},
		{name: "multiple IDs", ids: []string{"a", "b", "c"}, wantSize: 3},
		{name: "duplicate IDs are deduplicated", ids: []string{"a", "a", "b"}, wantSize: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildSelectedSet(tt.ids)
			if tt.wantNil {
				require.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			require.Len(t, got, tt.wantSize)
			for _, id := range tt.ids {
				require.Contains(t, got, id)
			}
		})
	}
}

func TestShouldCreateAccount(t *testing.T) {
	tests := []struct {
		name        string
		crsID       string
		selectedSet map[string]struct{}
		want        bool
	}{
		{name: "nil set allows all", crsID: "any-id", selectedSet: nil, want: true},
		{name: "empty set blocks all", crsID: "any-id", selectedSet: map[string]struct{}{}, want: false},
		{name: "ID in set is allowed", crsID: "abc-123", selectedSet: map[string]struct{}{"abc-123": {}, "def-456": {}}, want: true},
		{name: "ID not in set is blocked", crsID: "xyz-789", selectedSet: map[string]struct{}{"abc-123": {}, "def-456": {}}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, shouldCreateAccount(tt.crsID, tt.selectedSet))
		})
	}
}
