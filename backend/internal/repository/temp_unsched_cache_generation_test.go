package repository

import (
	"context"
	"fmt"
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

func TestTempUnschedCacheNewGenerationCanReplaceLongerOldCooldown(t *testing.T) {
	mini := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	cache := NewTempUnschedCache(client)
	ctx := context.Background()
	old := &service.TempUnschedState{
		UntilUnix:          time.Now().Add(time.Hour).Unix(),
		CooldownGeneration: 7,
	}
	require.NoError(t, cache.SetTempUnsched(ctx, 42, old))

	fresh := &service.TempUnschedState{
		UntilUnix:          time.Now().Add(time.Minute).Unix(),
		CooldownGeneration: 8,
	}
	require.NoError(t, cache.SetTempUnsched(ctx, 42, fresh))

	state, err := cache.GetTempUnsched(ctx, 42)
	require.NoError(t, err)
	require.Equal(t, fresh.UntilUnix, state.UntilUnix)
	require.Equal(t, int64(8), state.CooldownGeneration)
}

func TestTempUnschedCacheStaleGenerationDeleteKeepsNewerState(t *testing.T) {
	mini := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	cache := NewTempUnschedCache(client)
	ctx := context.Background()
	fresh := &service.TempUnschedState{
		UntilUnix:          time.Now().Add(time.Minute).Unix(),
		CooldownGeneration: 8,
	}
	require.NoError(t, cache.SetTempUnsched(ctx, 42, fresh))
	generationCache, ok := cache.(service.TempUnschedGenerationCache)
	require.True(t, ok)

	require.NoError(t, generationCache.DeleteTempUnschedAtGeneration(ctx, 42, 7))

	state, err := cache.GetTempUnsched(ctx, 42)
	require.NoError(t, err)
	require.Equal(t, fresh, state, "a stale clear must not delete a newer cached cooldown")
}

func TestTempUnschedCacheDeleteAtGenerationPreservesCooldownWrittenAfterClear(t *testing.T) {
	mini := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	cache := NewTempUnschedCache(client)
	ctx := context.Background()
	fresh := &service.TempUnschedState{
		UntilUnix:          time.Now().Add(time.Minute).Unix(),
		CooldownGeneration: 8,
	}
	require.NoError(t, cache.SetTempUnsched(ctx, 42, fresh))
	generationCache, ok := cache.(service.TempUnschedGenerationCache)
	require.True(t, ok)

	require.NoError(t, generationCache.DeleteTempUnschedAtGeneration(ctx, 42, 8))

	state, err := cache.GetTempUnsched(ctx, 42)
	require.NoError(t, err)
	require.Equal(t, fresh, state, "a delayed clear must not remove a cooldown written in the same current generation")
}

func TestTempUnschedCacheReplacesLegacyStateWithoutGeneration(t *testing.T) {
	mini := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	key := fmt.Sprintf("%s%d", tempUnschedPrefix, 42)
	require.NoError(t, client.Set(context.Background(), key, `{"until_unix":1792563665}`, time.Hour).Err())

	fresh := &service.TempUnschedState{
		UntilUnix:          time.Now().Add(time.Minute).Unix(),
		CooldownGeneration: 1,
	}
	cache := NewTempUnschedCache(client)
	require.NoError(t, cache.SetTempUnsched(context.Background(), 42, fresh))

	state, err := cache.GetTempUnsched(context.Background(), 42)
	require.NoError(t, err)
	require.Equal(t, fresh, state, "legacy cache entries without a generation must not block the first current-generation cooldown")
}
