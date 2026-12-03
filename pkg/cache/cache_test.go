package cache

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ptypes "github.com/traefik/paerser/types"
)

func TestParseSize(t *testing.T) {
	testCases := []struct {
		in       string
		expected int64
		wantErr  bool
	}{
		{in: "1024", expected: 1024},
		{in: "1Ki", expected: 1024},
		{in: "256Mi", expected: 256 << 20},
		{in: "1Gi", expected: 1 << 30},
		{in: "2M", expected: 2_000_000},
		{in: " 3 K ", expected: 3000},
		{in: "", wantErr: true},
		{in: "1.5Gi", wantErr: true},
		{in: "-1", wantErr: true},
		{in: "1Xi", wantErr: true},
	}

	for _, test := range testCases {
		t.Run(test.in, func(t *testing.T) {
			got, err := ParseSize(test.in)
			if test.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expected, got)
		})
	}
}

func TestConfiguration_Validate(t *testing.T) {
	testCases := []struct {
		desc    string
		conf    *Configuration
		wantErr bool
	}{
		{desc: "nil", conf: nil},
		{desc: "defaults", conf: &Configuration{Stores: map[string]*StoreConfig{"a": {Memory: &MemoryConfig{}}}}},
		{desc: "no tier", conf: &Configuration{Stores: map[string]*StoreConfig{"a": {}}}, wantErr: true},
		{desc: "object above size", conf: &Configuration{Stores: map[string]*StoreConfig{"a": {Memory: &MemoryConfig{MaxSize: "1Mi", MaxObjectSize: "2Mi"}}}}, wantErr: true},
		{desc: "invalid size", conf: &Configuration{Stores: map[string]*StoreConfig{"a": {Memory: &MemoryConfig{MaxSize: "lots"}}}}, wantErr: true},
		{desc: "negative ttl", conf: &Configuration{Stores: map[string]*StoreConfig{"a": {Memory: &MemoryConfig{MaxTTL: ptypes.Duration(-time.Second)}}}}, wantErr: true},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			err := test.conf.Validate()
			if test.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func newEntry(key string, bodySize int, expires time.Time, vary ...string) *Entry {
	e := &Entry{Key: key, Status: 200, Body: make([]byte, bodySize), Stored: time.Now(), Expires: expires}
	if len(vary) > 0 {
		e.VaryNames = []string{"Accept-Encoding"}
		e.VaryValues = vary
	}
	return e
}

func newTestMemoryTier(t *testing.T, conf *MemoryConfig) *memoryTier {
	t.Helper()

	tier, err := newMemoryTier("test", conf)
	require.NoError(t, err)
	return tier
}

func TestMemoryTier_variants(t *testing.T) {
	tier := newTestMemoryTier(t, &MemoryConfig{MaxSize: "1Mi", MaxObjectSize: "64Ki"})
	ctx := t.Context()
	expires := time.Now().Add(time.Minute)

	require.NoError(t, tier.Set(ctx, newEntry("k", 10, expires, "gzip")))
	require.NoError(t, tier.Set(ctx, newEntry("k", 20, expires, "br")))
	require.NoError(t, tier.Set(ctx, newEntry("k", 30, expires, "gzip")))

	got, err := tier.Get(ctx, "k")
	require.NoError(t, err)
	require.Len(t, got, 2)
	bodies := map[string]int{}
	for _, e := range got {
		bodies[e.VaryValues[0]] = len(e.Body)
	}
	assert.Equal(t, map[string]int{"gzip": 30, "br": 20}, bodies)
	assert.Equal(t, int64(2), tier.objects.Load())

	for i := range maxVariants + 4 {
		require.NoError(t, tier.Set(ctx, newEntry("many", 1, expires, strconv.Itoa(i))))
	}
	got, err = tier.Get(ctx, "many")
	require.NoError(t, err)
	assert.Len(t, got, maxVariants)

	require.NoError(t, tier.Delete(ctx, "k"))
	got, err = tier.Get(ctx, "k")
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestMemoryTier_evictsLeastRecentlyUsed(t *testing.T) {
	// A single shard, so that the order of the keys alone decides.
	tier := newTestMemoryTier(t, &MemoryConfig{MaxSize: "40Ki", MaxObjectSize: "16Ki"})
	require.Len(t, tier.shards, 1)

	ctx := context.Background()
	expires := time.Now().Add(time.Minute)

	require.NoError(t, tier.Set(ctx, newEntry("a", 12<<10, expires)))
	require.NoError(t, tier.Set(ctx, newEntry("b", 12<<10, expires)))
	_, _ = tier.Get(ctx, "a")
	require.NoError(t, tier.Set(ctx, newEntry("c", 12<<10, expires)))
	require.NoError(t, tier.Set(ctx, newEntry("d", 12<<10, expires)))

	for key, present := range map[string]bool{"a": true, "b": false, "c": true, "d": true} {
		got, err := tier.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, present, len(got) > 0, key)
	}
	assert.LessOrEqual(t, tier.bytes.Load(), int64(40<<10))
}

func TestMemoryTier_limits(t *testing.T) {
	now := time.Now()
	tier := newTestMemoryTier(t, &MemoryConfig{MaxSize: "1Mi", MaxObjectSize: "1Ki", MaxTTL: ptypes.Duration(time.Second)})
	tier.now = func() time.Time { return now }
	ctx := t.Context()

	require.NoError(t, tier.Set(ctx, newEntry("big", 2<<10, now.Add(time.Hour))))
	got, err := tier.Get(ctx, "big")
	require.NoError(t, err)
	assert.Empty(t, got)

	require.NoError(t, tier.Set(ctx, newEntry("short", 10, now.Add(time.Hour))))
	got, err = tier.Get(ctx, "short")
	require.NoError(t, err)
	assert.Len(t, got, 1)

	now = now.Add(2 * time.Second)
	got, err = tier.Get(ctx, "short")
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Zero(t, tier.bytes.Load())
	assert.Zero(t, tier.objects.Load())
}

func TestStore_flight(t *testing.T) {
	store, err := NewStore("flight", &StoreConfig{Memory: &MemoryConfig{}})
	require.NoError(t, err)

	f, leader := store.Join("k")
	require.True(t, leader)

	g, leader := store.Join("k")
	require.False(t, leader)
	assert.Same(t, f, g)

	store.Land("k", f)
	select {
	case <-g.Done():
	default:
		t.Fatal("the flight did not land")
	}

	_, leader = store.Join("k")
	assert.True(t, leader)
}

func TestStore_userHash(t *testing.T) {
	store, err := NewStore("user", &StoreConfig{Memory: &MemoryConfig{}})
	require.NoError(t, err)

	a := store.UserHash([]string{"Authorization:Bearer a"})
	assert.Equal(t, a, store.UserHash([]string{"Authorization:Bearer a"}))
	assert.NotEqual(t, a, store.UserHash([]string{"Authorization:Bearer b"}))
	assert.NotContains(t, a, "Bearer")
}

func TestLookup(t *testing.T) {
	require.NoError(t, Configure(&Configuration{Stores: map[string]*StoreConfig{"files": {Memory: &MemoryConfig{}}}}))
	t.Cleanup(func() { current.Store(nil) })

	s, err := Lookup("files")
	require.NoError(t, err)
	assert.Equal(t, "files", s.Name())

	s, err = Lookup("")
	require.NoError(t, err)
	assert.Equal(t, DefaultStoreName, s.Name())

	_, err = Lookup("missing")
	assert.Error(t, err)
}

func TestMemoryTier_varyRespectsMaxSize(t *testing.T) {
	testCases := []struct {
		desc          string
		maxSize       string
		maxObjectSize string
		limit         int64
	}{
		{desc: "64Ki with 16Ki objects", maxSize: "64Ki", maxObjectSize: "16Ki", limit: 64 * 1024},
		{desc: "16Ki equal to maxObjectSize", maxSize: "16Ki", maxObjectSize: "16Ki", limit: 16 * 1024},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			tier, err := newMemoryTier("test", &MemoryConfig{
				MaxSize:       test.maxSize,
				MaxObjectSize: test.maxObjectSize,
			})
			require.NoError(t, err)

			payload := make([]byte, 12*1024)
			for i := range maxVariants {
				e := &Entry{
					Key:        "https://example.com/resource",
					Status:     200,
					Body:       payload,
					VaryNames:  []string{"Accept-Encoding"},
					VaryValues: []string{"enc-" + string(rune('a'+i))},
					Expires:    time.Now().Add(time.Minute),
				}
				require.NoError(t, tier.Set(t.Context(), e))
				assert.LessOrEqual(t, tier.bytes.Load(), test.limit)
			}

			// The most recently written variant must still be present.
			got, err := tier.Get(t.Context(), "https://example.com/resource")
			require.NoError(t, err)
			require.NotEmpty(t, got)
			assert.Equal(t, []string{"enc-" + string(rune('a'+maxVariants-1))}, got[len(got)-1].VaryValues)
		})
	}
}
