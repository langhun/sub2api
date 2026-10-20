package repository

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestTempUnschedCacheRejectsStateFromBeforeClearGeneration(t *testing.T) {
	mini := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	cache := NewTempUnschedCache(client)
	ctx := context.Background()
	stale := &service.TempUnschedState{
		UntilUnix:          time.Now().Add(5 * time.Minute).Unix(),
		CooldownGeneration: 7,
	}
	require.NoError(t, cache.SetTempUnsched(ctx, 42, stale))
	generationCache, ok := cache.(service.TempUnschedGenerationCache)
	require.True(t, ok)
	require.NoError(t, generationCache.DeleteTempUnschedAtGeneration(ctx, 42, 8))

	require.NoError(t, cache.SetTempUnsched(ctx, 42, stale))
	state, err := cache.GetTempUnsched(ctx, 42)
	require.NoError(t, err)
	require.Nil(t, state, "a state from before the clear must not be resurrected")

	fresh := *stale
	fresh.CooldownGeneration = 8
	require.NoError(t, cache.SetTempUnsched(ctx, 42, &fresh))
	state, err = cache.GetTempUnsched(ctx, 42)
	require.NoError(t, err)
	require.Equal(t, int64(8), state.CooldownGeneration)
}
