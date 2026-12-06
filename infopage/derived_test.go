package main

import (
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

// txtFalse is how the derived flags are written.
const txtFalse = "false"

// The headers below are the ones Traefix set on a request of curl 8.7.1 (LibreSSL) from macOS, made minutes apart
// from requests of the same machine to tls.peet.ws, tcpip.incolumitas.com and tcp4.ispfocus.net.br: the expected
// values are what those pages answered, except where they are wrong, as the comments tell.
func newDerivedRequest(t *testing.T) *http.Request {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/info.md", http.NoBody)
	req.Header.Set("User-Agent", "curl/8.7.1")
	req.Header.Set("X-Traefix-Src-Ip", "191.37.76.135")
	req.Header.Set("X-Traefix-H2", "3:100;4:10485760;2:0|1048510465|0|m,s,a,p")
	req.Header.Set("X-Traefix-H2-Detail", "settings=3:100;4:10485760;2:0,window_update=1048510465,priority=0,"+
		"first_headers_flags=0x5,pseudo=m-s-a-p,frames=settings:18-window_update:4-headers:35,first_stream=1")
	req.Header.Set("X-Traefix-Tls", "ver=1.3,cipher=TLS_CHACHA20_POLY1305_SHA256,group=X25519,alpn=h2")
	req.Header.Set("X-Traefix-Tls-Hello", "record_ver=0301,legacy_ver=0303,session_id_len=32,comp=0,"+
		"ciphers=1303-1302-1301-cca9-cca8-ccaa-c030-c02c-c028-c024-c014-c00a-009f-006b-0039-ff85-00c4-0088-0081-"+
		"009d-003d-0035-00c0-0084-c02f-c02b-c027-c023-c013-c009-009e-0067-0033-00be-0045-009c-003c-002f-00ba-0041-"+
		"c011-c007-0005-0004-c012-c008-0016-000a-00ff,exts=002b-0033-0000-000b-000a-000d-0010,"+
		"groups=001d-0017-0018-0019,key_shares=001d,key_share_lens=32,"+
		"sigalgs=0806-0601-0603-0805-0501-0503-0804-0401-0403-0201-0203,versions=0304-0303-0302-0301,"+
		"point_formats=0,alpn=h2-http/1.1,ech_ext=0")
	req.Header.Set("X-Traefix-Transport", "proto=tcp,ipv=4,ttl=47,ttl_init=64,hops=17,dscp=0,ecn=0,df=1,ipid=0x0,"+
		"ipopt=0,ip_frag=0x4000,ip_csum=0xb1b8,syn_len=64,syn_win=65535,syn_mss=1412,mtu_est=1452,syn_wscale=6,"+
		"syn_sack=1,syn_ts=1,syn_ecn=1,syn_tfo=0,syn_opts=2-1-3-1-1-8-4-0-0,syn_flags=0xc2,syn_seq=3628420317,"+
		"syn_ack=0,syn_urg=0,syn_csum=0x2cb5,syn_hdr_len=44,syn_payload=0,syn_tsval=3009795607,syn_tsecr=0,"+
		"syn_opts_hex=02040584010303060101080ab365de170000000004020000,mss_snd=1400,mss_rcv=536,mss_adv=1448,"+
		"pmtu=1500,wscale_snd=6,wscale_rcv=12,opt_ts=1,opt_sack=1,opt_ecn=1,opt_wscale=1,wnd_snd=127360,"+
		"rtt_syn_us=41294,rtt_us=40296,rttvar_us=13341,rtt_min_us=37017,cwnd=10,retrans=0,lost=0,cc=htcp,"+
		"accepted=2026-12-02T17:34:36.710026919Z,conn_age_us=50737,req_seq=1")
	return req
}

func TestDerive(t *testing.T) {
	claim := parseUA("curl/8.7.1")
	derived, findings := derive(newDerivedRequest(t), "X-Traefix-", &claim)

	got := map[string]string{}
	for _, d := range derived {
		if _, dup := got[d.Key]; dup {
			t.Errorf("%s listed twice", d.Key)
		}
		got[d.Key] = d.Value
	}

	want := map[string]string{
		"ip.version":       "4",
		"ip.is_ipv6":       txtFalse,
		"ip.kind":          "public",
		"ip.tos":           "0x0",
		"ip.dscp_name":     "CS0",
		"ip.ecn_name":      "Not-ECT", //nolint:misspell // The codepoint of RFC 3168.
		"ip.protocol":      "6",
		"ip.protocol_name": "TCP",
		"ip.header_len":    "20",
		"ip.ihl":           "5",
		"ip.payload_len":   "44",
		"ip.rf":            txtFalse,
		"ip.df":            "true",
		"ip.mf":            txtFalse,
		// tcpip.incolumitas.com prints the whole flags word as ip_off (16384): the offset is zero.
		"ip.frag_offset":  "0",
		"tcp.flags":       "194",
		"tcp.flags_names": "SYN,ECE,CWR",
		// tcpip.incolumitas.com prints tcp_header_length 20 beside tcp_off 11: the header has 44 bytes.
		"tcp.data_offset": "11",
		"tcp.options_len": "24",
		// One EOL and one byte of padding, as p0f reads it (eol+1); tcpip.incolumitas.com lists two EOL.
		"tcp.options":         "mss=1412,nop,ws=6,nop,nop,ts,sackOK,eol",
		"tcp.options_padding": "1",
		// client_rwin_max of tcp4.ispfocus.net.br.
		"tcp.wscale_factor": "64",
		"tcp.rwin_max":      "4194240",
		"tcp.window_raw":    "1990",
		"tcp.syn_time_est":  "2026-12-02T17:34:36.668732919Z",
		// mtu_path of tcp4.ispfocus.net.br; its label says "MTU 1440 ou 1480, timestamps OFF" with timestamps on.
		"mtu.estimate": "1452",
		"mtu.base":     "syn_mss",
		"mtu.payload":  "1412",
		"mtu.overhead": "40",
		"mtu.expected": "1500",
		"mtu.gap":      "-48",
		"mtu.grade":    "72",
		"mtu.class":    "info",
		// tcp4.ispfocus.net.br answers mtu_server 1488, forgetting the timestamps it added for the path.
		"mtu.server":       "1500",
		"mtu.server_route": "1500",
		"rtt.path_us":      "37017",
		"rtt.path_ms":      "37.017",
		"rtt.path_source":  "rtt_min_us",
		"rtt.smoothed_ms":  "40.296",
		"rtt.var_ms":       "13.341",
		"os.ttl_family":    "Linux, Android, macOS ou iOS",
		"os.tcp_stack":     "Apple (macOS/iOS)",
		// tls.peet.ws calls the version of the ClientHello tls_version_record: the record carries 769.
		"tls.version_code":        "772",
		"tls.legacy_version_code": "771",
		"tls.record_version_code": "769",
		"tls.groups_names":        "x25519,secp256r1,secp384r1,secp521r1",
		"tls.key_shares_names":    "x25519",
		"tls.versions_names":      "TLS 1.3,TLS 1.2,TLS 1.1,TLS 1.0",
		"tls.comp_names":          "null",
		"tls.point_formats_names": "uncompressed",
		"tls.exts_names": "supported_versions,key_share,server_name,ec_point_formats,supported_groups," +
			"signature_algorithms,application_layer_protocol_negotiation",
		"tls.sigalgs_names": "rsa_pss_rsae_sha512,rsa_pkcs1_sha512,ecdsa_secp521r1_sha512,rsa_pss_rsae_sha384," +
			"rsa_pkcs1_sha384,ecdsa_secp384r1_sha384,rsa_pss_rsae_sha256,rsa_pkcs1_sha256,ecdsa_secp256r1_sha256," +
			"rsa_pkcs1_sha1,ecdsa_sha1",
		// peetprint and peetprint_hash of tls.peet.ws.
		"tls.peetprint": "772-771-770-769|2-1.1|29-23-24-25|2054-1537-1539-2053-1281-1283-2052-1025-1027-513-515|0||" +
			"4867-4866-4865-52393-52392-52394-49200-49196-49192-49188-49172-49162-159-107-57-65413-196-136-129-157-" +
			"61-53-192-132-49199-49195-49191-49187-49171-49161-158-103-51-190-69-156-60-47-186-65-49169-49159-5-4-" +
			"49170-49160-22-10-255|0-10-11-13-16-43-51",
		"tls.peetprint_hash": "0d6ceceb9e71ec096d2022ad0651e2f2",
		// akamai_fingerprint_hash and the SETTINGS of tls.peet.ws.
		"h2.akamai_hash":               "64a832f547be33249bf4d33e8a46c5dc",
		"h2.settings_names":            "MAX_CONCURRENT_STREAMS=100;INITIAL_WINDOW_SIZE=10485760;ENABLE_PUSH=0",
		"h2.window_update":             "1048510465",
		"h2.pseudo_names":              ":method,:scheme,:authority,:path",
		"h2.first_headers_flags_names": "END_STREAM,END_HEADERS",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}

	// tls.peet.ws leaves 0x00C0, 0x00C4 without a name; only the private 0xFF85 has none.
	names := got["tls.ciphers_names"]
	for _, name := range []string{
		"TLS_CHACHA20_POLY1305_SHA256,TLS_AES_256_GCM_SHA384,TLS_AES_128_GCM_SHA256,",
		",0xFF85,TLS_DHE_RSA_WITH_CAMELLIA_256_CBC_SHA256,TLS_DHE_RSA_WITH_CAMELLIA_256_CBC_SHA,",
		",TLS_RSA_WITH_CAMELLIA_256_CBC_SHA256,",
		",TLS_EMPTY_RENEGOTIATION_INFO_SCSV",
	} {
		if !strings.Contains(names, name) {
			t.Errorf("tls.ciphers_names %q misses %q", names, name)
		}
	}

	// A program has no system to compare the SYN with.
	if _, ok := got["os.mismatch"]; ok {
		t.Error("os.mismatch without a system in the User-Agent")
	}

	states := map[string]string{}
	for _, f := range findings {
		states[f.ID] = f.State
	}
	wantStates := map[string]string{
		"latency": stOK, "mtu": stInfo, "window_scale": stOK, "sack": stOK, "timestamps": stInfo, "ecn": stInfo,
		"hops": stInfo, "retrans": stInfo,
	}
	for id, state := range wantStates {
		if states[id] != state {
			t.Errorf("analysis %s = %q, want %q", id, states[id], state)
		}
	}
	if len(states) != len(wantStates) {
		t.Errorf("analysis = %v", states)
	}
}

func TestDerive_osMismatch(t *testing.T) {
	req := newDerivedRequest(t)
	ua := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36"

	claim := parseUA(ua)
	derived, _ := derive(req, "X-Traefix-", &claim)
	for _, d := range derived {
		if d.Key == "os.mismatch" {
			if d.Value != "true" {
				t.Errorf("os.mismatch = %q", d.Value)
			}
			return
		}
	}
	t.Error("os.mismatch missing")
}

func TestDerive_ttlRewritten(t *testing.T) {
	testCases := []struct {
		desc     string
		synOpts  string
		expected string
	}{
		{desc: "SYN of a consumer system", synOpts: "2-1-3-1-1-8-4-0-0", expected: "TTL reescrito no caminho por equipamento de rede"},
		{desc: "SYN not cataloged", synOpts: "2", expected: "equipamento de rede ou Unix"},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			req := newDerivedRequest(t)
			transport := req.Header.Get("X-Traefix-Transport")
			transport = strings.Replace(transport, "ttl_init=64", "ttl_init=255", 1)
			transport = strings.Replace(transport, "syn_opts=2-1-3-1-1-8-4-0-0", "syn_opts="+test.synOpts, 1)
			req.Header.Set("X-Traefix-Transport", transport)

			derived, _ := derive(req, "X-Traefix-", &clientClaim{})
			for _, d := range derived {
				if d.Key == "os.ttl_family" {
					if d.Value != test.expected {
						t.Errorf("os.ttl_family = %q", d.Value)
					}
					return
				}
			}
			t.Error("os.ttl_family missing")
		})
	}
}

func TestDerive_withoutTraefix(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)

	derived, findings := derive(req, "X-Traefix-", &clientClaim{})
	if len(derived) != 0 || len(findings) != 0 {
		t.Errorf("derived = %v, findings = %v", derived, findings)
	}
}

func TestPeetPrint_grease(t *testing.T) {
	// The GREASE values keep their place, the h3 of the ALPN is dropped, and the extensions are sorted as text.
	hello := kv("ciphers=g-1301,exts=g-0000-0033-002d-4469-0010-g,groups=g-11ec-001d,sigalgs=0403-0804," +
		"versions=g-0304-0303,psk_modes=1,cert_compress=0002,alpn=h3-h2-http/1.1")

	want := "GREASE-772-771|2-1.1|GREASE-4588-29|1027-2052|1|2|GREASE-4865|0-16-17513-45-51-GREASE-GREASE"
	if got := peetPrint(hello); got != want {
		t.Errorf("peetPrint = %q, want %q", got, want)
	}
}

func TestTCPOptions(t *testing.T) {
	testCases := []struct {
		desc    string
		raw     string
		names   string
		padding int
	}{
		{desc: "Linux", raw: "020405b40402080a000000010000000001030307", names: "mss=1460,sackOK,ts,nop,ws=7"},
		{desc: "Windows", raw: "020405b40103030801010402", names: "mss=1460,nop,ws=8,nop,nop,sackOK"},
		{desc: "Apple", raw: "02040578010303060101080a7b86defc0000000004020000", names: "mss=1400,nop,ws=6,nop,nop,ts,sackOK,eol", padding: 1},
		{desc: "fast open", raw: "22020101", names: "tfo,nop,nop"},
		{desc: "unknown", raw: "fd04abcd", names: "opt253"},
		{desc: "cut", raw: "0204", names: "bad"},
		{desc: "zero length", raw: "02000000", names: "bad"},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			raw, err := hex.DecodeString(test.raw)
			if err != nil {
				t.Fatal(err)
			}
			got := tcpOptions(raw)
			if got.names != test.names || got.padding != test.padding {
				t.Errorf("tcpOptions = %q, %d", got.names, got.padding)
			}
		})
	}
}

func TestAddrKind(t *testing.T) {
	testCases := map[string]string{
		"191.37.76.135":       "public",
		"10.1.2.3":            "private",
		"100.64.0.1":          "cgnat",
		"::ffff:192.168.0.1":  "private",
		"2804:14d::1":         "native",
		"2002:c000:204::1":    "6to4",
		"2001:0:4136:e378::1": "teredo",
		"64:ff9b::c000:201":   "nat64",
		"fd00::1":             "ula",
		"fe80::1":             "link-local",
	}
	for addr, want := range testCases {
		if got := addrKind(netip.MustParseAddr(addr)); got != want {
			t.Errorf("addrKind(%s) = %q, want %q", addr, got, want)
		}
	}
}

func TestMTUGrade(t *testing.T) {
	for mtu, want := range map[int]int{1300: 0, 1340: 0, 1400: 39, 1420: 51, 1480: 90, 1492: 95, 1500: 100, 9000: 100} {
		if got := mtuGrade(mtu); got != want {
			t.Errorf("mtuGrade(%d) = %d, want %d", mtu, got, want)
		}
	}
}

func TestDerive_ipv6AndExtensions(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/info.md", http.NoBody)
	req.Header.Set("X-Traefix-Src-Ip", "2804:14d::1")
	req.Header.Set("X-Traefix-Transport", "proto=tcp,ipv=6,ip6_ext=0-60,syn_len=92")
	req.Header.Set("X-Traefix-Tls-Hello", "psk_modes=0-1,sigalgs_cert=0403-0804,deleg_creds=0403,status_req=1,max_frag=4,heartbeat=1")
	req.Header.Set("X-Traefix-H3", "settings=1:16384;6:65536;7:100;51:1;281:0")

	derived, _ := derive(req, "X-Traefix-", &clientClaim{})
	got := map[string]string{}
	for _, d := range derived {
		got[d.Key] = d.Value
	}

	want := map[string]string{
		"ip.version":             "6",
		"ip.is_ipv6":             "true",
		"ip.kind":                "native",
		"ip.header_len":          "40",
		"ip.payload_len":         "52",
		"ip.next_header":         "0",
		"ip.next_header_name":    "hop_by_hop_options",
		"tls.psk_modes_names":    "psk_ke,psk_dhe_ke",
		"tls.sigalgs_cert_names": "ecdsa_secp256r1_sha256,rsa_pss_rsae_sha256",
		"tls.deleg_creds_names":  "ecdsa_secp256r1_sha256",
		"tls.status_req_name":    "ocsp",
		"tls.max_frag_bytes":     "4096",
		"tls.heartbeat_name":     "peer_allowed_to_send",
		"h3.settings_names":      "QPACK_MAX_TABLE_CAPACITY=16384;MAX_FIELD_SECTION_SIZE=65536;QPACK_BLOCKED_STREAMS=100;H3_DATAGRAM=1;GREASE=0",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}
