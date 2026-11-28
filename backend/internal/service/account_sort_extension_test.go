package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountSortExtensionRestoresPreviousResolver(t *testing.T) {
	restorePrevious := RegisterAccountSortExpressionExtension(func(sortBy, extraSQL string) (string, bool) {
		if sortBy == "previous" {
			return extraSQL + " #>> '{previous}'", true
		}
		return "", false
	})
	t.Cleanup(restorePrevious)
	restoreCurrent := RegisterAccountSortExpressionExtension(func(sortBy, extraSQL string) (string, bool) {
		if sortBy == "custom" {
			return extraSQL + " #>> '{custom}'", true
		}
		return "", false
	})

	expression, ok := ResolveAccountSortExpression("custom", "extra")
	require.True(t, ok)
	require.Equal(t, "extra #>> '{custom}'", expression)

	restoreCurrent()
	expression, ok = ResolveAccountSortExpression("previous", "extra")
	require.True(t, ok)
	require.Equal(t, "extra #>> '{previous}'", expression)
}
