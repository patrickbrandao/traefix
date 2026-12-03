package fingerprint

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traefik/traefik/v3/pkg/config/static"
)

func TestJA4HRawRedacted(t *testing.T) {
	t.Run("with cookies redacts values", func(t *testing.T) {
		r := &Request{
			Method:         "GET",
			ProtoMajor:     1,
			ProtoMinor:     1,
			Names:          []string{"Host", "User-Agent", "Cookie"},
			Cookies:        []string{"sid=secret123; theme=dark"},
			AcceptLanguage: "en-US",
		}

		ja4hParts := strings.Split(r.JA4H(), "_")
		require.Len(t, ja4hParts, 4)

		raw := r.JA4HRawRedacted()
		assert.NotContains(t, raw, "secret123")
		assert.NotContains(t, raw, "dark")
		assert.Equal(t, ja4hParts[0]+"_Host,User-Agent_sid,theme_"+ja4hParts[3], raw)
	})

	t.Run("without cookies keeps trailing empty part", func(t *testing.T) {
		r := &Request{
			Method:     "GET",
			ProtoMajor: 2,
			Names:      []string{"user-agent", "accept"},
		}

		assert.Equal(t, r.JA4HRaw(), r.JA4HRawRedacted())
		assert.True(t, strings.HasSuffix(r.JA4HRawRedacted(), "__"))
	})
}

func TestSetHeadersRedactsCookieValuesInJA4HRaw(t *testing.T) {
	cfg := &static.Fingerprint{}
	cfg.SetDefaults()

	ep, err := NewEntryPoint(t.Context(), "websecure", cfg, nil, nil)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	req.Header.Set("Cookie", "sid=secret123")
	st := &requestState{
		wire: &Request{
			Method:     "GET",
			ProtoMajor: 1,
			ProtoMinor: 1,
			Names:      []string{"Host", "Cookie"},
			Cookies:    []string{"sid=secret123"},
		},
	}

	ep.setHeaders(req, st)

	for name, vals := range req.Header {
		if strings.EqualFold(name, "Cookie") {
			continue
		}
		for _, v := range vals {
			assert.NotContains(t, v, "secret123")
		}
	}
	assert.Contains(t, req.Header.Get("X-Traefix-Ja4h-R"), "_sid_")
	assert.NotContains(t, req.Header.Get("X-Traefix-Ja4h-R"), "secret123")
}

func BenchmarkJA4H(b *testing.B) {
	r := &Request{Method: "GET", ProtoMajor: 2}
	for _, f := range ja4hVectors[6].fields {
		if f.name[0] == ':' {
			continue
		}
		r.Names = append(r.Names, f.name)
		switch f.name {
		case "cookie":
			r.Cookies = append(r.Cookies, f.value)
		case "accept-language":
			r.AcceptLanguage = f.value
		}
	}

	b.ReportAllocs()
	for b.Loop() {
		r.ja4h = ""
		_ = r.JA4H()
	}
}

// BenchmarkCapture measures the work added to each request: parsing its header block from the wire,
// handing it to the handler, and computing its JA4H.
func BenchmarkCapture(b *testing.B) {
	b.Run("h1", func(b *testing.B) {
		v := ja4hVectors[1]
		wire := v.h1Bytes()
		req := httptest.NewRequest(v.method, v.target, nil)
		req.RequestURI = v.target

		c := newCapture(Config{})
		b.ReportAllocs()
		b.SetBytes(int64(len(wire)))
		for b.Loop() {
			c.observe(wire)
			r := c.take(req)
			if r == nil {
				b.Fatal("request not captured")
			}
			_ = r.JA4H()
		}
	})

	b.Run("h2", func(b *testing.B) {
		v := ja4hVectors[6]
		req := httptest.NewRequest(v.method, v.target, nil)
		req.RequestURI = v.target
		req.Host = "example.com"

		// The requests after the first one come mostly from the HPACK dynamic table, as with a browser.
		w := newH2Writer()
		w.buf.Write(h2Preface)
		require.NoError(b, w.fr.WriteSettings())
		c := newCapture(Config{})
		c.observe(w.buf.Bytes())

		streamID := uint32(1)
		frames := make([][]byte, 0, 1024)
		for range cap(frames) {
			w.buf.Reset()
			w.request(b, streamID, v, h2Shape{})
			frames = append(frames, bytes.Clone(w.buf.Bytes()))
			streamID += 2
		}

		b.ReportAllocs()
		i := 0
		for b.Loop() {
			c.observe(frames[i%len(frames)])
			r := c.take(req)
			if r == nil {
				b.Fatal("request not captured")
			}
			_ = r.JA4H()
			i++
		}
	})
}
