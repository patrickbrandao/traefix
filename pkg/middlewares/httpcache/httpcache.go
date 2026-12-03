// Package httpcache implements the httpCache middleware, which serves stored responses again without calling the
// backend (Traefix).
package httpcache

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/traefik/traefik/v3/pkg/cache"
	"github.com/traefik/traefik/v3/pkg/config/dynamic"
	"github.com/traefik/traefik/v3/pkg/middlewares"
	"github.com/traefik/traefik/v3/pkg/proxy/httputil"
	"github.com/traefik/traefik/v3/pkg/types"
)

const (
	typeName = "HTTPCache"

	defaultMaxTTL      = 5 * time.Minute
	defaultLockTimeout = 5 * time.Second

	// cacheName identifies the cache in the Cache-Status header (RFC 9211).
	cacheName = "traefix"

	headerCacheStatus  = "Cache-Status"
	headerXCacheStatus = "X-Cache-Status"

	statusHit    = "HIT"
	statusMiss   = "MISS"
	statusBypass = "BYPASS"

	fwdBypass  = "bypass"
	fwdMiss    = "uri-miss"
	fwdVary    = "vary-miss"
	fwdStale   = "stale"
	fwdRequest = "request"

	resultHit       = "hit"
	resultMiss      = "miss"
	resultBypass    = "bypass"
	resultCollapsed = "collapsed"
)

type handler struct {
	name  string
	next  http.Handler
	store *cache.Store

	maxTTL     time.Duration
	defaultTTL time.Duration
	excluded   types.HTTPCodeRanges
	methods    []string

	sortQuery    bool
	ignoredQuery map[string]struct{}
	keyHeaders   []string

	userHeaders []string
	userCookies []string

	ignoreCookies       bool
	ignoreClientNoCache bool
	lockTimeout         time.Duration
	statusHeader        bool

	now func() time.Time
}

// New creates an httpCache middleware.
func New(ctx context.Context, next http.Handler, config dynamic.HTTPCache, name string) (http.Handler, error) {
	middlewares.GetLogger(ctx, name, typeName).Debug().Msg("Creating middleware")

	store, err := cache.Lookup(config.Store)
	if err != nil {
		return nil, err
	}

	excluded, err := types.NewHTTPCodeRanges(config.ExcludedResponseCodes)
	if err != nil {
		return nil, fmt.Errorf("excludedResponseCodes: %w", err)
	}

	if config.MaxTTL < 0 || config.DefaultTTL < 0 {
		return nil, errors.New("maxTtl and defaultTtl must not be negative")
	}

	h := &handler{
		name:                name,
		next:                next,
		store:               store,
		maxTTL:              time.Duration(config.MaxTTL),
		defaultTTL:          time.Duration(config.DefaultTTL),
		excluded:            excluded,
		methods:             []string{http.MethodGet, http.MethodHead},
		ignoreCookies:       config.IgnoreRequestCookies,
		ignoreClientNoCache: config.IgnoreClientNoCache,
		lockTimeout:         defaultLockTimeout,
		statusHeader:        !config.DisableCacheStatusHeader,
		now:                 time.Now,
	}
	if h.maxTTL == 0 {
		h.maxTTL = defaultMaxTTL
	}

	if len(config.Methods) > 0 {
		h.methods = nil
		for _, m := range config.Methods {
			m = strings.ToUpper(m)
			// The body of a request is not part of the key, so only the safe methods without one are cached.
			if m != http.MethodGet && m != http.MethodHead {
				return nil, fmt.Errorf("method %q cannot be cached: only GET and HEAD are supported", m)
			}
			h.methods = append(h.methods, m)
		}
	}

	if config.Key != nil {
		h.sortQuery = config.Key.SortQuery
		if len(config.Key.IgnoredQueryParams) > 0 {
			h.ignoredQuery = make(map[string]struct{})
			for _, p := range config.Key.IgnoredQueryParams {
				h.ignoredQuery[p] = struct{}{}
			}
		}
		h.keyHeaders = canonical(config.Key.Headers)
	}

	if config.PerUser != nil {
		h.userHeaders = canonical(config.PerUser.Headers)
		h.userCookies = config.PerUser.Cookies
	}

	if config.Lock != nil && config.Lock.Timeout != nil {
		if *config.Lock.Timeout < 0 {
			return nil, errors.New("lock timeout must not be negative")
		}
		h.lockTimeout = time.Duration(*config.Lock.Timeout)
	}

	return h, nil
}

func (h *handler) GetTracingInformation() (string, string) {
	return h.name, typeName
}

func (h *handler) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	// A protocol upgrade, such as a WebSocket, is a connection and not a response.
	if !slices.Contains(h.methods, req.Method) || req.Header.Get("Upgrade") != "" {
		h.next.ServeHTTP(rw, req)
		return
	}

	if h.bypass(req) {
		h.fetch(rw, req, "", fwdBypass, false)
		cache.RecordRequest(h.name, h.store.Name(), resultBypass, "")
		return
	}

	ctx := req.Context()
	key := h.key(req)
	refresh := !h.ignoreClientNoCache && clientNoCache(req)

	fwd := fwdRequest
	if !refresh {
		var hit bool
		if hit, fwd = h.serveStored(rw, req, key, resultHit); hit {
			return
		}
	}

	// A range, HEAD, or conditional request does not give the whole GET response, so it is answered by the backend
	// without being stored or marking the key as uncacheable.
	canStore := req.Method == http.MethodGet && req.Header.Get("Range") == "" && !conditional(req)

	if canStore && !refresh && h.lockTimeout > 0 && !h.store.Pass(key) {
		flight, leader := h.store.Join(key)
		if !leader {
			landed, ok := h.wait(ctx, flight)
			if !ok {
				http.Error(rw, httputil.StatusClientClosedRequestText, httputil.StatusClientClosedRequest)
				return
			}
			if landed {
				if hit, _ := h.serveStored(rw, req, key, resultCollapsed); hit {
					return
				}
			}
			// Past the lock timeout, the response is not stored, as nginx does: the request in flight will.
			h.fetch(rw, req, key, fwd, landed)
			cache.RecordRequest(h.name, h.store.Name(), resultMiss, "")
			return
		}
		defer h.store.Land(key, flight)
	}

	h.fetch(rw, req, key, fwd, canStore)
	cache.RecordRequest(h.name, h.store.Name(), resultMiss, "")
}

// bypass reports whether the request must reach the backend without the cache: it identifies a user the
// configuration does not key on, or forbids storing.
func (h *handler) bypass(req *http.Request) bool {
	if req.Header.Get("Authorization") != "" && !slices.Contains(h.userHeaders, "Authorization") {
		return true
	}
	if req.Header.Get("Cookie") != "" && !h.ignoreCookies && len(h.userCookies) == 0 {
		return true
	}
	return parseCacheControl(req.Header.Values("Cache-Control")).has("no-store")
}

func conditional(req *http.Request) bool {
	return req.Header.Get("If-None-Match") != "" ||
		req.Header.Get("If-Modified-Since") != "" ||
		req.Header.Get("If-Match") != "" ||
		req.Header.Get("If-Unmodified-Since") != ""
}

func (h *handler) wait(ctx context.Context, flight *cache.Flight) (landed, ok bool) {
	timer := time.NewTimer(h.lockTimeout)
	defer timer.Stop()

	select {
	case <-flight.Done():
		return true, true
	case <-timer.C:
		return false, true
	case <-ctx.Done():
		return false, false
	}
}

// serveStored answers the request from the store when a fresh variant matches it. Otherwise, it returns the
// forward reason for the Cache-Status header.
func (h *handler) serveStored(rw http.ResponseWriter, req *http.Request, key, result string) (bool, string) {
	hit := h.store.Get(req.Context(), key)
	if hit == nil {
		return false, fwdMiss
	}

	now := h.now()
	fwd := fwdVary
	for _, e := range hit.Variants {
		if !matches(e, req) {
			continue
		}
		if !e.Fresh(now) {
			fwd = fwdStale
			continue
		}
		h.serve(rw, req, e, hit.Tier, now)
		cache.RecordRequest(h.name, h.store.Name(), result, hit.Tier)
		return true, ""
	}
	return false, fwd
}

func matches(e *cache.Entry, req *http.Request) bool {
	for i, name := range e.VaryNames {
		if varyValue(req, name) != e.VaryValues[i] {
			return false
		}
	}
	return true
}

func (h *handler) serve(rw http.ResponseWriter, req *http.Request, e *cache.Entry, tier string, now time.Time) {
	header := rw.Header()
	for k, v := range e.Header {
		header[k] = slices.Clone(v)
	}
	header.Set("Age", strconv.FormatInt(int64(e.Age(now).Seconds()), 10))

	if h.statusHeader {
		ttl := int64(e.Expires.Sub(now).Seconds())
		setStatusHeaders(header, h.cacheStatus("hit; ttl="+strconv.FormatInt(ttl, 10)+"; detail="+tier), statusHit)
	}

	if e.Status == http.StatusOK {
		// ServeContent answers the range and conditional requests from the stored response.
		if _, ok := header["Content-Type"]; !ok {
			// Without it, ServeContent would add a Content-Type the backend did not send.
			header["Content-Type"] = nil
		}
		lastModified, _ := http.ParseTime(header.Get("Last-Modified"))
		header.Del("Content-Length")
		target := rw
		if header.Get("Content-Encoding") != "" {
			target = &encodedLengthWriter{ResponseWriter: rw, length: strconv.Itoa(len(e.Body))}
		}
		http.ServeContent(target, req, "", lastModified, bytes.NewReader(e.Body))
		return
	}

	if e.Status != http.StatusNoContent {
		header.Set("Content-Length", strconv.Itoa(len(e.Body)))
	}
	rw.WriteHeader(e.Status)
	if req.Method != http.MethodHead {
		_, _ = rw.Write(e.Body)
	}
}

type encodedLengthWriter struct {
	http.ResponseWriter

	length string
}

func (w *encodedLengthWriter) WriteHeader(code int) {
	if code == http.StatusOK && w.Header().Get("Content-Length") == "" {
		w.Header().Set("Content-Length", w.length)
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *encodedLengthWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// fetch sends the request to the backend and stores the response when it can.
func (h *handler) fetch(rw http.ResponseWriter, req *http.Request, key, fwd string, canStore bool) {
	rec := &recorder{rw: rw, h: h, req: req, fwd: fwd, canStore: canStore, maxBody: h.store.MaxObjectSize()}

	h.next.ServeHTTP(rec, req)

	if !rec.wroteHeader {
		rec.WriteHeader(http.StatusOK)
	}

	if !canStore {
		return
	}
	if !rec.storable {
		h.store.MarkPass(key)
		return
	}
	if rec.overflow {
		h.store.MarkPass(key)
		return
	}
	// A response the client did not receive whole may be incomplete too.
	if req.Context().Err() != nil || !rec.complete() {
		return
	}

	entry := &cache.Entry{
		Key:        key,
		Status:     rec.status,
		Header:     rec.header,
		Body:       bytes.Clone(rec.body.Bytes()),
		Stored:     rec.received,
		Expires:    rec.expires,
		InitialAge: rec.initialAge,
		VaryNames:  rec.varyNames,
	}
	for _, name := range rec.varyNames {
		entry.VaryValues = append(entry.VaryValues, varyValue(req, name))
	}

	if !h.store.Set(req.Context(), entry) {
		h.store.MarkPass(key)
	}
}

// key identifies the resource and the user of a request. The host and the path stay readable, for a purge by
// prefix; the rest is hashed.
func (h *handler) key(req *http.Request) string {
	scheme := "http"
	if req.TLS != nil {
		scheme = "https"
	}

	sum := sha256.New()
	sum.Write([]byte(h.name))
	sum.Write([]byte{0})
	sum.Write([]byte(h.query(req.URL)))
	for _, name := range h.keyHeaders {
		sum.Write([]byte{0})
		sum.Write([]byte(name + ":" + strings.Join(req.Header.Values(name), ",")))
	}

	if len(h.userHeaders) > 0 || len(h.userCookies) > 0 {
		var user []string
		for _, name := range h.userHeaders {
			user = append(user, name+":"+strings.Join(req.Header.Values(name), ","))
		}
		for _, name := range h.userCookies {
			if c, err := req.Cookie(name); err == nil {
				user = append(user, "cookie:"+name+"="+c.Value)
			}
		}
		sum.Write([]byte{0})
		sum.Write([]byte(h.store.UserHash(user)))
	}

	return scheme + "://" + strings.ToLower(req.Host) + req.URL.EscapedPath() + "#" + hex.EncodeToString(sum.Sum(nil)[:16])
}

func (h *handler) query(u *url.URL) string {
	if !h.sortQuery && h.ignoredQuery == nil {
		return u.RawQuery
	}

	if h.sortQuery {
		values, err := url.ParseQuery(u.RawQuery)
		if err != nil {
			return u.RawQuery
		}
		for p := range h.ignoredQuery {
			values.Del(p)
		}
		return values.Encode()
	}

	// Without sortQuery, the order of the parameters left is kept.
	var kept []string
	for part := range strings.SplitSeq(u.RawQuery, "&") {
		name, _, _ := strings.Cut(part, "=")
		if unescaped, err := url.QueryUnescape(name); err == nil {
			name = unescaped
		}
		if _, ignored := h.ignoredQuery[name]; !ignored {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, "&")
}

func (h *handler) cacheStatus(params string) string {
	return cacheName + "; " + params
}

// setStatusHeaders adds this cache to Cache-Status, after the caches of the backend: the list ends with the cache
// closest to the client (RFC 9211 §2).
func setStatusHeaders(header http.Header, cacheStatus, xCacheStatus string) {
	header.Add(headerCacheStatus, cacheStatus)
	header.Set(headerXCacheStatus, xCacheStatus)
}

func canonical(names []string) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, http.CanonicalHeaderKey(n))
	}
	return out
}
