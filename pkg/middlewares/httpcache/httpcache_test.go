package httpcache

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ptypes "github.com/traefik/paerser/types"
	"github.com/traefik/traefik/v3/pkg/cache"
	"github.com/traefik/traefik/v3/pkg/config/dynamic"
	"github.com/traefik/traefik/v3/pkg/middlewares/compress"
)

type backend struct {
	calls   atomic.Int32
	handler http.HandlerFunc
}

func (b *backend) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	b.calls.Add(1)
	b.handler(rw, req)
}

func respond(header map[string]string, status int, body string) http.HandlerFunc {
	return func(rw http.ResponseWriter, _ *http.Request) {
		for k, v := range header {
			rw.Header().Set(k, v)
		}
		rw.WriteHeader(status)
		_, _ = rw.Write([]byte(body))
	}
}

func newHandler(t *testing.T, config dynamic.HTTPCache, next http.Handler) *handler {
	t.Helper()

	h, err := New(t.Context(), next, config, "test")
	require.NoError(t, err)

	store, err := cache.NewStore(t.Name(), &cache.StoreConfig{Memory: &cache.MemoryConfig{MaxSize: "8Mi", MaxObjectSize: "1Mi"}})
	require.NoError(t, err)

	hh := h.(*handler)
	hh.store = store
	return hh
}

func do(h http.Handler, method, target string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHTTPCache_hit(t *testing.T) {
	b := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60", "Content-Type": "text/plain"}, http.StatusOK, "hello")}
	h := newHandler(t, dynamic.HTTPCache{}, b)

	first := do(h, http.MethodGet, "http://api.test/items?id=1", nil)
	assert.Equal(t, "hello", first.Body.String())
	assert.Equal(t, statusMiss, first.Header().Get(headerXCacheStatus))
	assert.Equal(t, "traefix; fwd=uri-miss; fwd-status=200", first.Header().Get(headerCacheStatus))

	second := do(h, http.MethodGet, "http://api.test/items?id=1", nil)
	assert.Equal(t, http.StatusOK, second.Code)
	assert.Equal(t, "hello", second.Body.String())
	assert.Equal(t, "text/plain", second.Header().Get("Content-Type"))
	assert.Equal(t, statusHit, second.Header().Get(headerXCacheStatus))
	assert.True(t, strings.HasPrefix(second.Header().Get(headerCacheStatus), "traefix; hit; ttl="))
	assert.Equal(t, "0", second.Header().Get("Age"))

	do(h, http.MethodGet, "http://api.test/items?id=2", nil)
	assert.Equal(t, int32(2), b.calls.Load())
}

func TestHTTPCache_ttl(t *testing.T) {
	now := time.Now()

	testCases := []struct {
		desc        string
		config      dynamic.HTTPCache
		header      map[string]string
		advance     time.Duration
		expectCalls int32
	}{
		{
			desc:        "fresh",
			header:      map[string]string{"Cache-Control": "max-age=60"},
			advance:     30 * time.Second,
			expectCalls: 1,
		},
		{
			desc:        "expired",
			header:      map[string]string{"Cache-Control": "max-age=60"},
			advance:     61 * time.Second,
			expectCalls: 2,
		},
		{
			desc:        "maxTtl cuts the backend lifetime",
			config:      dynamic.HTTPCache{MaxTTL: ptypes.Duration(10 * time.Second)},
			header:      map[string]string{"Cache-Control": "max-age=3600"},
			advance:     11 * time.Second,
			expectCalls: 2,
		},
		{
			desc:        "s-maxage wins over max-age",
			header:      map[string]string{"Cache-Control": "max-age=1, s-maxage=60"},
			advance:     30 * time.Second,
			expectCalls: 1,
		},
		{
			desc:        "age is deducted",
			header:      map[string]string{"Cache-Control": "max-age=60", "Age": "50"},
			advance:     15 * time.Second,
			expectCalls: 2,
		},
		{
			desc:        "expires",
			header:      map[string]string{"Expires": now.Add(time.Minute).UTC().Format(http.TimeFormat), "Date": now.UTC().Format(http.TimeFormat)},
			advance:     30 * time.Second,
			expectCalls: 1,
		},
		{
			desc:        "no lifetime and no default",
			advance:     time.Second,
			expectCalls: 2,
		},
		{
			desc:        "default lifetime",
			config:      dynamic.HTTPCache{DefaultTTL: ptypes.Duration(30 * time.Second)},
			advance:     10 * time.Second,
			expectCalls: 1,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			clock := now
			b := &backend{handler: respond(test.header, http.StatusOK, "body")}
			h := newHandler(t, test.config, b)
			h.now = func() time.Time { return clock }

			do(h, http.MethodGet, "http://api.test/", nil)
			clock = clock.Add(test.advance)
			do(h, http.MethodGet, "http://api.test/", nil)

			assert.Equal(t, test.expectCalls, b.calls.Load())
		})
	}
}

func TestHTTPCache_notStored(t *testing.T) {
	testCases := []struct {
		desc   string
		config dynamic.HTTPCache
		header map[string]string
		status int
	}{
		{desc: "no-store", header: map[string]string{"Cache-Control": "max-age=60, no-store"}},
		{desc: "no-cache", header: map[string]string{"Cache-Control": "max-age=60, no-cache"}},
		{desc: "private", header: map[string]string{"Cache-Control": "private, max-age=60"}},
		{desc: "set-cookie", header: map[string]string{"Cache-Control": "max-age=60", "Set-Cookie": "a=b"}},
		{desc: "vary star", header: map[string]string{"Cache-Control": "max-age=60", "Vary": "*"}},
		{desc: "excluded status", config: dynamic.HTTPCache{ExcludedResponseCodes: []string{"500-599"}}, header: map[string]string{"Cache-Control": "max-age=60"}, status: http.StatusServiceUnavailable},
		{desc: "default lifetime on a non heuristic status", config: dynamic.HTTPCache{DefaultTTL: ptypes.Duration(time.Minute)}, status: http.StatusForbidden},
		{desc: "invalid expires", header: map[string]string{"Expires": "0"}},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			b := &backend{handler: respond(test.header, max(test.status, http.StatusOK), "body")}
			h := newHandler(t, test.config, b)

			do(h, http.MethodGet, "http://api.test/", nil)
			rec := do(h, http.MethodGet, "http://api.test/", nil)

			assert.Equal(t, int32(2), b.calls.Load())
			assert.Equal(t, statusMiss, rec.Header().Get(headerXCacheStatus))
		})
	}
}

func TestHTTPCache_privateFields(t *testing.T) {
	b := &backend{handler: respond(map[string]string{"Cache-Control": `private="X-User", max-age=60`, "X-User": "alice"}, http.StatusOK, "body")}
	h := newHandler(t, dynamic.HTTPCache{}, b)

	first := do(h, http.MethodGet, "http://api.test/", nil)
	assert.Equal(t, "alice", first.Header().Get("X-User"))

	second := do(h, http.MethodGet, "http://api.test/", nil)
	assert.Equal(t, statusHit, second.Header().Get(headerXCacheStatus))
	assert.Empty(t, second.Header().Get("X-User"))
}

func TestHTTPCache_users(t *testing.T) {
	echo := func(rw http.ResponseWriter, req *http.Request) {
		rw.Header().Set("Cache-Control", "max-age=60")
		_, _ = fmt.Fprint(rw, req.Header.Get("Authorization"), req.Header.Get("Cookie"))
	}

	t.Run("authorization bypasses", func(t *testing.T) {
		b := &backend{handler: echo}
		h := newHandler(t, dynamic.HTTPCache{}, b)

		do(h, http.MethodGet, "http://api.test/", map[string]string{"Authorization": "Bearer a"})
		rec := do(h, http.MethodGet, "http://api.test/", map[string]string{"Authorization": "Bearer a"})
		assert.Equal(t, int32(2), b.calls.Load())
		assert.Equal(t, statusBypass, rec.Header().Get(headerXCacheStatus))
		assert.Equal(t, "traefix; fwd=bypass; fwd-status=200", rec.Header().Get(headerCacheStatus))

		// A response to an authorized request is not stored for the others either.
		do(h, http.MethodGet, "http://api.test/", nil)
		assert.Equal(t, int32(3), b.calls.Load())
	})

	t.Run("per user", func(t *testing.T) {
		b := &backend{handler: echo}
		h := newHandler(t, dynamic.HTTPCache{PerUser: &dynamic.HTTPCachePerUser{Headers: []string{"authorization"}}}, b)

		do(h, http.MethodGet, "http://api.test/", map[string]string{"Authorization": "Bearer a"})
		do(h, http.MethodGet, "http://api.test/", map[string]string{"Authorization": "Bearer b"})
		a := do(h, http.MethodGet, "http://api.test/", map[string]string{"Authorization": "Bearer a"})
		bb := do(h, http.MethodGet, "http://api.test/", map[string]string{"Authorization": "Bearer b"})

		assert.Equal(t, int32(2), b.calls.Load())
		assert.Equal(t, "Bearer a", a.Body.String())
		assert.Equal(t, "Bearer b", bb.Body.String())
	})

	t.Run("cookie bypasses", func(t *testing.T) {
		b := &backend{handler: echo}
		h := newHandler(t, dynamic.HTTPCache{}, b)

		do(h, http.MethodGet, "http://api.test/", map[string]string{"Cookie": "session=1"})
		do(h, http.MethodGet, "http://api.test/", map[string]string{"Cookie": "session=1"})
		assert.Equal(t, int32(2), b.calls.Load())
	})

	t.Run("ignored cookies", func(t *testing.T) {
		b := &backend{handler: echo}
		h := newHandler(t, dynamic.HTTPCache{IgnoreRequestCookies: true}, b)

		do(h, http.MethodGet, "http://api.test/", map[string]string{"Cookie": "_ga=1"})
		do(h, http.MethodGet, "http://api.test/", map[string]string{"Cookie": "_ga=2"})
		assert.Equal(t, int32(1), b.calls.Load())
	})

	t.Run("per user cookie", func(t *testing.T) {
		b := &backend{handler: echo}
		h := newHandler(t, dynamic.HTTPCache{PerUser: &dynamic.HTTPCachePerUser{Cookies: []string{"session"}}}, b)

		do(h, http.MethodGet, "http://api.test/", map[string]string{"Cookie": "session=1; _ga=1"})
		do(h, http.MethodGet, "http://api.test/", map[string]string{"Cookie": "session=1; _ga=2"})
		do(h, http.MethodGet, "http://api.test/", map[string]string{"Cookie": "session=2"})
		assert.Equal(t, int32(2), b.calls.Load())
	})
}

func TestHTTPCache_key(t *testing.T) {
	b := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60"}, http.StatusOK, "body")}
	h := newHandler(t, dynamic.HTTPCache{Key: &dynamic.HTTPCacheKey{
		SortQuery:          true,
		IgnoredQueryParams: []string{"utm_source"},
		Headers:            []string{"X-Tenant"},
	}}, b)

	do(h, http.MethodGet, "http://api.test/p?b=2&a=1&utm_source=x", map[string]string{"X-Tenant": "t1"})
	do(h, http.MethodGet, "http://API.test/p?a=1&b=2", map[string]string{"X-Tenant": "t1"})
	assert.Equal(t, int32(1), b.calls.Load())

	do(h, http.MethodGet, "http://api.test/p?a=1&b=2", map[string]string{"X-Tenant": "t2"})
	do(h, http.MethodGet, "https://api.test/p?a=1&b=2", map[string]string{"X-Tenant": "t1"})
	assert.Equal(t, int32(3), b.calls.Load())
}

func TestHTTPCache_ignoredQueryKeepsOrder(t *testing.T) {
	b := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60"}, http.StatusOK, "body")}
	h := newHandler(t, dynamic.HTTPCache{Key: &dynamic.HTTPCacheKey{IgnoredQueryParams: []string{"utm_source"}}}, b)

	do(h, http.MethodGet, "http://api.test/p?b=2&utm_source=x&a=1", nil)
	do(h, http.MethodGet, "http://api.test/p?b=2&a=1", nil)
	assert.Equal(t, int32(1), b.calls.Load())

	do(h, http.MethodGet, "http://api.test/p?a=1&b=2", nil)
	assert.Equal(t, int32(2), b.calls.Load())
}

func TestHTTPCache_vary(t *testing.T) {
	b := &backend{handler: func(rw http.ResponseWriter, req *http.Request) {
		rw.Header().Set("Cache-Control", "max-age=60")
		rw.Header().Set("Vary", "Accept-Encoding, accept-language")
		_, _ = fmt.Fprint(rw, req.Header.Get("Accept-Language"))
	}}
	h := newHandler(t, dynamic.HTTPCache{}, b)

	do(h, http.MethodGet, "http://api.test/", map[string]string{"Accept-Encoding": "gzip, br", "Accept-Language": "pt"})
	same := do(h, http.MethodGet, "http://api.test/", map[string]string{"Accept-Encoding": "br,gzip", "Accept-Language": "pt"})
	assert.Equal(t, int32(1), b.calls.Load())
	assert.Equal(t, "pt", same.Body.String())

	other := do(h, http.MethodGet, "http://api.test/", map[string]string{"Accept-Encoding": "gzip, br", "Accept-Language": "en"})
	assert.Equal(t, int32(2), b.calls.Load())
	assert.Equal(t, "en", other.Body.String())
	assert.Equal(t, "traefix; fwd=vary-miss; fwd-status=200", other.Header().Get(headerCacheStatus))

	do(h, http.MethodGet, "http://api.test/", map[string]string{"Accept-Encoding": "gzip", "Accept-Language": "pt"})
	assert.Equal(t, int32(3), b.calls.Load())
}

func TestHTTPCache_headAndRange(t *testing.T) {
	b := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60", "ETag": `"v1"`}, http.StatusOK, "0123456789")}
	h := newHandler(t, dynamic.HTTPCache{}, b)

	// A miss with a range is not stored.
	rangeMiss := do(h, http.MethodGet, "http://api.test/", map[string]string{"Range": "bytes=0-1"})
	assert.Equal(t, statusMiss, rangeMiss.Header().Get(headerXCacheStatus))
	head := do(h, http.MethodHead, "http://api.test/", nil)
	assert.Equal(t, statusMiss, head.Header().Get(headerXCacheStatus))

	do(h, http.MethodGet, "http://api.test/", nil)
	assert.Equal(t, int32(3), b.calls.Load())

	head = do(h, http.MethodHead, "http://api.test/", nil)
	assert.Equal(t, statusHit, head.Header().Get(headerXCacheStatus))
	assert.Empty(t, head.Body.String())
	assert.Equal(t, "10", head.Header().Get("Content-Length"))

	part := do(h, http.MethodGet, "http://api.test/", map[string]string{"Range": "bytes=2-4"})
	assert.Equal(t, http.StatusPartialContent, part.Code)
	assert.Equal(t, "234", part.Body.String())

	notModified := do(h, http.MethodGet, "http://api.test/", map[string]string{"If-None-Match": `"v1"`})
	assert.Equal(t, http.StatusNotModified, notModified.Code)

	assert.Equal(t, int32(3), b.calls.Load())
}

func TestHTTPCache_nonOKStatus(t *testing.T) {
	b := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60"}, http.StatusNotFound, "missing")}
	h := newHandler(t, dynamic.HTTPCache{}, b)

	do(h, http.MethodGet, "http://api.test/", nil)
	rec := do(h, http.MethodGet, "http://api.test/", nil)

	assert.Equal(t, int32(1), b.calls.Load())
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, "missing", rec.Body.String())
	assert.Equal(t, "7", rec.Header().Get("Content-Length"))
}

func TestHTTPCache_clientNoCache(t *testing.T) {
	b := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60"}, http.StatusOK, "body")}

	h := newHandler(t, dynamic.HTTPCache{}, b)
	do(h, http.MethodGet, "http://api.test/", nil)
	refresh := do(h, http.MethodGet, "http://api.test/", map[string]string{"Cache-Control": "no-cache"})
	assert.Equal(t, "traefix; fwd=request; fwd-status=200", refresh.Header().Get(headerCacheStatus))
	do(h, http.MethodGet, "http://api.test/", map[string]string{"Pragma": "no-cache"})
	assert.Equal(t, int32(3), b.calls.Load())

	ignore := newHandler(t, dynamic.HTTPCache{IgnoreClientNoCache: true}, b)
	do(ignore, http.MethodGet, "http://api.test/", nil)
	do(ignore, http.MethodGet, "http://api.test/", map[string]string{"Cache-Control": "max-age=0"})
	assert.Equal(t, int32(4), b.calls.Load())
}

func TestHTTPCache_tooLarge(t *testing.T) {
	big := strings.Repeat("x", 2<<20)

	t.Run("announced", func(t *testing.T) {
		b := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60", "Content-Length": strconv.Itoa(len(big))}, http.StatusOK, big)}
		h := newHandler(t, dynamic.HTTPCache{}, b)

		do(h, http.MethodGet, "http://api.test/", nil)
		rec := do(h, http.MethodGet, "http://api.test/", nil)
		assert.Equal(t, int32(2), b.calls.Load())
		assert.Len(t, rec.Body.String(), len(big))
	})

	t.Run("streamed", func(t *testing.T) {
		b := &backend{handler: func(rw http.ResponseWriter, _ *http.Request) {
			rw.Header().Set("Cache-Control", "max-age=60")
			for range 4 {
				_, _ = rw.Write([]byte(big[:len(big)/4]))
			}
		}}
		h := newHandler(t, dynamic.HTTPCache{}, b)

		do(h, http.MethodGet, "http://api.test/", nil)
		rec := do(h, http.MethodGet, "http://api.test/", nil)
		assert.Equal(t, int32(2), b.calls.Load())
		assert.Len(t, rec.Body.String(), len(big))
	})
}

func TestHTTPCache_collapsing(t *testing.T) {
	const clients = 100

	run := func(h http.Handler) time.Duration {
		start := time.Now()
		var wg sync.WaitGroup
		for range clients {
			wg.Go(func() {
				rec := do(h, http.MethodGet, "http://api.test/slow", nil)
				assert.Equal(t, "body", rec.Body.String())
			})
		}
		wg.Wait()
		return time.Since(start)
	}

	t.Run("storable", func(t *testing.T) {
		release := make(chan struct{})
		b := &backend{handler: func(rw http.ResponseWriter, _ *http.Request) {
			<-release
			rw.Header().Set("Cache-Control", "max-age=60")
			_, _ = rw.Write([]byte("body"))
		}}
		h := newHandler(t, dynamic.HTTPCache{}, b)

		go func() {
			// Lets the clients reach the flight before the leader answers.
			time.Sleep(100 * time.Millisecond)
			close(release)
		}()
		run(h)

		assert.Equal(t, int32(1), b.calls.Load())
	})

	t.Run("not storable", func(t *testing.T) {
		b := &backend{handler: func(rw http.ResponseWriter, _ *http.Request) {
			time.Sleep(20 * time.Millisecond)
			rw.Header().Set("Cache-Control", "no-store")
			_, _ = rw.Write([]byte("body"))
		}}
		h := newHandler(t, dynamic.HTTPCache{}, b)

		do(h, http.MethodGet, "http://api.test/slow", nil)
		elapsed := run(h)

		assert.Equal(t, int32(clients+1), b.calls.Load())
		// Serialized, the requests would take clients × 20ms.
		assert.Less(t, elapsed, clients*20*time.Millisecond/4)
	})

	t.Run("disabled", func(t *testing.T) {
		release := make(chan struct{})
		b := &backend{handler: func(rw http.ResponseWriter, _ *http.Request) {
			<-release
			rw.Header().Set("Cache-Control", "max-age=60")
			_, _ = rw.Write([]byte("body"))
		}}
		zero := ptypes.Duration(0)
		h := newHandler(t, dynamic.HTTPCache{Lock: &dynamic.HTTPCacheLock{Timeout: &zero}}, b)

		go func() {
			time.Sleep(100 * time.Millisecond)
			close(release)
		}()
		run(h)

		assert.Greater(t, b.calls.Load(), int32(1))
	})

	t.Run("lock timeout", func(t *testing.T) {
		release := make(chan struct{})
		var first atomic.Bool
		b := &backend{handler: func(rw http.ResponseWriter, _ *http.Request) {
			if first.CompareAndSwap(false, true) {
				<-release
			}
			rw.Header().Set("Cache-Control", "max-age=60")
			_, _ = rw.Write([]byte("body"))
		}}
		timeout := ptypes.Duration(50 * time.Millisecond)
		h := newHandler(t, dynamic.HTTPCache{Lock: &dynamic.HTTPCacheLock{Timeout: &timeout}}, b)

		done := make(chan struct{})
		go func() {
			defer close(done)
			do(h, http.MethodGet, "http://api.test/slow", nil)
		}()
		time.Sleep(20 * time.Millisecond)

		// The leader is stuck: past the timeout, the request goes to the backend without storing.
		rec := do(h, http.MethodGet, "http://api.test/slow", nil)
		assert.Equal(t, "body", rec.Body.String())
		close(release)
		<-done

		hit := do(h, http.MethodGet, "http://api.test/slow", nil)
		assert.Equal(t, statusHit, hit.Header().Get(headerXCacheStatus))
		assert.Equal(t, int32(2), b.calls.Load())
	})
}

func TestHTTPCache_passThrough(t *testing.T) {
	b := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60"}, http.StatusOK, "body")}
	h := newHandler(t, dynamic.HTTPCache{DisableCacheStatusHeader: true}, b)

	do(h, http.MethodPost, "http://api.test/", nil)
	do(h, http.MethodPost, "http://api.test/", nil)
	do(h, http.MethodGet, "http://api.test/ws", map[string]string{"Upgrade": "websocket", "Connection": "Upgrade"})
	do(h, http.MethodGet, "http://api.test/ws", map[string]string{"Upgrade": "websocket", "Connection": "Upgrade"})
	assert.Equal(t, int32(4), b.calls.Load())

	do(h, http.MethodGet, "http://api.test/", nil)
	rec := do(h, http.MethodGet, "http://api.test/", nil)
	assert.Equal(t, int32(5), b.calls.Load())
	assert.Empty(t, rec.Header().Get(headerCacheStatus))
	assert.Empty(t, rec.Header().Get(headerXCacheStatus))
}

func TestHTTPCache_backendCacheStatus(t *testing.T) {
	b := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60", "Cache-Status": "origin; fwd=miss"}, http.StatusOK, "body")}
	h := newHandler(t, dynamic.HTTPCache{}, b)

	miss := do(h, http.MethodGet, "http://api.test/", nil)
	assert.Equal(t, []string{"origin; fwd=miss", "traefix; fwd=uri-miss; fwd-status=200"}, miss.Header().Values(headerCacheStatus))

	hit := do(h, http.MethodGet, "http://api.test/", nil)
	assert.Len(t, hit.Header().Values(headerCacheStatus), 1)
}

func TestNew_errors(t *testing.T) {
	testCases := []struct {
		desc   string
		config dynamic.HTTPCache
	}{
		{desc: "unknown store", config: dynamic.HTTPCache{Store: "missing"}},
		{desc: "unsafe method", config: dynamic.HTTPCache{Methods: []string{"POST"}}},
		{desc: "invalid status range", config: dynamic.HTTPCache{ExcludedResponseCodes: []string{"abc"}}},
		{desc: "negative ttl", config: dynamic.HTTPCache{MaxTTL: ptypes.Duration(-time.Second)}},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			_, err := New(t.Context(), http.NotFoundHandler(), test.config, "test")
			assert.Error(t, err)
		})
	}
}

func TestNormalizeAcceptEncoding(t *testing.T) {
	assert.Equal(t, "br,gzip", normalizeAcceptEncoding("gzip, br"))
	assert.Equal(t, "br,gzip", normalizeAcceptEncoding("BR;q=1.0 ,gzip"))
	assert.Equal(t, "gzip", normalizeAcceptEncoding("gzip, br;q=0"))
	assert.Equal(t, "br;q=0.5,gzip", normalizeAcceptEncoding("gzip, br;q=0.5"))
	assert.Empty(t, normalizeAcceptEncoding(""))
}

func TestParseCacheControl(t *testing.T) {
	cc := parseCacheControl([]string{`private="Set-Cookie, X-User", max-age=60`, "Public"})

	unqualified, strip := cc.private()
	assert.False(t, unqualified)
	assert.Equal(t, []string{"Set-Cookie", "X-User"}, strip)
	assert.True(t, cc.has("public"))
	d, ok := cc.seconds("max-age")
	assert.True(t, ok)
	assert.Equal(t, time.Minute, d)

	d, ok = parseCacheControl([]string{"max-age=abc"}).seconds("max-age")
	assert.True(t, ok)
	assert.Zero(t, d)

	d, ok = parseCacheControl([]string{"max-age=0, max-age=60"}).seconds("max-age")
	assert.True(t, ok)
	assert.Zero(t, d)

	unqualified, strip = parseCacheControl([]string{"private", `private="X-Debug"`}).private()
	assert.True(t, unqualified)
	assert.Nil(t, strip)

	unqualified, strip = parseCacheControl([]string{`private="X-User"`, `private="X-Trace"`}).private()
	assert.False(t, unqualified)
	assert.Equal(t, []string{"X-User", "X-Trace"}, strip)
}

func TestHTTPCache_repeatedPrivateDirectives(t *testing.T) {
	t.Run("unqualified private followed by qualified private is not stored", func(t *testing.T) {
		b := &backend{handler: http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
			rw.Header().Add("Cache-Control", "private, max-age=60")
			rw.Header().Add("Cache-Control", `private="X-Debug"`)
			rw.Header().Set("X-Debug", "trace-1")
			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte("secret"))
		})}

		h := newHandler(t, dynamic.HTTPCache{}, b)
		rec1 := do(h, http.MethodGet, "http://api.test/private", nil)
		rec2 := do(h, http.MethodGet, "http://api.test/private", nil)

		assert.Equal(t, "MISS", rec1.Header().Get(headerXCacheStatus))
		assert.Equal(t, "MISS", rec2.Header().Get(headerXCacheStatus))
		assert.Equal(t, int32(2), b.calls.Load())
	})

	t.Run("multiple qualified private directives strip all named headers", func(t *testing.T) {
		b := &backend{handler: http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
			rw.Header().Add("Cache-Control", `private="X-User", max-age=60`)
			rw.Header().Add("Cache-Control", `private="X-Trace"`)
			rw.Header().Set("X-User", "alice")
			rw.Header().Set("X-Trace", "req-1")
			rw.Header().Set("X-Public", "ok")
			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte("body"))
		})}

		h := newHandler(t, dynamic.HTTPCache{}, b)
		rec1 := do(h, http.MethodGet, "http://api.test/fields", nil)
		assert.Equal(t, "MISS", rec1.Header().Get(headerXCacheStatus))
		assert.Equal(t, "alice", rec1.Header().Get("X-User"))
		assert.Equal(t, "req-1", rec1.Header().Get("X-Trace"))

		rec2 := do(h, http.MethodGet, "http://api.test/fields", nil)
		assert.Equal(t, "HIT", rec2.Header().Get(headerXCacheStatus))
		assert.Empty(t, rec2.Header().Get("X-User"))
		assert.Empty(t, rec2.Header().Get("X-Trace"))
		assert.Equal(t, "ok", rec2.Header().Get("X-Public"))
	})
}

func TestHTTPCache_beforeCompress(t *testing.T) {
	body := strings.Repeat("compressible ", 200)
	b := &backend{handler: respond(map[string]string{
		"Cache-Control": "max-age=60",
		"Content-Type":  "text/plain",
		"ETag":          `"v1"`,
	}, http.StatusOK, body)}

	conf := dynamic.Compress{}
	conf.SetDefaults()
	compressed, err := compress.New(t.Context(), b, conf, "compress")
	require.NoError(t, err)

	h := newHandler(t, dynamic.HTTPCache{}, compressed)

	for _, encoding := range []string{"gzip", "br"} {
		miss := do(h, http.MethodGet, "http://api.test/", map[string]string{"Accept-Encoding": encoding})
		assert.Equal(t, encoding, miss.Header().Get("Content-Encoding"))
		assert.Less(t, miss.Body.Len(), len(body))
		encodedLen := strconv.Itoa(miss.Body.Len())

		hit := do(h, http.MethodGet, "http://api.test/", map[string]string{"Accept-Encoding": encoding})
		assert.Equal(t, http.StatusOK, hit.Code)
		assert.Equal(t, "HIT", hit.Header().Get(headerXCacheStatus))
		assert.Equal(t, encoding, hit.Header().Get("Content-Encoding"))
		assert.Equal(t, encodedLen, hit.Header().Get("Content-Length"))

		head := do(h, http.MethodHead, "http://api.test/", map[string]string{"Accept-Encoding": encoding})
		assert.Equal(t, http.StatusOK, head.Code)
		assert.Equal(t, "HIT", head.Header().Get(headerXCacheStatus))
		assert.Equal(t, encoding, head.Header().Get("Content-Encoding"))
		assert.Equal(t, encodedLen, head.Header().Get("Content-Length"))
		assert.Empty(t, head.Body.Bytes())

		notMod := do(h, http.MethodGet, "http://api.test/", map[string]string{
			"Accept-Encoding": encoding,
			"If-None-Match":   `"v1"`,
		})
		assert.Equal(t, http.StatusNotModified, notMod.Code)
		assert.Empty(t, notMod.Header().Get("Content-Length"))

		partial := do(h, http.MethodGet, "http://api.test/", map[string]string{
			"Accept-Encoding": encoding,
			"Range":           "bytes=0-9",
		})
		assert.Equal(t, http.StatusPartialContent, partial.Code)
		assert.Equal(t, "10", partial.Header().Get("Content-Length"))
		assert.Len(t, partial.Body.Bytes(), 10)
	}

	assert.Equal(t, int32(2), b.calls.Load())
}

func TestHTTPCache_isolatesMiddlewaresInSharedStore(t *testing.T) {
	store, err := cache.NewStore(t.Name(), &cache.StoreConfig{Memory: &cache.MemoryConfig{MaxSize: "8Mi", MaxObjectSize: "1Mi"}})
	require.NoError(t, err)

	b1 := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60"}, http.StatusOK, "from-app1")}
	b2 := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60"}, http.StatusOK, "from-app2")}

	raw1, err := New(t.Context(), b1, dynamic.HTTPCache{}, "cache-app1@file")
	require.NoError(t, err)
	h1 := raw1.(*handler)
	h1.store = store

	raw2, err := New(t.Context(), b2, dynamic.HTTPCache{}, "cache-app2@file")
	require.NoError(t, err)
	h2 := raw2.(*handler)
	h2.store = store

	req := httptest.NewRequest(http.MethodGet, "https://example.com/status", nil)
	assert.True(t, strings.HasPrefix(h1.key(req), "https://example.com/status#"))
	assert.True(t, strings.HasPrefix(h2.key(req), "https://example.com/status#"))
	assert.NotEqual(t, h1.key(req), h2.key(req))

	rec1 := do(h1, http.MethodGet, "https://example.com/status", nil)
	assert.Equal(t, "MISS", rec1.Header().Get(headerXCacheStatus))
	assert.Equal(t, "from-app1", rec1.Body.String())

	rec2 := do(h2, http.MethodGet, "https://example.com/status", nil)
	assert.Equal(t, "MISS", rec2.Header().Get(headerXCacheStatus))
	assert.Equal(t, "from-app2", rec2.Body.String())

	rec1Hit := do(h1, http.MethodGet, "https://example.com/status", nil)
	assert.Equal(t, "HIT", rec1Hit.Header().Get(headerXCacheStatus))
	assert.Equal(t, "from-app1", rec1Hit.Body.String())

	rec2Hit := do(h2, http.MethodGet, "https://example.com/status", nil)
	assert.Equal(t, "HIT", rec2Hit.Header().Get(headerXCacheStatus))
	assert.Equal(t, "from-app2", rec2Hit.Body.String())

	assert.Equal(t, int32(1), b1.calls.Load())
	assert.Equal(t, int32(1), b2.calls.Load())
}

func TestHTTPCache_conditionalMissDoesNotMarkPass(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var unconditionalCalls atomic.Int32

	b := &backend{handler: http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		switch {
		case req.Header.Get("If-None-Match") != "":
			rw.WriteHeader(http.StatusNotModified)
			return
		case req.Header.Get("If-Match") != "":
			rw.WriteHeader(http.StatusPreconditionFailed)
			return
		}
		if unconditionalCalls.Add(1) == 1 {
			close(started)
			<-release
		}
		rw.Header().Set("Cache-Control", "max-age=60")
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write([]byte("fresh"))
	})}

	h := newHandler(t, dynamic.HTTPCache{}, b)
	req := httptest.NewRequest(http.MethodGet, "http://api.test/item", nil)
	key := h.key(req)

	rec304 := do(h, http.MethodGet, "http://api.test/item", map[string]string{"If-None-Match": `"v1"`})
	assert.Equal(t, http.StatusNotModified, rec304.Code)
	assert.False(t, h.store.Pass(key))

	rec412 := do(h, http.MethodGet, "http://api.test/item", map[string]string{"If-Match": `"v1"`})
	assert.Equal(t, http.StatusPreconditionFailed, rec412.Code)
	assert.False(t, h.store.Pass(key))

	// A concurrent burst of unconditional requests immediately after must still collapse into one backend call.
	var wg sync.WaitGroup
	wg.Add(2)
	results := make([]*httptest.ResponseRecorder, 2)
	go func() {
		defer wg.Done()
		results[0] = do(h, http.MethodGet, "http://api.test/item", nil)
	}()
	<-started
	go func() {
		defer wg.Done()
		results[1] = do(h, http.MethodGet, "http://api.test/item", nil)
	}()
	time.Sleep(30 * time.Millisecond)
	close(release)
	wg.Wait()

	assert.Equal(t, int32(1), unconditionalCalls.Load())
	for _, r := range results {
		assert.Equal(t, http.StatusOK, r.Code)
		assert.Equal(t, "fresh", r.Body.String())
	}
}

func TestHTTPCache_oversizeEntryMarksPass(t *testing.T) {
	store, err := cache.NewStore(t.Name(), &cache.StoreConfig{
		Memory: &cache.MemoryConfig{MaxSize: "64Ki", MaxObjectSize: "4Ki"},
	})
	require.NoError(t, err)

	// Body alone fits 4Ki, but with entry overhead + headers it exceeds MaxObjectSize.
	nearLimitBody := strings.Repeat("a", 4000)
	bNear := &backend{handler: respond(map[string]string{"Cache-Control": "max-age=60"}, http.StatusOK, nearLimitBody)}
	rawNear, err := New(t.Context(), bNear, dynamic.HTTPCache{}, "near")
	require.NoError(t, err)
	hNear := rawNear.(*handler)
	hNear.store = store

	reqNear := httptest.NewRequest(http.MethodGet, "http://api.test/near", nil)
	keyNear := hNear.key(reqNear)
	recNear := do(hNear, http.MethodGet, "http://api.test/near", nil)
	assert.Equal(t, http.StatusOK, recNear.Code)
	assert.True(t, store.Pass(keyNear))

	// Streaming response without Content-Length that overflows maxBody in recorder.
	overflowBody := strings.Repeat("b", 5000)
	bOverflow := &backend{handler: http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Cache-Control", "max-age=60")
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write([]byte(overflowBody))
	})}
	rawOverflow, err := New(t.Context(), bOverflow, dynamic.HTTPCache{}, "overflow")
	require.NoError(t, err)
	hOverflow := rawOverflow.(*handler)
	hOverflow.store = store

	reqOverflow := httptest.NewRequest(http.MethodGet, "http://api.test/overflow", nil)
	keyOverflow := hOverflow.key(reqOverflow)
	recOverflow := do(hOverflow, http.MethodGet, "http://api.test/overflow", nil)
	assert.Equal(t, http.StatusOK, recOverflow.Code)
	assert.True(t, store.Pass(keyOverflow))
}
