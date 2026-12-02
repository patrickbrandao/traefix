package fingerprint

import (
	"testing"

	"github.com/quic-go/quic-go"
	"github.com/stretchr/testify/assert"
)

func TestWriteQUICIPHeader(t *testing.T) {
	testCases := []struct {
		desc     string
		ip       quic.IPHeaderInfo
		expected string
	}{
		{
			desc: "nothing reported",
		},
		{
			desc:     "IPv4 without options",
			ip:       quic.IPHeaderInfo{HasTTL: true, TTL: 50, HasTOS: true, TOS: 10<<2 | 2, HasOptions: true},
			expected: "ttl=50,ttl_init=64,hops=14,dscp=10,ecn=2,ipopt=0",
		},
		{
			desc:     "IPv4 with options",
			ip:       quic.IPHeaderInfo{HasTTL: true, TTL: 128, HasOptions: true, Options: []byte{0x94, 4, 0, 0}},
			expected: "ttl=128,ttl_init=128,hops=0,ipopt=4,ip_opts_hex=94040000",
		},
		{
			desc:     "IPv4 options not reported",
			ip:       quic.IPHeaderInfo{HasTTL: true, TTL: 64, Options: []byte{1, 1, 1, 1}},
			expected: "ttl=64,ttl_init=64,hops=0",
		},
		{
			desc:     "IPv6 without extension headers",
			ip:       quic.IPHeaderInfo{HasTTL: true, TTL: 57, HasFlowLabel: true, FlowLabel: 0xabcde, HasExtensionHeaders: true},
			expected: "ttl=57,ttl_init=64,hops=7,flow_label=0xabcde,ip6_ext=none",
		},
		{
			desc: "IPv6 with extension headers",
			ip: quic.IPHeaderInfo{
				HasFlowLabel: true, HasExtensionHeaders: true,
				ExtensionHeaders: []quic.IPv6ExtensionHeader{
					{Type: 0, Data: []byte{60, 0, 1, 4, 0, 0, 0, 0}},
					{Type: 60, Data: []byte{17, 0, 1, 4, 0, 0, 0, 0}},
				},
			},
			expected: "flow_label=0x0,ip6_ext=0-60,ip6_ext_hex=3c000104000000001100010400000000",
		},
		{
			desc: "IPv6 extension headers too long for the header",
			ip: quic.IPHeaderInfo{
				HasExtensionHeaders: true,
				ExtensionHeaders:    []quic.IPv6ExtensionHeader{{Type: 60, Data: make([]byte, maxExtensionsHex+8)}},
			},
			expected: "ip6_ext=60",
		},
		{
			desc:     "macOS: no flow label",
			ip:       quic.IPHeaderInfo{HasTTL: true, TTL: 64, HasExtensionHeaders: true},
			expected: "ttl=64,ttl_init=64,hops=0,ip6_ext=none",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			w := transportWriter{}
			writeQUICIPHeader(&w, test.ip)
			assert.Equal(t, test.expected, string(w.b))
		})
	}
}

func TestNewUDPRecord(t *testing.T) {
	assert.Equal(t, &udpRecord{}, newUDPRecord(quic.IPHeaderInfo{}))

	rec := newUDPRecord(quic.IPHeaderInfo{
		HasFlowLabel: true, FlowLabel: 0xabcde, HasExtensionHeaders: true,
		ExtensionHeaders: []quic.IPv6ExtensionHeader{{Type: 60, Data: []byte{17, 0, 1, 4, 0, 0, 0, 0}}},
	})
	assert.Equal(t, 0xabcde, *rec.FlowLabel)
	assert.Equal(t, []int{60}, rec.IPv6Extensions)
	assert.Equal(t, []byte{17, 0, 1, 4, 0, 0, 0, 0}, rec.IPv6ExtensionsRaw)
	assert.Nil(t, rec.IPOptions)

	rec = newUDPRecord(quic.IPHeaderInfo{HasOptions: true, Options: []byte{0x94, 4, 0, 0}})
	assert.Equal(t, []byte{0x94, 4, 0, 0}, rec.IPOptions)
	assert.Nil(t, rec.FlowLabel)

	// A field the kernel did not report is left out, whatever it holds.
	assert.Equal(t, &udpRecord{}, newUDPRecord(quic.IPHeaderInfo{FlowLabel: 1, Options: []byte{1}}))
}
