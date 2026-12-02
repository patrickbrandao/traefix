package main

import (
	"encoding/hex"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// The manifest lists every attribute the IP, TCP, UDP, QUIC, TLS and HTTP/2 and HTTP/3 layers can carry at the start
// of a connection, each one with a state, whether the client sent it or not: the lines are the same for every
// request, so that the difference between two clients is a plain diff of two manifests. The attributes come from
// the RFCs of each layer and from the IANA registries (registry.go).
//
// A line never holds a value that changes from one connection of the same client to the next (ports, sequence
// numbers, timestamps, random bytes, checksums): those are in the Traefix headers.

// The states of a manifest line.
const (
	// manPresent is an attribute the client sent, or a flag it set; its value follows when it is stable.
	manPresent = "present"
	// manAbsent is an attribute the client did not send, or a flag it left clear.
	manAbsent = "absent"
	// manNotCollected is an attribute Traefix does not report for this connection: an option turned off, an
	// older Traefix, or something no socket interface gives, such as the checksum of a UDP datagram.
	manNotCollected = "not_collected"
	// manNotApplicable is an attribute of another protocol: an IPv6 field of an IPv4 packet, TCP over QUIC.
	manNotApplicable = "not_applicable"
)

const (
	valZero    = "zero"
	valNonzero = "nonzero"
	ipv6Text   = "6"
)

type manifest struct {
	out pairs
}

func (m *manifest) put(key, state string, value ...string) {
	value = slices.DeleteFunc(value, func(v string) bool { return v == "" })
	if v := strings.Join(value, " "); v != "" {
		state += " " + v
	}
	m.out = append(m.out, pair{Key: key, Value: state})
}

// value writes an attribute that is always there when it applies: its value, or why it is unknown.
func (m *manifest) value(key string, applies bool, v string) {
	switch {
	case !applies:
		m.put(key, manNotApplicable)
	case v == "":
		m.put(key, manNotCollected)
	default:
		m.put(key, manPresent, v)
	}
}

// flag writes an attribute that is there or not: known tells whether Traefix reported it.
func (m *manifest) flag(key string, applies, known, set bool, value ...string) {
	switch {
	case !applies:
		m.put(key, manNotApplicable)
	case !known:
		m.put(key, manNotCollected)
	case set:
		m.put(key, manPresent, value...)
	default:
		m.put(key, manAbsent)
	}
}

func zeroOrNot(s string) string {
	if s == "" {
		return ""
	}
	if v, ok := parseHex(s); ok && strings.HasPrefix(s, "0x") && v == 0 {
		return valZero
	}
	if s == "0" {
		return valZero
	}
	return valNonzero
}

func regKey(prefix string, e regEntry, width int) string {
	id := strconv.FormatUint(e.id, 10)
	for len(id) < width {
		id = "0" + id
	}
	return prefix + id + "_" + e.name
}

// buildManifest writes the manifest of the request from the Traefix headers.
func buildManifest(r *http.Request, pfx string) pairs {
	tx := func(name string) string { return r.Header.Get(pfx + name) }
	t := kv(tx("Transport"))

	m := &manifest{}
	m.ipv4(t)
	m.ipv6(t)
	m.tcp(t)
	m.udp(t)
	m.quic(t, kv(tx("H3")))
	m.tls(kv(tx("Tls")), kv(tx("Tls-Hello")), t["proto"] == protoUDP)
	m.http2(tx("Proto"), kv(tx("H2-Detail")))
	m.http3(tx("Proto"), kv(tx("H3")))

	return m.out
}

// tlvOption is an option of the IPv4 header or of the TCP header.
type tlvOption struct {
	kind uint8
	data []byte
}

// parseTLV reads the options of an IPv4 or TCP header: kind 0 ends the list, kind 1 has no length, and the others
// carry their length, which counts the two bytes of the kind and of the length. It returns the options in order and
// the count of bytes after the end of the list, -1 when the list is malformed.
func parseTLV(raw []byte) tlvList {
	var opts []tlvOption
	i := 0
	for i < len(raw) {
		kind := raw[i]
		if kind == 0 {
			opts = append(opts, tlvOption{kind: kind})
			return tlvList{opts: opts, padding: len(raw) - i - 1}
		}
		if kind == 1 {
			opts = append(opts, tlvOption{kind: kind})
			i++
			continue
		}
		if i+1 >= len(raw) || raw[i+1] < 2 || i+int(raw[i+1]) > len(raw) {
			return tlvList{opts: opts, padding: -1}
		}
		l := int(raw[i+1])
		opts = append(opts, tlvOption{kind: kind, data: raw[i+2 : i+l]})
		i += l
	}
	return tlvList{opts: opts}
}

// tlvList is a list of options, and the count of bytes after its end, -1 for a malformed list.
type tlvList struct {
	opts    []tlvOption
	padding int
}

func (m *manifest) ipv4(t map[string]string) {
	// Without the Transport header nothing tells the version: both apply, and neither is collected.
	v4 := t["ipv"] != ipv6Text
	version := ""
	if t["ipv"] == "4" {
		version = "4"
	}
	m.value("ip4.version", v4, version)

	ihl := ""
	if opt, ok := atoi(t["ipopt"]); ok {
		ihl = strconv.Itoa(5 + opt/4)
	}
	m.value("ip4.ihl", v4, ihl)
	m.value("ip4.dscp", v4, t["dscp"])
	m.value("ip4.ecn", v4, t["ecn"])
	m.value("ip4.total_length", v4, t["syn_len"])
	m.value("ip4.identification", v4, zeroOrNot(t["ipid"]))

	frag, hasFrag := parseHex(t["ip_frag"])
	hasFrag = hasFrag && t["ip_frag"] != ""
	m.flag("ip4.flag_reserved", v4, hasFrag, frag&0x8000 != 0)
	m.flag("ip4.flag_df", v4, hasFrag || t["df"] != "", frag&0x4000 != 0 || t["df"] == "1")
	m.flag("ip4.flag_mf", v4, hasFrag, frag&0x2000 != 0)
	offset := ""
	if hasFrag {
		offset = strconv.Itoa(int(frag&0x1fff) * 8)
	}
	m.value("ip4.fragment_offset", v4, offset)
	m.value("ip4.ttl_initial", v4, t["ttl_init"])
	m.value("ip4.protocol", v4, ipProtocol(t))
	m.flag("ip4.header_checksum", v4, t["ip_csum"] != "", true)

	// The options: the length is in ipopt, the bytes in ip_opts_hex when there are any.
	optLen, hasLen := atoi(t["ipopt"])
	raw, err := hex.DecodeString(t["ip_opts_hex"])
	known := v4 && hasLen && (optLen == 0 || (err == nil && len(raw) > 0))
	m.flag("ip4.options", v4, hasLen, optLen > 0, strconv.Itoa(optLen)+" bytes")

	opts := parseTLV(raw).opts
	has := func(kind uint64) bool {
		return slices.ContainsFunc(opts, func(o tlvOption) bool { return uint64(o.kind) == kind })
	}
	for _, e := range ipv4OptionRegistry {
		m.flag(regKey("ip4.option.", e, 3), v4, known, has(e.id))
	}
	var unknown []string
	for _, o := range opts {
		if !slices.ContainsFunc(ipv4OptionRegistry, func(e regEntry) bool { return e.id == uint64(o.kind) }) {
			unknown = append(unknown, strconv.Itoa(int(o.kind)))
		}
	}
	m.flag("ip4.option.unregistered", v4, known, len(unknown) > 0, strings.Join(unknown, "-"))
}

func ipProtocol(t map[string]string) string {
	switch t["proto"] {
	case protoTCP:
		return "6"
	case protoUDP:
		return "17"
	}
	return ""
}

// ipv6ExtensionHeaders are the extension header types of the IANA registry (IPv6 Extension Header Types).
var ipv6ExtensionHeaders = []regEntry{
	{0, "hop_by_hop_options"},
	{43, "routing"},
	{44, "fragment"},
	{50, "esp"},
	{51, "authentication"},
	{60, "destination_options"},
	{135, "mobility"},
	{139, "hip"},
	{140, "shim6"},
	{253, "experiment_1"},
	{254, "experiment_2"},
}

func (m *manifest) ipv6(t map[string]string) {
	v6 := t["ipv"] != "4"
	version := ""
	if t["ipv"] == ipv6Text {
		version = ipv6Text
	}
	m.value("ip6.version", v6, version)
	m.value("ip6.dscp", v6, t["dscp"])
	m.value("ip6.ecn", v6, t["ecn"])
	m.value("ip6.flow_label", v6, zeroOrNot(t["flow_label"]))
	payload := ""
	if l, ok := atoi(t["syn_len"]); ok {
		payload = strconv.Itoa(l - 40)
	}
	m.value("ip6.payload_length", v6, payload)
	m.value("ip6.hop_limit_initial", v6, t["ttl_init"])

	chain := t["ip6_ext"]
	known := chain != ""
	var types []string
	if known && chain != "none" {
		types = strings.Split(chain, "-")
	}
	m.flag("ip6.extension_headers", v6, known, len(types) > 0, chain)
	for _, e := range ipv6ExtensionHeaders {
		// Of a UDP datagram, the kernel only hands over the headers that have a control message.
		reported := t["proto"] != protoUDP || slices.Contains(udpExtensionHeaders, e.id)
		m.flag(regKey("ip6.extension.", e, 3), v6, known && reported, slices.Contains(types, strconv.FormatUint(e.id, 10)))
	}
}

// udpExtensionHeaders are the IPv6 extension headers a UDP socket receives in control messages (RFC 3542): the
// hop-by-hop options, the routing header and the destination options.
var udpExtensionHeaders = []uint64{0, 43, 60}

// tcpFlagBits are the 12 bits after the data offset of the TCP header (IANA TCP Header Flags), from the high one.
var tcpFlagBits = []struct {
	mask uint64
	name string
}{
	{0x800, "reserved_bit_4"},
	{0x400, "reserved_bit_5"},
	{0x200, "reserved_bit_6"},
	{0x100, "flag_ae"},
	{0x080, "flag_cwr"},
	{0x040, "flag_ece"},
	{0x020, "flag_urg"},
	{0x010, "flag_ack"},
	{0x008, "flag_psh"},
	{0x004, "flag_rst"},
	{0x002, "flag_syn"},
	{0x001, "flag_fin"},
}

func (m *manifest) tcp(t map[string]string) {
	isTCP := t["proto"] != protoUDP
	// syn_hdr_len tells that Traefix sent the whole TCP header of the SYN.
	hdrLen, known := atoi(t["syn_hdr_len"])

	offset := ""
	if known {
		offset = strconv.Itoa(hdrLen / 4)
	}
	m.value("tcp.data_offset", isTCP, offset)
	flags, _ := parseHex(t["syn_flags"])
	for _, b := range tcpFlagBits {
		m.flag("tcp."+b.name, isTCP, known && t["syn_flags"] != "", flags&b.mask != 0)
	}
	m.value("tcp.window", isTCP, t["syn_win"])
	m.value("tcp.sequence_number", isTCP, zeroOrNot(t["syn_seq"]))
	m.value("tcp.acknowledgment_number", isTCP, zeroOrNot(t["syn_ack"]))
	m.value("tcp.urgent_pointer", isTCP, zeroOrNot(t["syn_urg"]))
	m.flag("tcp.checksum", isTCP, known && t["syn_csum"] != "", true)
	payload, _ := atoi(t["syn_payload"])
	m.flag("tcp.payload", isTCP, known, payload > 0, t["syn_payload"]+" bytes")

	raw, err := hex.DecodeString(t["syn_opts_hex"])
	m.tcpOptions(isTCP, known && err == nil && len(raw) == hdrLen-20, raw)
}

// tcpOptions writes the options of the SYN: their order, the padding, and one line for each kind of the registry.
func (m *manifest) tcpOptions(isTCP, known bool, raw []byte) {
	list := parseTLV(raw)
	opts, padding := list.opts, list.padding
	m.flag("tcp.options", isTCP, known, len(raw) > 0, strconv.Itoa(len(raw))+" bytes")

	var order, unknown []string
	for _, o := range opts {
		order = append(order, strconv.Itoa(int(o.kind)))
		if !slices.ContainsFunc(tcpOptionRegistry, func(e regEntry) bool { return e.id == uint64(o.kind) }) {
			unknown = append(unknown, strconv.Itoa(int(o.kind)))
		}
	}
	m.flag("tcp.options_order", isTCP, known, len(order) > 0, strings.Join(order, "-"))
	switch {
	case padding < 0:
		m.flag("tcp.options_padding", isTCP, known, true, "malformed")
	default:
		m.flag("tcp.options_padding", isTCP, known, padding > 0, strconv.Itoa(padding)+" bytes after eol")
	}

	for _, e := range tcpOptionRegistry {
		i := slices.IndexFunc(opts, func(o tlvOption) bool { return uint64(o.kind) == e.id })
		count := 0
		for _, o := range opts {
			if uint64(o.kind) == e.id {
				count++
			}
		}
		var detail []string
		if i >= 0 {
			detail = append(detail, tcpOptionDetail(opts[i]))
			if count > 1 {
				detail = append(detail, "x"+strconv.Itoa(count))
			}
		}
		m.flag(regKey("tcp.option.", e, 3), isTCP, known, i >= 0, detail...)
	}
	m.flag("tcp.option.unregistered", isTCP, known, len(unknown) > 0, strings.Join(unknown, "-"))
}

// tcpOptionDetail gives the stable part of a TCP option: the MSS, the window scale, whether each timestamp is
// zero, the length of a Fast Open cookie, the subtype of MPTCP, the identifier of an experiment.
func tcpOptionDetail(o tlvOption) string {
	d := o.data
	switch {
	case o.kind <= 1, o.kind == 4:
		return ""
	case o.kind == 2 && len(d) == 2:
		return strconv.Itoa(int(d[0])<<8 | int(d[1]))
	case o.kind == 3 && len(d) == 1:
		return strconv.Itoa(int(d[0]))
	case o.kind == 8 && len(d) == 8:
		val, ecr := valNonzero, valNonzero
		if d[0]|d[1]|d[2]|d[3] == 0 {
			val = valZero
		}
		if d[4]|d[5]|d[6]|d[7] == 0 {
			ecr = valZero
		}
		return "tsval=" + val + " tsecr=" + ecr
	case o.kind == 30 && len(d) > 0:
		return "subtype=" + strconv.Itoa(int(d[0]>>4)) + " len=" + strconv.Itoa(len(d)+2)
	case o.kind == 34:
		return "cookie=" + strconv.Itoa(len(d)) + " bytes"
	case (o.kind == 253 || o.kind == 254) && len(d) >= 2:
		return "exid=0x" + hex.EncodeToString(d[:2]) + " len=" + strconv.Itoa(len(d)+2)
	}
	return "len=" + strconv.Itoa(len(d)+2)
}

func (m *manifest) udp(t map[string]string) {
	isUDP := t["proto"] != protoTCP
	m.value("udp.length", isUDP, t["udp_len"])
	// The kernel checks the checksum and drops the surplus area before the socket: neither reaches Traefix.
	m.flag("udp.checksum", isUDP, false, false)
	m.flag("udp.options_rfc9868", isUDP, false, false)
}

// traefixTransportParameters are the names the H3 header gives to the transport parameters whose registry name it
// shortens.
var traefixTransportParameters = map[string]string{
	"original_dcid":   "original_destination_connection_id",
	"max_udp_payload": "max_udp_payload_size",
	"initial_scid":    "initial_source_connection_id",
	"retry_scid":      "retry_source_connection_id",
}

func (m *manifest) quic(t, h3 map[string]string) {
	isQUIC := t["proto"] != protoTCP
	m.value("quic.version", isQUIC, t["quic_ver"])
	m.value("quic.initial_datagram_size", isQUIC, t["initial_size"])
	m.value("quic.initial_datagrams", isQUIC, t["initial_pkts"])
	m.value("quic.dcid_length", isQUIC, t["dcid_len"])
	m.value("quic.scid_length", isQUIC, t["scid_len"])
	tokenLen, hasToken := atoi(t["token_len"])
	m.flag("quic.token", isQUIC, hasToken, tokenLen > 0, t["token_len"]+" bytes")
	m.value("quic.packet_number_length", isQUIC, t["pn_len"])
	m.value("quic.first_packet_number", isQUIC, t["pn"])
	m.value("quic.reserved_bits", isQUIC, t["initial_rsv"])
	m.value("quic.initial_frames", isQUIC, t["initial_frames"])

	m.quicTransportParameters(isQUIC, h3["tp"])
}

// quicTransportParameters writes the transport parameters. tp lists them in the client order: name:value, name for
// a flag, grease, 0x<id> for an unknown one.
func (m *manifest) quicTransportParameters(isQUIC bool, tp string) {
	sent := map[string]string{}
	var order, unknown []string
	grease, cut := 0, false
	for item := range strings.SplitSeq(tp, "-") {
		name, value, _ := strings.Cut(item, ":")
		switch {
		case name == "":
		case name == "grease":
			grease++
			order = append(order, name)
		case strings.HasPrefix(name, "…"):
			cut = true
		default:
			if full, ok := traefixTransportParameters[name]; ok {
				name = full
			}
			sent[name] = value
			order = append(order, name)
			if strings.HasPrefix(name, "0x") {
				unknown = append(unknown, name)
			}
		}
	}
	known := tp != ""
	m.flag("quic.transport_parameters_order", isQUIC, known, len(order) > 0, strings.Join(order, "-"))
	for _, e := range quicTransportParameterRegistry {
		value, ok := sent[e.name]
		if !ok {
			value, ok = sent["0x"+strconv.FormatUint(e.id, 16)]
		}
		if ok {
			unknown = slices.DeleteFunc(unknown, func(s string) bool { return s == "0x"+strconv.FormatUint(e.id, 16) })
		}
		// A list cut by the size of the header does not tell that a parameter is absent.
		m.flag("quic.transport_parameter."+e.name, isQUIC, known && (ok || !cut), ok, value)
	}
	m.flag("quic.transport_parameter.grease", isQUIC, known, grease > 0, "x"+strconv.Itoa(grease))
	m.flag("quic.transport_parameter.unregistered", isQUIC, known, len(unknown) > 0, strings.Join(unknown, "-"))
}

// tlsUnregisteredExtensions are the extensions the browsers send that the IANA registry does not list.
var tlsUnregisteredExtensions = []regEntry{
	{13172, "next_protocol_negotiation"},
	{17513, "application_settings_old"},
	{17613, "application_settings"},
	{30032, "channel_id"},
	{65445, "quic_transport_parameters_draft"},
}

// tlsExtensionDetail tells which keys of the Tls-Hello header describe the content of an extension.
var tlsExtensionDetail = map[uint64][]string{
	1:     {"max_frag"},
	5:     {"status_req"},
	10:    {"groups"},
	11:    {"point_formats"},
	13:    {"sigalgs"},
	15:    {keyHeartbeat},
	16:    {keyALPN},
	27:    {"cert_compress"},
	28:    {"record_limit"},
	34:    {"deleg_creds"},
	41:    {"psk_ids", "psk_binders"},
	43:    {"versions"},
	45:    {"psk_modes"},
	50:    {"sigalgs_cert"},
	51:    {"key_shares", "key_share_lens"},
	17513: {"alps"},
	17613: {"alps"},
	65037: {keyECH},
}

// Keys of the Tls and Tls-Hello headers.
const (
	keyHeartbeat = "heartbeat"
	keyALPN      = "alpn"
	keyECH       = "ech"
)

// The extensions whose length follows the server name, the session or a random padding, and not the client: the
// manifest leaves their length out.
var tlsVolatileLength = []uint64{0, 21, 35, 41, 65037}

func (m *manifest) tls(negotiated, hello map[string]string, quic bool) {
	// The negotiated parameters, which also tell what the server chose among the offers.
	hasTLS := len(negotiated) > 0
	for _, f := range [][2]string{{"version", "ver"}, {"cipher", "cipher"}, {"group", "group"}, {keyALPN, keyALPN}} {
		m.value("tls.negotiated."+f[0], true, negotiated[f[1]])
	}
	for _, f := range [][2]string{
		{"resumed", "resumed"},
		{"ech_accepted", keyECH},
		{"client_certificate", "client_cert"},
		{"hello_retry_request", "hrr"},
	} {
		m.flag("tls.negotiated."+f[0], true, hasTLS && negotiated[f[1]] != "", negotiated[f[1]] == "1")
	}

	m.tlsHello(hello, quic)
	m.tlsExtensions(hello)
}

func (m *manifest) tlsHello(hello map[string]string, quic bool) {
	known := len(hello) > 0
	m.flag("tls.hello.truncated_header", true, known, hello["truncated"] != "")
	m.value("tls.record.version", !quic, hello["record_ver"])
	m.value("tls.record.count", !quic, hello["records"])
	m.value("tls.hello.legacy_version", true, hello["legacy_ver"])
	sessionLen, hasSession := atoi(hello["session_id_len"])
	m.flag("tls.hello.session_id", true, hasSession, sessionLen > 0, hello["session_id_len"]+" bytes")
	m.value("tls.hello.compression_methods", true, hello["comp"])
	m.flag("tls.hello.trailing_bytes", true, known && hello["session_id_len"] != "", hello["trailing"] != "", hello["trailing"])

	ciphers := hexList(hello["ciphers"])
	count := ""
	if known {
		count = strconv.Itoa(len(ciphers))
	}
	m.value("tls.ciphers.count", true, count)
	m.value("tls.ciphers.order", true, hello["ciphers"])
	m.flag("tls.ciphers.empty_renegotiation_info_scsv", true, known, slices.Contains(ciphers, "00ff"))
	m.flag("tls.ciphers.fallback_scsv", true, known, slices.Contains(ciphers, "5600"))
	for _, list := range []string{"ciphers", "exts", "groups", "key_shares", "sigalgs", "versions"} {
		m.flag("tls.grease."+list, true, known, slices.Contains(hexList(hello[list]), "g"))
	}
}

// tlsExtensions writes the extensions of the ClientHello: their order, and one line for each type of the registry,
// with its length and what Traefix read of its content.
func (m *manifest) tlsExtensions(hello map[string]string) {
	known := len(hello) > 0
	cut := hello["truncated"] != ""
	exts := hexList(hello["exts"])
	lens := strings.Split(hello["ext_lens"], "-")
	hasLens := hello["ext_lens"] != "" && len(lens) == len(exts)
	count := ""
	if known {
		count = strconv.Itoa(len(exts))
	}
	m.value("tls.extensions.count", true, count)
	// A client that shuffles its extensions, as Chrome does, changes this line on each connection.
	m.value("tls.extensions.order", true, hello["exts"])
	sorted := slices.Clone(exts)
	slices.Sort(sorted)
	m.value("tls.extensions.sorted", true, strings.Join(sorted, "-"))

	registered := map[uint64]bool{}
	write := func(e regEntry) {
		registered[e.id] = true
		code := strconv.FormatUint(e.id|0x10000, 16)[1:]
		i := slices.Index(exts, code)
		var detail []string
		if i >= 0 {
			if hasLens && !slices.Contains(tlsVolatileLength, e.id) {
				detail = append(detail, "len="+lens[i])
			}
			for _, key := range tlsExtensionDetail[e.id] {
				v := hello[key]
				if key == keyECH {
					v = echStable(v)
				}
				if v != "" {
					detail = append(detail, key+"="+v)
				}
			}
		}
		m.flag(regKey("tls.extension.", e, 5), true, known && (i >= 0 || !cut), i >= 0, detail...)
	}
	for _, e := range tlsExtensionRegistry {
		write(e)
	}
	for _, e := range tlsUnregisteredExtensions {
		write(e)
	}

	var unknown []string
	for _, code := range exts {
		if v, err := strconv.ParseUint(code, 16, 16); err == nil && !registered[v] {
			unknown = append(unknown, code)
		}
	}
	m.flag("tls.extension.unregistered", true, known, len(unknown) > 0, strings.Join(unknown, "-"))
}

// echStable removes from the ech key of the Tls-Hello header (outer-kdf-aead-config-enc-payload) the configuration
// identifier, which a client without a configuration of the server draws at random.
func echStable(v string) string {
	parts := strings.Split(v, "-")
	if len(parts) != 6 {
		return v
	}
	return strings.Join(slices.Delete(parts, 3, 4), "-")
}

func (m *manifest) settings(prefix string, registry []regEntry, applies bool, list string) {
	sent := map[uint64]string{}
	var order, unknown []string
	grease := 0
	for item := range strings.SplitSeq(list, ";") {
		idText, value, ok := strings.Cut(item, ":")
		id, err := strconv.ParseUint(idText, 10, 64)
		if !ok || err != nil {
			continue
		}
		order = append(order, idText)
		switch {
		case slices.ContainsFunc(registry, func(e regEntry) bool { return e.id == id }):
			sent[id] = value
		case id >= 0x21 && (id-0x21)%0x1f == 0:
			// The identifiers HTTP/3 reserves to exercise the peers (RFC 9114 section 7.2.4.1).
			grease++
		default:
			unknown = append(unknown, idText)
		}
	}
	known := list != ""
	m.flag(prefix+"settings_order", applies, known, len(order) > 0, strings.Join(order, "-"))
	for _, e := range registry {
		value, ok := sent[e.id]
		m.flag(regKey(prefix+"setting.", e, 2), applies, known, ok, value)
	}
	m.flag(prefix+"setting.grease", applies, known, grease > 0, "x"+strconv.Itoa(grease))
	m.flag(prefix+"setting.unregistered", applies, known, len(unknown) > 0, strings.Join(unknown, "-"))
}

func (m *manifest) http2(proto string, d map[string]string) {
	isH2 := proto == "" || proto == "h2"
	m.settings("http2.", http2SettingRegistry, isH2, d["settings"])
	known := len(d) > 0
	m.flag("http2.window_update", isH2, known, d["window_update"] != "" && d["window_update"] != "00", d["window_update"])
	m.flag("http2.priority_frames", isH2, known, d["priority"] != "" && d["priority"] != "0", d["priority"])
	m.flag("http2.headers_priority", isH2, known, d["headers_priority"] != "", d["headers_priority"])
	m.value("http2.first_headers_flags", isH2, d["first_headers_flags"])
	m.value("http2.pseudo_header_order", isH2, d["pseudo"])
	// The lengths of the frames follow the request: only their kinds and order describe the client.
	var kinds []string
	for f := range strings.SplitSeq(d["frames"], "-") {
		if name, _, ok := strings.Cut(f, ":"); ok {
			kinds = append(kinds, name)
		}
	}
	m.value("http2.frames_order", isH2, strings.Join(kinds, "-"))
	m.value("http2.first_stream", isH2, d["first_stream"])
}

func (m *manifest) http3(proto string, h3 map[string]string) {
	m.settings("http3.", http3SettingRegistry, proto == "" || proto == "h3", h3["settings"])
}
