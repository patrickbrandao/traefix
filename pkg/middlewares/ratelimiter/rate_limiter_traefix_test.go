package ratelimiter

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ptypes "github.com/traefik/paerser/types"
	"github.com/traefik/traefik/v3/pkg/config/dynamic"
)

func TestRateLimit_IPv4Subnet(t *testing.T) {
	next := http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {})

	handler, err := New(t.Context(), next, dynamic.RateLimit{
		Average: 1,
		Period:  ptypes.Duration(time.Minute),
		Burst:   1,
		SourceCriterion: &dynamic.SourceCriterion{
			IPStrategy: &dynamic.IPStrategy{IPv4Subnet: new(24)},
		},
	}, "rl")
	require.NoError(t, err)

	for _, test := range []struct {
		remoteAddr string
		expected   int
	}{
		{remoteAddr: "203.0.113.1:1000", expected: http.StatusOK},
		{remoteAddr: "203.0.113.200:1000", expected: http.StatusTooManyRequests},
		{remoteAddr: "203.0.114.1:1000", expected: http.StatusOK},
	} {
		req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
		req.RemoteAddr = test.remoteAddr
		rw := httptest.NewRecorder()

		handler.ServeHTTP(rw, req)

		assert.Equal(t, test.expected, rw.Code, test.remoteAddr)
	}
}
