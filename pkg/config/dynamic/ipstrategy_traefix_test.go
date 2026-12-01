package dynamic

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIPStrategy_IPv4Subnet(t *testing.T) {
	testCases := []struct {
		desc      string
		strategy  IPStrategy
		expected  string
		expectErr bool
	}{
		{
			desc:     "remote address",
			strategy: IPStrategy{IPv4Subnet: new(24)},
			expected: "203.0.113.0",
		},
		{
			desc:     "depth",
			strategy: IPStrategy{Depth: 1, IPv4Subnet: new(16)},
			expected: "198.51.0.0",
		},
		{
			desc:      "zero",
			strategy:  IPStrategy{IPv4Subnet: new(0)},
			expectErr: true,
		},
		{
			desc:      "above 32",
			strategy:  IPStrategy{Depth: 1, IPv4Subnet: new(33)},
			expectErr: true,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			strategy, err := test.strategy.Get()
			if test.expectErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1", nil)
			req.RemoteAddr = "203.0.113.42:4242"
			req.Header.Set("X-Forwarded-For", "198.51.100.7")

			assert.Equal(t, test.expected, strategy.GetIP(req))
		})
	}
}
