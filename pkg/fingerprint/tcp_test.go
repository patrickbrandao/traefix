package fingerprint

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tcpHeader builds a TCP header with the given flags, window and options, padded to a multiple of 4 bytes.
func tcpHeader(flags uint8, window uint16, opts ...byte) []byte {
	for len(opts)%4 != 0 {
		opts = append(opts, 0)
	}
	h := make([]byte, 20, 20+len(opts))
	h[12] = byte((20+len(opts))/4) << 4
	h[13] = flags
	h[14], h[15] = byte(window>>8), byte(window)
	return append(h, opts...)
}

// ipv4Packet wraps a TCP header in an IPv4 header with the DF flag and a non-zero ID, as Linux sends a SYN.
func ipv4Packet(ttl uint8, tcp []byte) []byte {
	ip := make([]byte, 20, 20+len(tcp))
	ip[0] = 0x45
	total := 20 + len(tcp)
	ip[2], ip[3] = byte(total>>8), byte(total)
	ip[4], ip[5] = 0x12, 0x34
	ip[6] = 0x40
	ip[8] = ttl
	ip[9] = 6
	copy(ip[12:16], []byte{192, 0, 2, 1})
	copy(ip[16:20], []byte{192, 0, 2, 2})
	return append(ip, tcp...)
}

// The expected values follow the FoxIO tool reading the same options through tshark.
func TestJA4T(t *testing.T) {
	testCases := []struct {
		desc     string
		tcp      []byte
		expected string
	}{
		{desc: "Linux", tcp: tcpHeader(0x02, 64240, 2, 4, 5, 0xb4, 4, 2, 8, 10, 0, 0, 0, 1, 0, 0, 0, 0, 1, 3, 3, 7), expected: "64240_2-4-8-1-3_1460_7"},
		{desc: "Windows", tcp: tcpHeader(0x02, 64240, 2, 4, 5, 0xb4, 1, 3, 3, 8, 1, 1, 4, 2), expected: "64240_2-1-3-1-1-4_1460_8"},
		{desc: "no option", tcp: tcpHeader(0x02, 8192), expected: "8192_00_00_00"},
		{desc: "zero window scale", tcp: tcpHeader(0x02, 5744, 2, 4, 0x05, 0x9c, 4, 2, 8, 10, 0, 0, 0, 1, 0, 0, 0, 0, 1, 3, 3, 0), expected: "5744_2-4-8-1-3_1436_00"},
		{desc: "one digit MSS", tcp: tcpHeader(0x02, 8192, 2, 4, 0, 9), expected: "8192_2_09_00"},
		{desc: "EOL and zeros", tcp: tcpHeader(0x02, 65535, 2, 4, 5, 0xb4, 4, 2, 0, 0), expected: "65535_2-4-0-0_1460_00"},
		{desc: "EOL and garbage", tcp: tcpHeader(0x02, 1, 0, 1, 3, 3, 7, 0, 0, 0), expected: "1_0_00_00"},
		{desc: "MSS with a wrong length", tcp: tcpHeader(0x02, 1, 2, 3, 5, 1), expected: "1_2-1_00_00"},
		{desc: "zero length", tcp: tcpHeader(0x02, 1, 2, 4, 5, 0xb4, 30, 0, 1, 1), expected: "1_2_1460_00"},
		{desc: "past the end", tcp: tcpHeader(0x02, 1, 2, 4, 5, 0xb4, 1, 3, 9, 7), expected: "1_2-1_1460_00"},
		{desc: "last MSS wins", tcp: tcpHeader(0x02, 1, 2, 4, 5, 0xb4, 2, 4, 2, 0x18), expected: "1_2-2_536_00"},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			assert.Equal(t, test.expected, ja4t(test.tcp))
		})
	}
}

func TestParseSYN(t *testing.T) {
	linux := tcpHeader(0x02, 64240, 2, 4, 5, 0xb4, 4, 2, 8, 10, 0, 0, 0, 1, 0, 0, 0, 0, 1, 3, 3, 7)
	linux[7] = 1
	syn, err := ParseSYN(ipv4Packet(57, linux))
	require.NoError(t, err)

	assert.Equal(t, 4, syn.IPVersion)
	assert.Equal(t, 57, syn.TTL)
	assert.Equal(t, []byte{192, 0, 2, 1}, syn.Src)
	assert.Equal(t, "64240_2-4-8-1-3_1460_7", syn.JA4T)
	assert.Equal(t, "4:57+7:0:1460:mss*44,7:mss,sok,ts,nop,ws:df,id+:0", syn.P0F)
	assert.True(t, syn.DF)
	assert.False(t, syn.IPIDZero)
	assert.Equal(t, 0, syn.IPOptionsLen)
	assert.Equal(t, 20+len(linux), syn.Length)
	assert.Equal(t, uint16(64240), syn.Window)
	assert.Equal(t, 1460, syn.MSS)
	assert.Equal(t, 7, syn.WScale)
	assert.True(t, syn.SACK)
	assert.True(t, syn.Timestamps)
	assert.False(t, syn.ECN)
	assert.False(t, syn.FastOpen)
	assert.Equal(t, "2-4-8-1-3", syn.Options)

	ecn := tcpHeader(0xc2, 1, 2, 4, 5, 0xb4)
	ecn[7] = 1
	syn, err = ParseSYN(ipv4Packet(64, ecn))
	require.NoError(t, err)
	assert.True(t, syn.ECN)
	assert.Equal(t, -1, syn.WScale)

	_, err = ParseSYN(ipv4Packet(64, tcpHeader(0x12, 1)))
	require.ErrorIs(t, err, errSYNNotSYN)
	_, err = ParseSYN([]byte{0x45, 0})
	require.ErrorIs(t, err, errSYNShort)

	udp := ipv4Packet(64, tcpHeader(0x02, 1))
	udp[9] = 17
	_, err = ParseSYN(udp)
	require.ErrorIs(t, err, errSYNNotTCP)
}

// TestGolden_SYN compares the JA4T and the p0f signature of each client SYN of the captures with the outputs of
// the FoxIO tool and of p0f on the full captures.
func TestGolden_SYN(t *testing.T) {
	files, err := filepath.Glob("testdata/golden/tcp/*.pcap")
	require.NoError(t, err)
	require.Len(t, files, 10)

	var ja4tChecked, p0fChecked int
	for _, file := range files {
		name := strings.TrimSuffix(file, ".pcap")
		t.Run(filepath.Base(name), func(t *testing.T) {
			ja4ts := goldenJA4T(t, name+".ja4.jsonl")
			sigs := goldenP0F(t, name+".p0f.txt")

			seen := map[netip.AddrPort]bool{}
			for _, p := range readPcap(t, file) {
				if p.flags&0x12 != 0x02 || seen[p.src] {
					continue
				}
				seen[p.src] = true

				syn, err := ParseSYN(p.ip)
				require.NoError(t, err, p.src.String())
				assert.Equal(t, p.src.Addr().AsSlice(), syn.Src)

				if expected, ok := ja4ts[p.src]; ok {
					assert.Equal(t, expected, syn.JA4T, p.src.String())
					ja4tChecked++
				}
				if expected, ok := sigs[p.src]; ok {
					assert.Equal(t, expected, syn.P0F, p.src.String())
					p0fChecked++
				}
			}
		})
	}
	t.Logf("%d JA4T and %d p0f signatures checked", ja4tChecked, p0fChecked)
	assert.GreaterOrEqual(t, ja4tChecked, 15)
	assert.GreaterOrEqual(t, p0fChecked, 15)
}

func goldenJA4T(t *testing.T, file string) map[netip.AddrPort]string {
	t.Helper()

	f, err := os.Open(file)
	require.NoError(t, err)
	t.Cleanup(func() { _ = f.Close() })

	out := map[netip.AddrPort]string{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		var line struct {
			Src     string `json:"src"`
			SrcPort uint16 `json:"src_port"`
			JA4T    string `json:"ja4t"`
		}
		require.NoError(t, json.Unmarshal(scanner.Bytes(), &line))
		if line.JA4T == "" {
			continue
		}
		addr, err := netip.ParseAddr(line.Src)
		require.NoError(t, err)
		out[netip.AddrPortFrom(addr, line.SrcPort)] = line.JA4T
	}
	require.NoError(t, scanner.Err())

	return out
}

// goldenP0F reads the raw_sig of the first syn observation of each client in the output of p0f -r.
func goldenP0F(t *testing.T, file string) map[netip.AddrPort]string {
	t.Helper()

	f, err := os.Open(file)
	require.NoError(t, err)
	t.Cleanup(func() { _ = f.Close() })

	out := map[netip.AddrPort]string{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := map[string]string{}
		_, rest, _ := strings.Cut(scanner.Text(), "] ")
		for field := range strings.SplitSeq(rest, "|") {
			k, v, _ := strings.Cut(field, "=")
			fields[k] = v
		}
		if fields["mod"] != "syn" {
			continue
		}
		host, port, ok := strings.Cut(fields["cli"], "/")
		require.True(t, ok)
		addr, err := netip.ParseAddr(host)
		require.NoError(t, err)
		n, err := strconv.ParseUint(port, 10, 16)
		require.NoError(t, err)
		key := netip.AddrPortFrom(addr, uint16(n))
		if _, ok := out[key]; !ok {
			out[key] = fields["raw_sig"]
		}
	}
	require.NoError(t, scanner.Err())

	return out
}

// The SYN of macOS 15 as tls.peet.ws (options_raw) and tcpip.incolumitas.com (flags 194, ip_off 16384) reported it.
// p0f gives the distance to the initial TTL and counts the padding after the EOL, which tls.peet.ws writes as
// "48+?" and tcpip.incolumitas.com as a second EOL.
func TestParseSYN_fields(t *testing.T) {
	opts, err := hex.DecodeString("02040578010303060101080a7b86defc0000000004020000")
	require.NoError(t, err)

	tcp := tcpHeader(tcpFlagSYN|tcpFlagECE|tcpFlagCWR, 65535, opts...)
	binary.BigEndian.PutUint32(tcp[4:8], 3628420317)
	binary.BigEndian.PutUint16(tcp[16:18], 11445)
	packet := ipv4Packet(48, tcp)
	packet[4], packet[5] = 0, 0
	binary.BigEndian.PutUint16(packet[10:12], 45496)

	syn, err := ParseSYN(packet)
	require.NoError(t, err)

	assert.Equal(t, "4:48+16:0:1400:65535,6:mss,nop,ws,nop,nop,ts,sok,eol+1:df,ecn:0", syn.P0F)
	assert.Equal(t, "65535_2-1-3-1-1-8-4-0-0_1400_6", syn.JA4T)
	assert.Equal(t, uint16(0x4000), syn.FragWord)
	assert.Equal(t, uint16(45496), syn.IPChecksum)
	assert.Equal(t, uint16(194), syn.Flags)
	assert.Equal(t, uint32(3628420317), syn.Seq)
	assert.Zero(t, syn.Ack)
	assert.Zero(t, syn.Urgent)
	assert.Equal(t, uint16(11445), syn.Checksum)
	assert.Equal(t, 44, syn.HeaderLen)
	assert.Zero(t, syn.PayloadLen)
	assert.Equal(t, uint32(0x7b86defc), syn.TSVal)
	assert.Zero(t, syn.TSEcr)
	assert.Equal(t, opts, syn.RawOptions)
	assert.True(t, syn.ECN)

	w := transportWriter{}
	writeTCPTransport(&w, &connInfo{synView: syn})
	assert.Equal(t, "proto=tcp,ipv=4,ttl=48,ttl_init=64,hops=16,dscp=0,ecn=0,df=1,ipid=0x0,ipopt=0,ip_frag=0x4000,"+
		"ip_csum=0xb1b8,syn_len=64,syn_win=65535,syn_mss=1400,mtu_est=1440,syn_wscale=6,syn_sack=1,syn_ts=1,syn_ecn=1,"+
		"syn_tfo=0,syn_opts=2-1-3-1-1-8-4-0-0,syn_flags=0xc2,syn_seq=3628420317,syn_ack=0,syn_urg=0,syn_csum=0x2cb5,"+
		"syn_hdr_len=44,syn_payload=0,syn_tsval=2072436476,syn_tsecr=0,"+
		"syn_opts_hex=02040578010303060101080a7b86defc0000000004020000", string(w.b))
}

func TestTransport_ipVersionWithoutSYN(t *testing.T) {
	testCases := []struct {
		desc     string
		src      string
		expected string
	}{
		{desc: "IPv4", src: "192.0.2.1:1234", expected: "proto=tcp,ipv=4"},
		{desc: "IPv4 mapped", src: "[::ffff:192.0.2.1]:1234", expected: "proto=tcp,ipv=4"},
		{desc: "IPv6", src: "[2001:db8::1]:1234", expected: "proto=tcp,ipv=6"},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			w := transportWriter{}
			writeTCPTransport(&w, &connInfo{src: netip.MustParseAddrPort(test.src)})
			assert.Equal(t, test.expected, string(w.b))
		})
	}
}

// ipv6Packet wraps a TCP header in an IPv6 header, with the given extension headers between them, each one given
// by its type and its bytes after the next header byte.
func ipv6Packet(hopLimit uint8, tcp []byte, exts ...[]byte) []byte {
	var chain []byte
	for i, ext := range exts {
		next := byte(6)
		if i+1 < len(exts) {
			next = exts[i+1][0]
		}
		chain = append(chain, next)
		chain = append(chain, ext[1:]...)
	}

	ip := make([]byte, 40, 40+len(chain)+len(tcp))
	ip[0] = 0x60
	payload := len(chain) + len(tcp)
	ip[4], ip[5] = byte(payload>>8), byte(payload)
	ip[6] = 6
	if len(exts) > 0 {
		ip[6] = exts[0][0]
	}
	ip[7] = hopLimit
	ip[23], ip[39] = 1, 2
	return append(append(ip, chain...), tcp...)
}

func TestParseSYN_ipv6Extensions(t *testing.T) {
	tcp := tcpHeader(tcpFlagSYN, 64800, 2, 4, 5, 0xa0, 4, 2, 8, 10, 0, 0, 0, 1, 0, 0, 0, 0, 1, 3, 3, 7)

	plain, err := ParseSYN(ipv6Packet(57, tcp))
	require.NoError(t, err)
	assert.Empty(t, plain.IPv6Extensions)
	assert.NotEmpty(t, plain.P0F)

	// A hop-by-hop header of 8 bytes with a PadN option, then a destination options header of 16 bytes.
	hopByHop := []byte{ipv6HopByHop, 0, 1, 4, 0, 0, 0, 0}
	destOpts := append([]byte{ipv6DestOptions, 1, 1, 12}, make([]byte, 12)...)
	syn, err := ParseSYN(ipv6Packet(57, tcp, hopByHop, destOpts))
	require.NoError(t, err)

	assert.Equal(t, []uint8{ipv6HopByHop, ipv6DestOptions}, syn.IPv6Extensions)
	assert.Len(t, syn.IPv6ExtensionsRaw, 24)
	assert.Equal(t, plain.JA4T, syn.JA4T)
	assert.Equal(t, plain.Length+24, syn.Length)
	assert.Equal(t, 57, syn.TTL)
	// p0f does not read a packet with extension headers.
	assert.Empty(t, syn.P0F)

	w := transportWriter{}
	writeTCPTransport(&w, &connInfo{synView: syn})
	assert.Contains(t, string(w.b), ",flow_label=0x0,ip6_ext=0-60,ip6_ext_hex=3c00010400000000060101"+
		"0c000000000000000000000000,syn_len=104,")

	w = transportWriter{}
	writeTCPTransport(&w, &connInfo{synView: plain})
	assert.Contains(t, string(w.b), ",flow_label=0x0,ip6_ext=none,syn_len=80,")
}

func TestParseSYN_ipv6ExtensionsMalformed(t *testing.T) {
	tcp := tcpHeader(tcpFlagSYN, 64800)

	testCases := []struct {
		desc string
		exts [][]byte
	}{
		{desc: "not the first fragment", exts: [][]byte{{ipv6Fragment, 0, 0, 8, 0, 0, 0, 1}}},
		{desc: "longer than the packet", exts: [][]byte{{ipv6HopByHop, 9, 0, 0, 0, 0, 0, 0}}},
		{desc: "unknown header", exts: [][]byte{{200, 0, 0, 0, 0, 0, 0, 0}}},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			_, err := ParseSYN(ipv6Packet(64, tcp, test.exts...))
			require.Error(t, err)
		})
	}
}

func TestParseSYN_ipv4Options(t *testing.T) {
	tcp := tcpHeader(tcpFlagSYN, 8192)
	packet := ipv4Packet(64, tcp)
	// A router alert option (RFC 2113) makes the header 24 bytes long.
	withOpts := append(append(append([]byte{}, packet[:20]...), 0x94, 4, 0, 0), tcp...)
	withOpts[0] = 0x46
	withOpts[3] = byte(len(withOpts))

	syn, err := ParseSYN(withOpts)
	require.NoError(t, err)
	assert.Equal(t, 4, syn.IPOptionsLen)
	assert.Equal(t, []byte{0x94, 4, 0, 0}, syn.IPOptions)

	w := transportWriter{}
	writeTCPTransport(&w, &connInfo{synView: syn})
	assert.Contains(t, string(w.b), ",ipopt=4,ip_frag=0x4000,ip_csum=0x0,ip_opts_hex=94040000,")
}

func FuzzParseSYN(f *testing.F) {
	tcp := tcpHeader(tcpFlagSYN, 64800, 2, 4, 5, 0xa0)
	f.Add(ipv4Packet(64, tcp))
	f.Add(ipv6Packet(64, tcp))
	f.Add(ipv6Packet(64, tcp, []byte{ipv6HopByHop, 0, 1, 4, 0, 0, 0, 0}))
	f.Add(ipv6Packet(64, tcp, []byte{ipv6AH, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0}))

	f.Fuzz(func(t *testing.T, packet []byte) {
		if syn, err := ParseSYN(packet); err == nil {
			w := transportWriter{}
			writeTCPTransport(&w, &connInfo{synView: syn})
		}
	})
}
