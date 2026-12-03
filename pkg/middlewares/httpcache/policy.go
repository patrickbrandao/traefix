package httpcache

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// heuristicStatus lists the status codes a cache may store without explicit freshness (RFC 9110 §15.1),
// less 206, as partial responses are never stored.
var heuristicStatus = map[int]struct{}{
	http.StatusOK: {}, http.StatusNonAuthoritativeInfo: {}, http.StatusNoContent: {},
	http.StatusMultipleChoices: {}, http.StatusMovedPermanently: {}, http.StatusPermanentRedirect: {},
	http.StatusNotFound: {}, http.StatusMethodNotAllowed: {}, http.StatusGone: {},
	http.StatusRequestURITooLong: {}, http.StatusNotImplemented: {},
}

// hopByHop are the headers a cache must not store (RFC 9111 §3.1), with those the middleware sets itself.
var hopByHop = []string{
	"Connection", "Keep-Alive", "Proxy-Connection", "Proxy-Authenticate", "Proxy-Authentication-Info",
	"Te", "Trailer", "Transfer-Encoding", "Upgrade",
	"Age", headerCacheStatus, headerXCacheStatus,
}

type cacheControl map[string][]string

// parseCacheControl reads Cache-Control directives, keeping the quoted values whole: private="a, b" is one directive.
func parseCacheControl(values []string) cacheControl {
	cc := cacheControl{}
	for _, v := range values {
		for v != "" {
			var part string
			part, v = cutDirective(v)
			name, value, _ := strings.Cut(part, "=")
			name = strings.ToLower(strings.TrimSpace(name))
			if name == "" {
				continue
			}
			cc[name] = append(cc[name], strings.Trim(strings.TrimSpace(value), `"`))
		}
	}
	return cc
}

func cutDirective(s string) (string, string) {
	inQuotes := false
	for i, c := range s {
		switch {
		case c == '"':
			inQuotes = !inQuotes
		case c == ',' && !inQuotes:
			return s[:i], s[i+1:]
		}
	}
	return s, ""
}

func (cc cacheControl) has(name string) bool {
	_, ok := cc[name]
	return ok
}

// seconds returns the value of a delta-seconds directive. A directive with an invalid value counts as 0, so that
// a malformed max-age never makes a response fresh. When repeated, the smallest duration wins.
func (cc cacheControl) seconds(name string) (time.Duration, bool) {
	vs, ok := cc[name]
	if !ok {
		return 0, false
	}
	var best time.Duration
	for i, v := range vs {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return 0, true
		}
		d := time.Duration(min(n, int64(maxDeltaSeconds))) * time.Second
		if i == 0 || d < best {
			best = d
		}
	}
	return best, true
}

// private reports whether a response is private as a whole, and otherwise the headers to strip before storing.
func (cc cacheControl) private() (bool, []string) {
	vs, ok := cc["private"]
	if !ok {
		return false, nil
	}
	var strip []string
	for _, v := range vs {
		if v == "" {
			return true, nil
		}
		strip = append(strip, fields(v)...)
	}
	return false, strip
}

// maxDeltaSeconds is the cap of delta-seconds values (RFC 9111 §1.2.2), which also keeps the duration from overflowing.
const maxDeltaSeconds = 1 << 31

// fields lists the field names of a qualified directive such as private="Set-Cookie, X-User".
func fields(value string) []string {
	var names []string
	for f := range strings.SplitSeq(value, ",") {
		if f = strings.TrimSpace(f); f != "" {
			names = append(names, http.CanonicalHeaderKey(f))
		}
	}
	return names
}

// freshness is the freshness lifetime the backend gave a response, for a shared cache (RFC 9111 §4.2.1).
func freshness(cc cacheControl, header http.Header, now time.Time) (time.Duration, bool) {
	if d, ok := cc.seconds("s-maxage"); ok {
		return d, true
	}
	if d, ok := cc.seconds("max-age"); ok {
		return d, true
	}

	if values := header.Values("Expires"); len(values) > 0 {
		expires, err := http.ParseTime(values[0])
		if err != nil {
			// An invalid Expires means a time in the past (RFC 9111 §5.3).
			return 0, true
		}
		date := now
		if d, err := http.ParseTime(header.Get("Date")); err == nil {
			date = d
		}
		return max(expires.Sub(date), 0), true
	}

	return 0, false
}

func ageOf(header http.Header) time.Duration {
	n, err := strconv.ParseInt(strings.TrimSpace(header.Get("Age")), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return time.Duration(min(n, int64(maxDeltaSeconds))) * time.Second
}

// varyNames returns the request headers a response varies on, canonicalized and sorted, and whether it varies on *.
func varyNames(header http.Header) ([]string, bool) {
	var names []string
	for _, v := range header.Values("Vary") {
		for f := range strings.SplitSeq(v, ",") {
			f = strings.TrimSpace(f)
			switch f {
			case "":
				continue
			case "*":
				return nil, true
			}
			names = append(names, http.CanonicalHeaderKey(f))
		}
	}
	slices.Sort(names)
	return slices.Compact(names), false
}

// varyValue normalizes the value of a request header named by Vary, so that equivalent requests share a variant.
func varyValue(req *http.Request, name string) string {
	joined := strings.Join(req.Header.Values(name), ",")
	if name == "Accept-Encoding" {
		return normalizeAcceptEncoding(joined)
	}
	return strings.Join(strings.Fields(joined), " ")
}

// normalizeAcceptEncoding sorts the codings and drops the refused ones, without merging different sets: two requests
// share a variant only when the backend saw the same choice, whatever its own preference.
func normalizeAcceptEncoding(v string) string {
	var codings []string
	for part := range strings.SplitSeq(v, ",") {
		coding, params, _ := strings.Cut(part, ";")
		coding = strings.ToLower(strings.TrimSpace(coding))
		if coding == "" {
			continue
		}
		q := "1"
		for p := range strings.SplitSeq(params, ";") {
			if value, ok := strings.CutPrefix(strings.TrimSpace(p), "q="); ok {
				q = strings.TrimSpace(value)
			}
		}
		f, err := strconv.ParseFloat(q, 64)
		switch {
		case err == nil && f == 0:
		case err == nil && f == 1:
			codings = append(codings, coding)
		default:
			codings = append(codings, coding+";q="+q)
		}
	}
	slices.Sort(codings)
	return strings.Join(slices.Compact(codings), ",")
}

// clientNoCache reports whether the request asks for a response validated with the backend.
func clientNoCache(req *http.Request) bool {
	values := req.Header.Values("Cache-Control")
	if len(values) == 0 {
		return strings.EqualFold(strings.TrimSpace(req.Header.Get("Pragma")), "no-cache")
	}
	cc := parseCacheControl(values)
	if cc.has("no-cache") {
		return true
	}
	d, ok := cc.seconds("max-age")
	return ok && d == 0
}

func storedHeader(header http.Header, strip []string) http.Header {
	h := header.Clone()
	for _, name := range hopByHop {
		delete(h, name)
	}
	for _, name := range strip {
		delete(h, name)
	}
	// The fields the Connection header names are hop-by-hop too.
	for _, v := range header.Values("Connection") {
		for f := range strings.SplitSeq(v, ",") {
			delete(h, http.CanonicalHeaderKey(strings.TrimSpace(f)))
		}
	}
	return h
}
