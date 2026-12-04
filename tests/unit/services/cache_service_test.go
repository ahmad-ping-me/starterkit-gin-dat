package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	cachesvc "github.com/ahmad-ping-me/starterkit-gin-dat/internal/app/services/cache"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testPrefix = "test_"

type cachedItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func newTestCache(t *testing.T) (*cachesvc.CacheService, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1}) // no retries: keeps "redis down" tests fast
	t.Cleanup(func() { _ = client.Close() })
	return cachesvc.NewCacheService(client, testPrefix), mr
}

func TestCacheService_SetGet_appliesPrefix(t *testing.T) {
	svc, mr := newTestCache(t)
	ctx := context.Background()

	require.NoError(t, svc.Set(ctx, "k", "v", 0))
	assert.True(t, mr.Exists(testPrefix+"k"))
	assert.False(t, mr.Exists("k"))

	val, err := svc.Get(ctx, "k")
	require.NoError(t, err)
	assert.Equal(t, "v", val)
}

func TestCacheService_Get_miss(t *testing.T) {
	svc, _ := newTestCache(t)
	_, err := svc.Get(context.Background(), "missing")
	assert.ErrorIs(t, err, cachesvc.ErrCacheMiss)
}

func TestCacheService_Set_ttlExpires(t *testing.T) {
	svc, mr := newTestCache(t)
	ctx := context.Background()

	require.NoError(t, svc.Set(ctx, "k", "v", time.Minute))
	assert.Equal(t, time.Minute, mr.TTL(testPrefix+"k"))
	mr.FastForward(time.Minute + time.Second)

	_, err := svc.Get(ctx, "k")
	assert.ErrorIs(t, err, cachesvc.ErrCacheMiss)
}

func TestCacheService_Set_negativeTTLMeansNoExpiry(t *testing.T) {
	svc, mr := newTestCache(t)
	require.NoError(t, svc.Set(context.Background(), "k", "v", -time.Second))
	assert.Equal(t, time.Duration(0), mr.TTL(testPrefix+"k"))
}

func TestCacheService_JSON_roundTrip(t *testing.T) {
	svc, _ := newTestCache(t)
	ctx := context.Background()
	in := cachedItem{ID: 7, Name: "IDR"}

	require.NoError(t, svc.SetJSON(ctx, "item", in, time.Minute))
	var out cachedItem
	require.NoError(t, svc.GetJSON(ctx, "item", &out))
	assert.Equal(t, in, out)
}

func TestCacheService_GetJSON_missAndInvalid(t *testing.T) {
	svc, mr := newTestCache(t)
	ctx := context.Background()
	var out cachedItem

	assert.ErrorIs(t, svc.GetJSON(ctx, "missing", &out), cachesvc.ErrCacheMiss)

	require.NoError(t, mr.Set(testPrefix+"bad", "{not-json"))
	err := svc.GetJSON(ctx, "bad", &out)
	require.Error(t, err)
	assert.NotErrorIs(t, err, cachesvc.ErrCacheMiss)
}

func TestCacheService_SetJSON_unencodable(t *testing.T) {
	svc, _ := newTestCache(t)
	err := svc.SetJSON(context.Background(), "k", make(chan int), 0)
	assert.Error(t, err)
}

func TestCacheService_DeleteAndHas(t *testing.T) {
	svc, _ := newTestCache(t)
	ctx := context.Background()
	require.NoError(t, svc.Set(ctx, "a", "1", 0))
	require.NoError(t, svc.Set(ctx, "b", "2", 0))

	ok, err := svc.Has(ctx, "a")
	require.NoError(t, err)
	assert.True(t, ok)

	require.NoError(t, svc.Delete(ctx, "a", "b", "missing"))
	require.NoError(t, svc.Delete(ctx))

	ok, err = svc.Has(ctx, "a")
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestCacheService_Remember_missThenHit(t *testing.T) {
	svc, _ := newTestCache(t)
	ctx := context.Background()
	calls := 0
	fn := func() (any, error) {
		calls++
		return cachedItem{ID: 1, Name: "first"}, nil
	}

	var out cachedItem
	require.NoError(t, svc.Remember(ctx, "r", time.Minute, &out, fn))
	assert.Equal(t, cachedItem{ID: 1, Name: "first"}, out)

	var again cachedItem
	require.NoError(t, svc.Remember(ctx, "r", time.Minute, &again, fn))
	assert.Equal(t, out, again)
	assert.Equal(t, 1, calls, "callback must not run on cache hit")
}

func TestCacheService_Remember_callbackErrorNotCached(t *testing.T) {
	svc, _ := newTestCache(t)
	ctx := context.Background()
	wantErr := errors.New("db down")

	var out cachedItem
	err := svc.Remember(ctx, "r", time.Minute, &out, func() (any, error) { return nil, wantErr })
	assert.ErrorIs(t, err, wantErr)

	ok, err := svc.Has(ctx, "r")
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestCacheService_Remember_unencodableResult(t *testing.T) {
	svc, _ := newTestCache(t)
	var out cachedItem
	err := svc.Remember(context.Background(), "r", 0, &out, func() (any, error) { return make(chan int), nil })
	assert.Error(t, err)
}

func TestCacheService_redisDown_returnsErrors(t *testing.T) {
	svc, mr := newTestCache(t)
	ctx := context.Background()
	mr.Close()

	_, err := svc.Get(ctx, "k")
	assert.Error(t, err)
	assert.NotErrorIs(t, err, cachesvc.ErrCacheMiss)
	assert.Error(t, svc.Set(ctx, "k", "v", 0))
	assert.Error(t, svc.Delete(ctx, "k"))
	_, err = svc.Has(ctx, "k")
	assert.Error(t, err)

	var out cachedItem
	err = svc.Remember(ctx, "k", 0, &out, func() (any, error) { return cachedItem{}, nil })
	assert.Error(t, err)
}
