package httpcache

import (
	"bytes"
	"net/http"
	"strconv"
	"time"
)

// recorder passes the response of the backend to the client while keeping a copy of the body, up to the size the
// store accepts, and decides from the status and the headers whether the response can be stored.
type recorder struct {
	rw  http.ResponseWriter
	h   *handler
	req *http.Request
	fwd string

	canStore bool
	maxBody  int64

	wroteHeader bool
	status      int

	storable   bool
	received   time.Time
	expires    time.Time
	initialAge time.Duration
	varyNames  []string
	header     http.Header
	body       bytes.Buffer
	overflow   bool
}

func (r *recorder) Header() http.Header {
	return r.rw.Header()
}

func (r *recorder) WriteHeader(code int) {
	if r.wroteHeader {
		r.rw.WriteHeader(code)
		return
	}

	// Informational responses come before the final one, which is the one stored.
	if code >= 100 && code < 200 && code != http.StatusSwitchingProtocols {
		r.rw.WriteHeader(code)
		return
	}

	r.wroteHeader = true
	r.status = code

	if r.canStore {
		r.decide()
	}

	if r.h.statusHeader {
		result := statusMiss
		if r.fwd == fwdBypass {
			result = statusBypass
		}
		setStatusHeaders(r.rw.Header(), r.h.cacheStatus("fwd="+r.fwd+"; fwd-status="+strconv.Itoa(code)), result)
	}

	r.rw.WriteHeader(code)
}

func (r *recorder) Write(p []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}

	if r.storable && !r.overflow {
		if int64(r.body.Len()+len(p)) > r.maxBody {
			r.overflow = true
			r.body = bytes.Buffer{}
		} else {
			r.body.Write(p)
		}
	}

	return r.rw.Write(p)
}

func (r *recorder) Unwrap() http.ResponseWriter {
	return r.rw
}

// decide applies the storage rules of a shared cache (RFC 9111 §3) to the final response.
func (r *recorder) decide() {
	header := r.rw.Header()
	now := r.h.now()

	if r.status < 200 || r.status == http.StatusPartialContent || r.status == http.StatusNotModified ||
		r.h.excluded.Contains(r.status) {
		return
	}

	// A response setting a cookie is never shared, as nginx and Varnish do.
	if len(header.Values("Set-Cookie")) > 0 {
		return
	}

	if cl := header.Get("Content-Length"); cl != "" {
		if n, err := strconv.ParseInt(cl, 10, 64); err != nil || n > r.maxBody {
			return
		}
	}

	cc := parseCacheControl(header.Values("Cache-Control"))

	// no-cache allows storing, but only with a revalidation on each use, which the middleware does not do.
	if cc.has("no-store") || cc.has("no-cache") {
		return
	}

	var strip []string
	if private, ok := cc["private"]; ok {
		if private == "" {
			return
		}
		strip = fields(private)
	}

	vary, star := varyNames(header)
	if star {
		return
	}

	lifetime, explicit := freshness(cc, header, now)
	if !explicit {
		if _, ok := heuristicStatus[r.status]; !ok || r.h.defaultTTL <= 0 {
			return
		}
		lifetime = r.h.defaultTTL
	}

	age := ageOf(header)
	remaining := min(lifetime-age, r.h.maxTTL)
	if remaining <= 0 {
		return
	}

	r.storable = true
	r.received = now
	r.expires = now.Add(remaining)
	r.initialAge = age
	r.varyNames = vary
	r.header = storedHeader(header, strip)
}

// complete reports whether the copy of the body is the whole response the backend announced.
func (r *recorder) complete() bool {
	if r.overflow {
		return false
	}
	cl := r.header.Get("Content-Length")
	if cl == "" {
		return true
	}
	n, err := strconv.ParseInt(cl, 10, 64)
	return err == nil && n == int64(r.body.Len())
}
