package main

import (
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"math"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The derived values are computed here from the Traefix headers, and never measured: each one says in
// SPEC.md which header fields it comes from. They exist so that a test reading /info.md finds, by name, what the
// public connection analyzers print (tcp4.ispfocus.net.br, tcpip.incolumitas.com, tls.peet.ws), without redoing
// the arithmetic, and without the mistakes those pages make.

// pair is a derived parameter, in the order shown.
type pair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type pairs []pair

func (p *pairs) add(key, value string) {
	if value != "" {
		*p = append(*p, pair{Key: key, Value: value})
	}
}

func (p *pairs) int(key string, v int) { p.add(key, strconv.Itoa(v)) }

func (p *pairs) bool(key string, v bool) { p.add(key, strconv.FormatBool(v)) }

// finding is one line of the TCP/IP evaluation, by the criteria of CRITERIA.md.
type finding struct {
	ID    string `json:"id"`
	State string `json:"state"`
	Name  string `json:"name"`
	Value string `json:"value"`
	Text  string `json:"text"`
}

const (
	stOK   = "ok"
	stInfo = "info"
	stWarn = "warn"

	// The transports of the proto key of the Transport header.
	protoTCP = "tcp"
	protoUDP = "udp"

	greaseName  = "GREASE"
	tls13Short  = "1.3"
	nameWindows = "Windows"

	// ttlRewritten is the initial TTL of network equipment, which no consumer system uses: on the SYN of one, a
	// device of the path rewrote it.
	ttlRewritten = "255"
)

// mtuRuler is the grade of an MTU (CRITERIA.md, "MTU estimado"), interpolated between the points.
var mtuRuler = [][2]int{{1340, 0}, {1480, 90}, {1492, 95}, {1500, 100}}

func mtuGrade(mtu int) int {
	if mtu <= mtuRuler[0][0] {
		return 0
	}
	for i := 1; i < len(mtuRuler); i++ {
		if mtu <= mtuRuler[i][0] {
			a, c := mtuRuler[i-1], mtuRuler[i]
			return int(math.Round(float64(a[1]) + float64(c[1]-a[1])*float64(mtu-a[0])/float64(c[0]-a[0])))
		}
	}
	return 100
}

func mtuClass(grade int) string {
	switch {
	case grade >= 95:
		return stOK
	case grade >= 60:
		return stInfo
	case grade >= 30:
		return stWarn
	}
	return "bad"
}

func mtuReading(mtu int) string {
	switch {
	case mtu > 1500:
		return "Acima de 1500: jumbo frames ou ajuste manual."
	case mtu == 1500:
		return "Ethernet/Wi-Fi sem túnel: o máximo da internet."
	case mtu >= 1480:
		return "Faixa do PPPoE (fibra e DSL) ou de um túnel leve: diferença desprezível."
	case mtu >= 1400:
		return "Túnel ou VPN no caminho (WireGuard 1420, IPsec ~1400), ou rede móvel."
	case mtu > 1340:
		return "Muito encapsulamento no caminho: túneis empilhados, VPN sobre VPN ou ajuste agressivo."
	}
	return "No mínimo crítico ou abaixo: pacotes grandes podem se perder (blackhole de PMTU)."
}

// mtuEstimate is the MTU the client sized its packets for: the MSS of the SYN plus the TCP and IP headers, or
// max_udp_payload of QUIC plus the UDP and IP headers. The 65527 of RFC 9000 is no plan.
type mtuEstimate struct {
	mtu, payload, l4, ip int
	base                 string
}

func estimateMTU(transport, h3 map[string]string) (mtuEstimate, bool) {
	e := mtuEstimate{ip: 20}
	if transport["ipv"] == "6" {
		e.ip = 40
	}
	switch transport["proto"] {
	case protoUDP:
		e.base, e.l4 = "max_udp_payload", 8
		for item := range strings.SplitSeq(h3["tp"], "-") {
			if v, ok := strings.CutPrefix(item, "max_udp_payload:"); ok {
				e.payload, _ = strconv.Atoi(v)
			}
		}
		if e.payload <= 0 || e.payload >= 65527 {
			return e, false
		}
	default:
		mss, ok := atoi(transport["syn_mss"])
		if !ok {
			return e, false
		}
		e.base, e.l4, e.payload = "syn_mss", 20, mss
	}
	e.mtu = e.payload + e.l4 + e.ip
	return e, true
}

// pathRTT is the round trip of the path in microseconds: the minimum or the handshake sample, and only then the
// smoothed RTT, which includes the time the client takes to check the certificate.
func pathRTT(transport, timing map[string]string) rttSample {
	for _, c := range []struct {
		m   map[string]string
		key string
	}{
		{transport, "rtt_min_us"},
		{timing, "tcp_rtt_us"},
		{transport, "rtt_syn_us"},
		{timing, "quic_min_rtt_us"},
		{timing, "quic_rtt_us"},
		{transport, "rtt_us"},
	} {
		if v, ok := atoi(c.m[c.key]); ok && v > 0 {
			return rttSample{us: v, key: c.key}
		}
	}
	return rttSample{}
}

// rttSample is a round trip in microseconds, and the header key it was read from.
type rttSample struct {
	us  int
	key string
}

func millis(us int) string {
	return strconv.FormatFloat(float64(us)/1000, 'f', 3, 64)
}

func parseHex(s string) (uint64, bool) {
	v, err := strconv.ParseUint(strings.TrimPrefix(s, "0x"), 16, 64)
	return v, err == nil
}

// addrKind names the kind of an address: for IPv6, what tcp4.ispfocus.net.br calls ipv6_type.
func addrKind(a netip.Addr) string {
	a = a.Unmap()
	if a.Is4() {
		switch {
		case a.IsLoopback():
			return "loopback"
		case a.IsLinkLocalUnicast():
			return "link-local"
		case a.IsPrivate():
			return "private"
		case netip.MustParsePrefix("100.64.0.0/10").Contains(a):
			return "cgnat"
		}
		return "public"
	}
	for _, p := range []struct{ prefix, name string }{
		{"2002::/16", "6to4"},
		{"2001::/32", "teredo"},
		{"64:ff9b::/96", "nat64"},
		{"64:ff9b:1::/48", "nat64"},
		{"2001:db8::/32", "documentation"},
	} {
		if netip.MustParsePrefix(p.prefix).Contains(a) {
			return p.name
		}
	}
	switch {
	case a.IsLoopback():
		return "loopback"
	case a.IsLinkLocalUnicast():
		return "link-local"
	case a.IsPrivate():
		return "ula"
	}
	return "native"
}

var dscpNames = map[int]string{
	0: "CS0", 8: "CS1", 10: "AF11", 12: "AF12", 14: "AF13", 16: "CS2", 18: "AF21", 20: "AF22", 22: "AF23",
	24: "CS3", 26: "AF31", 28: "AF32", 30: "AF33", 32: "CS4", 34: "AF41", 36: "AF42", 38: "AF43", 40: "CS5",
	44: "VA", 46: "EF", 48: "CS6", 56: "CS7",
}

var ecnNames = []string{"Not-ECT", "ECT(1)", "ECT(0)", "CE"} //nolint:misspell // The codepoints of RFC 3168.

// tcpFlagNames are the flags of the TCP header from the low bit, with AE (RFC 9768, the former NS) as the ninth.
var tcpFlagNames = []string{"FIN", "SYN", "RST", "PSH", "ACK", "URG", "ECE", "CWR", "AE"}

func tcpFlags(v uint64) string {
	var names []string
	for i, n := range tcpFlagNames {
		if v&(1<<i) != 0 {
			names = append(names, n)
		}
	}
	return strings.Join(names, ",")
}

// tcpOptionName names an option of the SYN, with its value for the MSS and the window scale.
func tcpOptionName(kind byte, data []byte) string {
	switch {
	case kind == 2 && len(data) == 2:
		return "mss=" + strconv.Itoa(int(data[0])<<8|int(data[1]))
	case kind == 3 && len(data) == 1:
		return "ws=" + strconv.Itoa(int(data[0]))
	case kind == 4:
		return "sackOK"
	case kind == 5:
		return "sack"
	case kind == 8 && len(data) == 8:
		return "ts"
	case kind == 30:
		return "mptcp"
	case kind == 34:
		return "tfo"
	}
	return "opt" + strconv.Itoa(int(kind))
}

// tcpOptions reads the bytes of the TCP options of the SYN: the options by name with their values, in order, and
// the count of bytes after the end of the list. An EOL ends the list (RFC 9293 section 3.1): the zero bytes after
// it are padding, not other EOL options, as p0f counts them (eol+1) and tshark and tcpip.incolumitas.com do not.
func tcpOptions(raw []byte) synOptions {
	var items []string
	i := 0
	for i < len(raw) {
		kind := raw[i]
		if kind == 0 {
			items = append(items, "eol")
			i++
			break
		}
		if kind == 1 {
			items = append(items, "nop")
			i++
			continue
		}
		if i+1 >= len(raw) || raw[i+1] < 2 || i+int(raw[i+1]) > len(raw) {
			items = append(items, "bad")
			i = len(raw)
			break
		}
		l := int(raw[i+1])
		items = append(items, tcpOptionName(kind, raw[i+2:i+l]))
		i += l
	}
	return synOptions{names: strings.Join(items, ","), padding: len(raw) - i}
}

// synOptions are the options of a SYN by name, and the count of bytes after the end of the list.
type synOptions struct {
	names   string
	padding int
}

// derive computes the derived parameters of the request and the TCP/IP evaluation.
func derive(r *http.Request, pfx string, c *clientClaim) (pairs, []finding) {
	tx := func(name string) string { return r.Header.Get(pfx + name) }
	transport, timing := kv(tx("Transport")), kv(tx("Timing"))
	hello, tlsKV, h3 := kv(tx("Tls-Hello")), kv(tx("Tls")), kv(tx("H3"))

	var p pairs
	deriveIP(&p, tx("Src-Ip"), transport)
	deriveTCP(&p, transport, timing)
	mtu, hasMTU := estimateMTU(transport, h3)
	deriveMTU(&p, transport, mtu, hasMTU)
	deriveRTT(&p, transport, timing)
	deriveOS(&p, transport, c)
	deriveTLS(&p, tlsKV, hello)
	deriveH2(&p, tx("H2"), kv(tx("H2-Detail")))
	deriveH3(&p, h3)

	return p, evaluate(transport, timing, mtu, hasMTU)
}

func deriveIP(p *pairs, src string, t map[string]string) {
	if a, err := netip.ParseAddr(src); err == nil {
		a = a.Unmap()
		v := 6
		if a.Is4() {
			v = 4
		}
		p.int("ip.version", v)
		p.bool("ip.is_ipv6", v == 6)
		p.add("ip.kind", addrKind(a))
	}

	dscp, okD := atoi(t["dscp"])
	ecn, okE := atoi(t["ecn"])
	if okD && okE {
		p.add("ip.tos", "0x"+strconv.FormatInt(int64(dscp<<2|ecn), 16))
		p.add("ip.dscp_name", dscpNames[dscp])
		if ecn >= 0 && ecn < len(ecnNames) {
			p.add("ip.ecn_name", ecnNames[ecn])
		}
	}

	switch t["proto"] {
	case protoTCP:
		p.int("ip.protocol", 6)
		p.add("ip.protocol_name", "TCP")
	case protoUDP:
		p.int("ip.protocol", 17)
		p.add("ip.protocol_name", "UDP")
	}

	synLen, hasLen := atoi(t["syn_len"])
	if t["ipv"] == "6" {
		deriveIPv6(p, t, synLen, hasLen)
		return
	}
	if opt, ok := atoi(t["ipopt"]); ok {
		p.int("ip.header_len", 20+opt)
		p.int("ip.ihl", (20+opt)/4)
		if hasLen {
			p.int("ip.payload_len", synLen-20-opt)
		}
	}
	if frag, ok := parseHex(t["ip_frag"]); ok && t["ip_frag"] != "" {
		p.bool("ip.rf", frag&0x8000 != 0)
		p.bool("ip.df", frag&0x4000 != 0)
		p.bool("ip.mf", frag&0x2000 != 0)
		p.int("ip.frag_offset", int(frag&0x1fff)*8)
	}
}

func deriveIPv6(p *pairs, t map[string]string, synLen int, hasLen bool) {
	if !hasLen && t["proto"] == "" {
		return
	}
	p.int("ip.header_len", 40)
	if hasLen {
		p.int("ip.payload_len", synLen-40)
	}
	if nxt, ok := ipv6NextHeader(t); ok {
		p.int("ip.next_header", nxt)
		p.add("ip.next_header_name", ipv6NextHeaderName(nxt))
	}
}

// ipv6NextHeader returns the Next Header field of the fixed IPv6 header: the first extension header when present,
// or the transport protocol (6 for TCP, 17 for UDP).
func ipv6NextHeader(t map[string]string) (int, bool) {
	if ext := t["ip6_ext"]; ext != "" && ext != "none" {
		first, _, _ := strings.Cut(ext, "-")
		if v, ok := atoi(first); ok {
			return v, true
		}
	}
	switch t["proto"] {
	case protoTCP:
		return 6, true
	case protoUDP:
		return 17, true
	}
	return 0, false
}

func ipv6NextHeaderName(nxt int) string {
	switch nxt {
	case 6:
		return "TCP"
	case 17:
		return "UDP"
	}
	if i := slices.IndexFunc(ipv6ExtensionHeaders, func(e regEntry) bool { return e.id == uint64(nxt) }); i >= 0 {
		return ipv6ExtensionHeaders[i].name
	}
	return ""
}

func deriveTCP(p *pairs, t, timing map[string]string) {
	if t["syn_flags"] != "" {
		if f, ok := parseHex(t["syn_flags"]); ok {
			p.int("tcp.flags", int(f))
			p.add("tcp.flags_names", tcpFlags(f))
		}
	}
	if l, ok := atoi(t["syn_hdr_len"]); ok {
		p.int("tcp.data_offset", l/4)
		p.int("tcp.options_len", l-20)
	}
	if raw, err := hex.DecodeString(t["syn_opts_hex"]); err == nil && len(raw) > 0 {
		opts := tcpOptions(raw)
		p.add("tcp.options", opts.names)
		p.int("tcp.options_padding", opts.padding)
	}

	deriveWindow(p, t, timing)

	// The kernel stamps the accept, not the SYN: the SYN arrived about one round trip of the handshake earlier.
	if rtt, ok := atoi(t["rtt_syn_us"]); ok && rtt > 0 {
		if at, err := time.Parse(time.RFC3339Nano, t["accepted"]); err == nil {
			p.add("tcp.syn_time_est", at.Add(-time.Duration(rtt)*time.Microsecond).UTC().Format(time.RFC3339Nano))
		}
	}
}

func deriveWindow(p *pairs, t, timing map[string]string) {
	win, okW := atoi(t["syn_win"])
	ws, okWS := atoi(t["syn_wscale"])
	if !okWS && !okW {
		ws, okWS = atoi(t["wscale_snd"])
	}
	if t["proto"] == protoTCP && (okW || okWS) {
		// The window of a SYN is never scaled (RFC 7323 section 2.2): the scale applies from the next segment.
		shift := min(ws, 14)
		rwin := 65535 << shift
		p.int("tcp.wscale_factor", 1<<shift)
		p.int("tcp.rwin_max", rwin)
		if rtt := pathRTT(t, timing).us; rtt > 0 {
			// A ceiling no connection reaches by itself: the real window comes from the autotuning of the
			// client. tcp4.ispfocus.net.br calls it bdp_mbps, which it is not.
			mbps := float64(rwin) * 8 / (float64(rtt) / 1e6) / 1e6
			p.add("tcp.rwin_ceiling_mbps", strconv.FormatFloat(mbps, 'f', 1, 64))
		}
		if okW {
			if mss, ok := atoi(t["syn_mss"]); ok && mss > 0 && win%mss == 0 {
				p.int("tcp.win_mss_multiple", win/mss)
			}
		}
	}
	if wnd, ok := atoi(t["wnd_snd"]); ok {
		if ws, ok := atoi(t["wscale_snd"]); ok {
			p.int("tcp.window_raw", wnd>>ws)
		}
	}
}

func deriveMTU(p *pairs, t map[string]string, e mtuEstimate, ok bool) {
	if ok {
		grade := mtuGrade(e.mtu)
		p.int("mtu.estimate", e.mtu)
		p.add("mtu.base", e.base)
		p.int("mtu.payload", e.payload)
		p.int("mtu.overhead", e.l4+e.ip)
		p.int("mtu.expected", 1500)
		p.int("mtu.gap", e.mtu-1500)
		p.int("mtu.grade", grade)
		p.add("mtu.class", mtuClass(grade))
		p.add("mtu.reading", mtuReading(e.mtu))
	}

	// tcpi_advmss loses the 12 bytes of the timestamps once the handshake is over: adding them back gives the MTU
	// of the interface of the server, which tcp4.ispfocus.net.br reports 12 bytes short (mtu_server).
	if adv, okA := atoi(t["mss_adv"]); okA && adv > 0 {
		overhead := 40
		if t["ipv"] == "6" {
			overhead = 60
		}
		if t["opt_ts"] == "1" {
			overhead += 12
		}
		p.int("mtu.server", adv+overhead)
	}
	p.add("mtu.server_route", t["pmtu"])
}

func deriveRTT(p *pairs, t, timing map[string]string) {
	if rtt := pathRTT(t, timing); rtt.us > 0 {
		p.int("rtt.path_us", rtt.us)
		p.add("rtt.path_ms", millis(rtt.us))
		p.add("rtt.path_source", rtt.key)
	}
	if v, ok := atoi(t["rtt_us"]); ok {
		p.add("rtt.smoothed_ms", millis(v))
	}
	if v, ok := atoi(t["rttvar_us"]); ok {
		p.add("rtt.var_ms", millis(v))
	}
}

func ttlFamily(ttlInit string) string {
	switch ttlInit {
	case "64":
		return "Linux, Android, macOS ou iOS"
	case "128":
		return nameWindows
	case ttlRewritten:
		return "equipamento de rede ou Unix"
	case "32":
		return "sistema antigo"
	}
	return ""
}

func deriveOS(p *pairs, t map[string]string, c *clientClaim) {
	stack := synStack(t["syn_win"], t["syn_opts"])
	if t["ttl_init"] == ttlRewritten && stack != "" {
		// None of the cataloged client stacks starts at 255: the SYN is the client's, the TTL is not.
		p.add("os.ttl_family", "TTL reescrito no caminho por equipamento de rede")
	} else {
		p.add("os.ttl_family", ttlFamily(t["ttl_init"]))
	}
	p.add("os.tcp_stack", stackNames[stack])
	claimed := osStack(c.OS)
	p.add("os.user_agent", c.OS)
	if stack != "" && claimed != "" {
		p.bool("os.mismatch", stack != claimed)
	}
}

var tlsVersionCodes = map[string]int{tls13Short: 772, "1.2": 771, "1.1": 770, "1.0": 769}

// hexList reads a list of the Tls-Hello header (0x values in hexadecimal separated by '-', g for GREASE).
func hexList(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "-")
}

func namedList(s string, nameOf func(uint16) string) string {
	items := hexList(s)
	for i, item := range items {
		if item == "g" {
			items[i] = greaseName
			continue
		}
		if v, err := strconv.ParseUint(item, 16, 16); err == nil {
			items[i] = nameOf(uint16(v))
		}
	}
	return strings.Join(items, ",")
}

func hexName(v uint16) string {
	return "0x" + strings.ToUpper(strconv.FormatUint(uint64(v)|0x10000, 16)[1:])
}

func fromTable(table map[uint16]string) func(uint16) string {
	return func(v uint16) string {
		if n, ok := table[v]; ok {
			return n
		}
		return hexName(v)
	}
}

// tlsExtensionName names an extension from the IANA registry, or from the ones the browsers send outside it.
func tlsExtensionName(v uint16) string {
	for _, list := range [][]regEntry{tlsExtensionRegistry, tlsUnregisteredExtensions} {
		if i := slices.IndexFunc(list, func(e regEntry) bool { return e.id == uint64(v) }); i >= 0 {
			return list[i].name
		}
	}
	return hexName(v)
}

func cipherName(v uint16) string {
	if n, ok := tlsCipherNames[v]; ok {
		return n
	}
	// crypto/tls answers 0xNNNN for the suites it does not implement.
	return tls.CipherSuiteName(v)
}

var (
	tlsCompNames        = map[int]string{0: "null", 1: "deflate", 64: "lzs"}
	tlsPointFormatNames = map[int]string{0: "uncompressed", 1: "ansiX962_compressed_prime", 2: "ansiX962_compressed_char2"}
	tlsPSKModeNames     = map[int]string{0: "psk_ke", 1: "psk_dhe_ke"}
	tlsStatusReqNames   = map[int]string{1: "ocsp"}
	tlsMaxFragBytes     = map[int]string{1: "512", 2: "1024", 3: "2048", 4: "4096"}
	tlsHeartbeatNames   = map[int]string{1: "peer_allowed_to_send", 2: "peer_not_allowed_to_send"}
)

func namedDecList(s string, table map[int]string) string {
	items := hexList(s)
	for i, item := range items {
		if v, ok := atoi(item); ok {
			if n, known := table[v]; known {
				items[i] = n
			}
		}
	}
	return strings.Join(items, ",")
}

func deriveTLS(p *pairs, tlsKV, hello map[string]string) {
	if code, ok := tlsVersionCodes[tlsKV["ver"]]; ok {
		p.int("tls.version_code", code)
	}
	for _, f := range []struct{ key, out string }{{"legacy_ver", "tls.legacy_version_code"}, {"record_ver", "tls.record_version_code"}} {
		if v, ok := parseHex(hello[f.key]); ok && hello[f.key] != "" {
			p.int(f.out, int(v))
		}
	}
	if len(hello) == 0 {
		return
	}

	p.add("tls.ciphers_names", namedList(hello["ciphers"], cipherName))
	p.add("tls.exts_names", namedList(hello["exts"], tlsExtensionName))
	p.add("tls.groups_names", namedList(hello["groups"], fromTable(tlsGroupNames)))
	p.add("tls.key_shares_names", namedList(hello["key_shares"], fromTable(tlsGroupNames)))
	p.add("tls.sigalgs_names", namedList(hello["sigalgs"], fromTable(tlsSigAlgNames)))
	p.add("tls.sigalgs_cert_names", namedList(hello["sigalgs_cert"], fromTable(tlsSigAlgNames)))
	p.add("tls.deleg_creds_names", namedList(hello["deleg_creds"], fromTable(tlsSigAlgNames)))
	p.add("tls.versions_names", namedList(hello["versions"], func(v uint16) string {
		if n := tls.VersionName(v); !strings.HasPrefix(n, "0x") {
			return n
		}
		return hexName(v)
	}))
	p.add("tls.comp_names", namedDecList(hello["comp"], tlsCompNames))
	p.add("tls.point_formats_names", namedDecList(hello["point_formats"], tlsPointFormatNames))
	p.add("tls.psk_modes_names", namedDecList(hello["psk_modes"], tlsPSKModeNames))
	p.add("tls.cert_compress_names", namedList(hello["cert_compress"], fromTable(map[uint16]string{1: "zlib", 2: "brotli", 3: "zstd"})))
	if v, ok := atoi(hello["status_req"]); ok {
		p.add("tls.status_req_name", tlsStatusReqNames[v])
	}
	if v, ok := atoi(hello["max_frag"]); ok {
		p.add("tls.max_frag_bytes", tlsMaxFragBytes[v])
	}
	if v, ok := atoi(hello["heartbeat"]); ok {
		p.add("tls.heartbeat_name", tlsHeartbeatNames[v])
	}

	// A cut header would give a fingerprint of part of the ClientHello.
	if hello["truncated"] == "" {
		fp := peetPrint(hello)
		p.add("tls.peetprint", fp)
		sum := md5.Sum([]byte(fp))
		p.add("tls.peetprint_hash", hex.EncodeToString(sum[:]))
	}
}

// peetPrint is the fingerprint of tls.peet.ws, as its source computes it (pagpeter/TrackMe,
// pkg/tls/fingerprint_tls.go), quirks included: only h2, http/1.1 and http/1.0 count in the ALPN, the PSK mode is
// the first one and reads 0 when the extension is absent, and the extensions are sorted as text.
func peetPrint(hello map[string]string) string {
	decimal := func(key string) []string {
		items := hexList(hello[key])
		for i, item := range items {
			if item == "g" {
				items[i] = greaseName
				continue
			}
			if v, err := strconv.ParseUint(item, 16, 16); err == nil {
				items[i] = strconv.FormatUint(v, 10)
			}
		}
		return items
	}

	var protos []string
	for proto := range strings.SplitSeq(hello["alpn"], "-") {
		switch strings.ToLower(proto) {
		case "h2":
			protos = append(protos, "2")
		case "http/1.1":
			protos = append(protos, "1.1")
		case "http/1.0":
			protos = append(protos, "1.0")
		}
	}

	groups := decimal("groups")
	for i, g := range groups {
		if g == "6969" {
			groups[i] = greaseName
		}
	}

	pskMode := "0"
	if modes := hexList(hello["psk_modes"]); len(modes) > 0 {
		pskMode = modes[0]
	}

	exts := decimal("exts")
	slices.Sort(exts)

	return strings.Join([]string{
		strings.Join(decimal("versions"), "-"),
		strings.Join(protos, "-"),
		strings.Join(groups, "-"),
		strings.Join(decimal("sigalgs"), "-"),
		pskMode,
		strings.Join(decimal("cert_compress"), "-"),
		strings.Join(decimal("ciphers"), "-"),
		strings.Join(exts, "-"),
	}, "|")
}

var h2SettingNames = map[string]string{
	"1": "HEADER_TABLE_SIZE", "2": "ENABLE_PUSH", "3": "MAX_CONCURRENT_STREAMS", "4": "INITIAL_WINDOW_SIZE",
	"5": "MAX_FRAME_SIZE", "6": "MAX_HEADER_LIST_SIZE", "8": "ENABLE_CONNECT_PROTOCOL", "9": "NO_RFC7540_PRIORITIES",
	"16": "TLS_RENEG_PERMITTED", "19780": "ENABLE_METADATA",
}

var h2PseudoNames = map[string]string{"m": ":method", "a": ":authority", "s": ":scheme", "p": ":path"}

var h2HeadersFlagBits = []struct {
	mask uint64
	name string
}{
	{0x01, "END_STREAM"},
	{0x04, "END_HEADERS"},
	{0x08, "PADDED"},
	{0x20, "PRIORITY"},
}

func h2HeadersFlags(v uint64) string {
	var names []string
	for _, b := range h2HeadersFlagBits {
		if v&b.mask != 0 {
			names = append(names, b.name)
		}
	}
	return strings.Join(names, ",")
}

func deriveH2(p *pairs, akamai string, detail map[string]string) {
	parts := strings.Split(akamai, "|")
	if len(parts) != 4 {
		return
	}
	sum := md5.Sum([]byte(akamai))
	p.add("h2.akamai_hash", hex.EncodeToString(sum[:]))

	var settings []string
	for s := range strings.SplitSeq(parts[0], ";") {
		id, value, ok := strings.Cut(s, ":")
		if !ok {
			continue
		}
		setting, known := h2SettingNames[id]
		if !known {
			setting = "UNKNOWN_SETTING_" + id
		}
		settings = append(settings, setting+"="+value)
	}
	p.add("h2.settings_names", strings.Join(settings, ";"))
	p.add("h2.window_update", parts[1])

	var pseudo []string
	for s := range strings.SplitSeq(parts[3], ",") {
		if n, ok := h2PseudoNames[s]; ok {
			pseudo = append(pseudo, n)
		}
	}
	p.add("h2.pseudo_names", strings.Join(pseudo, ","))
	if f, ok := parseHex(detail["first_headers_flags"]); ok && detail["first_headers_flags"] != "" {
		p.add("h2.first_headers_flags_names", h2HeadersFlags(f))
	}
}

func deriveH3(p *pairs, h3 map[string]string) {
	if h3["settings"] == "" {
		return
	}
	var settings []string
	for s := range strings.SplitSeq(h3["settings"], ";") {
		idText, value, ok := strings.Cut(s, ":")
		if !ok {
			continue
		}
		id, err := strconv.ParseUint(idText, 10, 64)
		setting := "UNKNOWN_SETTING_" + idText
		if err == nil {
			if i := slices.IndexFunc(http3SettingRegistry, func(e regEntry) bool { return e.id == id }); i >= 0 {
				setting = strings.ToUpper(http3SettingRegistry[i].name)
			} else if id >= 0x21 && (id-0x21)%0x1f == 0 {
				setting = greaseName
			}
		}
		settings = append(settings, setting+"="+value)
	}
	p.add("h3.settings_names", strings.Join(settings, ";"))
}

type findings []finding

func (f *findings) add(id, state, name, value, text string) {
	*f = append(*f, finding{ID: id, State: state, Name: name, Value: value, Text: text})
}

// evaluate is the TCP/IP evaluation of the page (CRITERIA.md): most lines describe the system or the access
// network, and only a few tell whether the connection is good.
func evaluate(t, timing map[string]string, mtu mtuEstimate, hasMTU bool) []finding {
	var out findings

	if rtt := pathRTT(t, timing).us; rtt > 0 {
		value := millis(rtt) + " ms"
		switch ms := rtt / 1000; {
		case ms < 30:
			out.add("latency", stOK, "Latência", value, "Excelente para jogos, chamadas e navegação.")
		case ms < 80:
			out.add("latency", stOK, "Latência", value, "Boa para qualquer uso.")
		case ms < 300:
			out.add("latency", stInfo, "Latência", value, "Depende da distância até o servidor: normal de longe; de perto, pode indicar Wi-Fi ou rede congestionada.")
		default:
			out.add("latency", stWarn, "Latência", value, "Alta: chamadas e jogos sofrem. Comum em satélite geoestacionário.")
		}
	}

	if hasMTU {
		grade := mtuGrade(mtu.mtu)
		out.add("mtu", mtuClass(grade), "MTU estimado", strconv.Itoa(mtu.mtu)+" bytes, nota "+strconv.Itoa(grade)+"/100",
			mtu.base+" "+strconv.Itoa(mtu.payload)+" + "+strconv.Itoa(mtu.l4+mtu.ip)+" de cabeçalhos. "+mtuReading(mtu.mtu))
	}

	evaluateSYN(&out, t)
	evaluateIP(&out, t)

	return out
}

func evaluateSYN(out *findings, t map[string]string) {
	if t["proto"] == protoTCP && t["syn_win"] != "" {
		ws, ok := atoi(t["syn_wscale"])
		switch {
		case !ok:
			out.add("window_scale", stWarn, "Escala de janela", "ausente", "Sem escala, a janela fica em 64 KB: downloads longos ficam limitados.")
		case ws == 0:
			out.add("window_scale", stWarn, "Escala de janela", "0", "Sem escala, a janela fica em 64 KB: downloads longos ficam limitados.")
		default:
			state := stInfo
			if ws >= 5 {
				state = stOK
			}
			out.add("window_scale", state, "Escala de janela", "2^"+strconv.Itoa(ws),
				"Teto teórico de "+strconv.Itoa(65535<<min(ws, 14))+" bytes; o sistema ajusta a janela real conforme a necessidade.")
		}
	}

	switch t["syn_sack"] {
	case "1":
		out.add("sack", stOK, "SACK", "ativo", "Recupera pacotes perdidos sem reenviar tudo.")
	case "0":
		out.add("sack", stWarn, "SACK", "ausente", "Perdas custam mais: pilha antiga ou equipamento no caminho removendo a opção.")
	}
	switch t["syn_ts"] {
	case "1":
		out.add("timestamps", stInfo, "Timestamps TCP", "ativos", "Padrão de Linux, Android, macOS e iOS.")
	case "0":
		out.add("timestamps", stInfo, "Timestamps TCP", "desativados", "Padrão do Windows; não é problema.")
	}
	switch t["syn_ecn"] {
	case "1":
		out.add("ecn", stInfo, "ECN", "pedido", "O sistema pede aviso de congestionamento sem perda (Apple faz isso).")
	case "0":
		out.add("ecn", stInfo, "ECN", "não pedido", "Windows e Linux não pedem por padrão; não é problema.")
	}
	if t["syn_tfo"] == "1" {
		out.add("tfo", stInfo, "TCP Fast Open", "usado", "Atalho de abertura de conexão, raro na web.")
	}
}

func evaluateIP(out *findings, t map[string]string) {
	if t["ttl_init"] != "" {
		out.add("hops", stInfo, "Saltos de rede", t["hops"]+" (TTL "+t["ttl"]+")", "Quantos roteadores o pacote atravessou; mais saltos não significa conexão pior.")
	}
	if t["ipv"] != "6" && t["df"] == "0" {
		out.add("df", stWarn, "Não fragmentar (DF)", "desligado", "Incomum: algum equipamento ou VPN apagou a marca no caminho.")
	}
	if v, ok := atoi(t["ipopt"]); ok && v > 0 {
		out.add("ip_options", stWarn, "Opções IP", t["ipopt"]+" bytes", "Navegadores não usam opções IP: pacote atípico.")
	}
	if t["ecn"] == "3" {
		out.add("ip_ecn", stWarn, "ECN no IP", "CE", "Um equipamento do caminho altera os bits de congestionamento.")
	}
	if v, ok := atoi(t["dscp"]); ok && v > 0 {
		out.add("dscp", stInfo, "Prioridade (DSCP)", t["dscp"], "Marcada pela rede do cliente ou remarcada pelo provedor; sem efeito na internet.")
	}
	if v, ok := atoi(t["retrans"]); ok {
		text := "Nenhum reenvio nesta conexão. Uma conexão curta não mede perda de pacotes."
		if v > 0 {
			text = "Houve reenvio nesta conexão; uma ocorrência isolada não indica problema."
		}
		out.add("retrans", stInfo, "Reenvios", t["retrans"], text)
	}
}
