package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func manifestOf(t *testing.T, headers map[string]string) map[string]string {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
	for k, v := range headers {
		req.Header.Set("X-Traefix-"+k, v)
	}

	got := map[string]string{}
	for _, line := range buildManifest(req, "X-Traefix-") {
		if _, dup := got[line.Key]; dup {
			t.Errorf("%s listed twice", line.Key)
		}
		got[line.Key] = line.Value
	}
	return got
}

func checkManifest(t *testing.T, got, want map[string]string) {
	t.Helper()

	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

// Every request gets the same lines, whatever it carries: this is what makes two manifests comparable.
func TestManifest_sameKeys(t *testing.T) {
	empty := manifestOf(t, nil)
	apple := manifestOf(t, map[string]string{
		"Proto":     "h2",
		"Transport": newDerivedRequest(t).Header.Get("X-Traefix-Transport"),
		"Tls-Hello": newDerivedRequest(t).Header.Get("X-Traefix-Tls-Hello"),
	})
	quic := manifestOf(t, map[string]string{
		"Proto":     "h3",
		"Transport": "proto=udp,ipv=6,quic_ver=1,initial_size=1250,dcid_len=8,scid_len=0,initial_pkts=2,udp_len=1258,token_len=0,pn_len=1,pn=1,initial_rsv=0,initial_frames=crypto-padding-ping,ttl=57,ttl_init=64,hops=7,dscp=0,ecn=1",
		"H3":        "settings=1:65536;6:262144;7:100;51:1;64:9,tp=max_idle_timeout:30000-max_udp_payload:1472-initial_scid:0b-grease-0x4752:4b-version_information:12b",
	})

	if len(empty) < 300 {
		t.Errorf("manifest of %d lines", len(empty))
	}
	for _, other := range []map[string]string{apple, quic} {
		if len(other) != len(empty) {
			t.Errorf("manifest of %d lines, want %d", len(other), len(empty))
		}
		for k := range empty {
			if _, ok := other[k]; !ok {
				t.Errorf("%s missing", k)
			}
		}
	}

	// Without the Traefix headers nothing is known, and nothing is ruled out.
	for k, v := range empty {
		if v != manNotCollected {
			t.Errorf("%s = %q without headers", k, v)
		}
	}

	for k, v := range apple {
		state, _, _ := strings.Cut(v, " ")
		switch state {
		case manPresent, manAbsent, manNotCollected, manNotApplicable:
		default:
			t.Errorf("%s = %q", k, v)
		}
		if strings.Contains(v, "  ") || strings.HasSuffix(v, " ") {
			t.Errorf("%s = %q", k, v)
		}
	}
}

func TestManifest_tcp(t *testing.T) {
	req := newDerivedRequest(t)
	got := manifestOf(t, map[string]string{
		"Proto":     "h2",
		"Transport": req.Header.Get("X-Traefix-Transport"),
		"Tls":       req.Header.Get("X-Traefix-Tls"),
		"Tls-Hello": req.Header.Get("X-Traefix-Tls-Hello") + ",records=1,ext_lens=9-38-14-2-10-24-14",
		"H2-Detail": "settings=3:100;4:10485760;2:0,window_update=1048510465,priority=0,first_headers_flags=0x5,pseudo=m-s-a-p,frames=settings:18-window_update:4-headers:35,first_stream=1",
	})

	checkManifest(t, got, map[string]string{
		"ip4.version":                               "present 4",
		"ip4.ihl":                                   "present 5",
		"ip4.identification":                        "present zero",
		"ip4.flag_reserved":                         manAbsent,
		"ip4.flag_df":                               manPresent,
		"ip4.flag_mf":                               manAbsent,
		"ip4.ttl_initial":                           "present 64",
		"ip4.options":                               manAbsent,
		"ip4.option.148_rtralt_router_alert":        manAbsent,
		"ip6.version":                               manNotApplicable,
		"ip6.extension.000_hop_by_hop_options":      manNotApplicable,
		"tcp.data_offset":                           "present 11",
		"tcp.reserved_bit_4":                        manAbsent,
		"tcp.flag_ae":                               manAbsent,
		"tcp.flag_cwr":                              manPresent,
		"tcp.flag_ece":                              manPresent,
		"tcp.flag_syn":                              manPresent,
		"tcp.flag_ack":                              manAbsent,
		"tcp.window":                                "present 65535",
		"tcp.sequence_number":                       "present nonzero",
		"tcp.acknowledgment_number":                 "present zero",
		"tcp.urgent_pointer":                        "present zero",
		"tcp.payload":                               manAbsent,
		"tcp.options_order":                         "present 2-1-3-1-1-8-4-0",
		"tcp.options_padding":                       "present 1 bytes after eol",
		"tcp.option.000_eol":                        manPresent,
		"tcp.option.001_nop":                        "present x3",
		"tcp.option.002_mss":                        "present 1412",
		"tcp.option.003_window_scale":               "present 6",
		"tcp.option.004_sack_permitted":             manPresent,
		"tcp.option.008_timestamps":                 "present tsval=nonzero tsecr=zero",
		"tcp.option.030_mptcp":                      manAbsent,
		"tcp.option.034_fast_open":                  manAbsent,
		"tcp.option.unregistered":                   manAbsent,
		"udp.length":                                manNotApplicable,
		"udp.checksum":                              manNotApplicable,
		"quic.version":                              manNotApplicable,
		"tls.negotiated.version":                    "present 1.3",
		"tls.negotiated.group":                      "present X25519",
		"tls.record.version":                        "present 0301",
		"tls.record.count":                          "present 1",
		"tls.hello.legacy_version":                  "present 0303",
		"tls.hello.session_id":                      "present 32 bytes",
		"tls.hello.trailing_bytes":                  manAbsent,
		"tls.ciphers.count":                         "present 49",
		"tls.ciphers.empty_renegotiation_info_scsv": manPresent,
		"tls.ciphers.fallback_scsv":                 manAbsent,
		"tls.grease.ciphers":                        manAbsent,
		"tls.extensions.count":                      "present 7",
		"tls.extensions.sorted":                     "present 0000-000a-000b-000d-0010-002b-0033",
		// The length of the server name follows the site, not the client.
		"tls.extension.00000_server_name":            manPresent,
		"tls.extension.00010_supported_groups":       "present len=10 groups=001d-0017-0018-0019",
		"tls.extension.00051_key_share":              "present len=38 key_shares=001d key_share_lens=32",
		"tls.extension.00021_padding":                manAbsent,
		"tls.extension.65037_encrypted_client_hello": manAbsent,
		"tls.extension.17613_application_settings":   manAbsent,
		"tls.extension.unregistered":                 manAbsent,
		"http2.settings_order":                       "present 3-4-2",
		"http2.setting.01_header_table_size":         manAbsent,
		"http2.setting.03_max_concurrent_streams":    "present 100",
		"http2.headers_priority":                     manAbsent,
		"http2.frames_order":                         "present settings-window_update-headers",
		"http3.settings_order":                       manNotApplicable,
	})
}

func TestManifest_quicIPv6(t *testing.T) {
	got := manifestOf(t, map[string]string{
		"Proto":     "h3",
		"Transport": "proto=udp,ipv=6,quic_ver=1,initial_size=1250,dcid_len=8,scid_len=0,initial_pkts=2,udp_len=1258,token_len=0,pn_len=1,pn=1,initial_rsv=0,initial_frames=crypto-padding-ping,ttl=57,ttl_init=64,hops=7,dscp=0,ecn=1,flow_label=0xabcde,ip6_ext=0-60,ip6_ext_hex=3c000104000000001100010400000000",
		"Tls-Hello": "legacy_ver=0303,session_id_len=0,comp=0,ciphers=1301-1302,exts=0039-fe0d-4a4a-0033,ext_lens=80-250-0-38,key_shares=001d,ech_ext=1,ech=outer-0001-0001-77-32-208",
		"H3":        "settings=1:65536;6:262144;7:100;51:1;64:9,tp=max_idle_timeout:30000-max_udp_payload:1472-initial_scid:0b-grease-0x4752:4b-0x7777:1b-version_information:12b",
	})

	checkManifest(t, got, map[string]string{
		"ip4.version":           manNotApplicable,
		"ip6.version":           "present 6",
		"ip6.ecn":               "present 1",
		"ip6.hop_limit_initial": "present 64",
		// The control messages of the UDP socket, on Linux.
		"ip6.flow_label":                        "present nonzero",
		"ip6.extension_headers":                 "present 0-60",
		"ip6.extension.000_hop_by_hop_options":  manPresent,
		"ip6.extension.060_destination_options": manPresent,
		"ip6.extension.043_routing":             manAbsent,
		// The kernel has no control message for the other extension headers.
		"ip6.extension.044_fragment": manNotCollected,
		"ip6.extension.050_esp":      manNotCollected,
		"ip4.options":                manNotApplicable,
		"tcp.flag_syn":               manNotApplicable,
		"tcp.option.002_mss":         manNotApplicable,
		"udp.length":                 "present 1258",
		"udp.checksum":               manNotCollected,
		"udp.options_rfc9868":        manNotCollected,
		"quic.version":               "present 1",
		"quic.token":                 manAbsent,
		"quic.packet_number_length":  "present 1",
		"quic.reserved_bits":         "present 0",
		"quic.initial_frames":        "present crypto-padding-ping",
		"quic.transport_parameters_order": "present max_idle_timeout-max_udp_payload_size-" +
			"initial_source_connection_id-grease-0x4752-0x7777-version_information",
		"quic.transport_parameter.max_idle_timeout":             "present 30000",
		"quic.transport_parameter.max_udp_payload_size":         "present 1472",
		"quic.transport_parameter.initial_source_connection_id": "present 0b",
		"quic.transport_parameter.google_version":               "present 4b",
		"quic.transport_parameter.version_information":          "present 12b",
		"quic.transport_parameter.initial_max_data":             manAbsent,
		"quic.transport_parameter.grease":                       "present x1",
		"quic.transport_parameter.unregistered":                 "present 0x7777",
		"tls.record.version":                                    manNotApplicable,
		"tls.hello.session_id":                                  manAbsent,
		"tls.extension.00057_quic_transport_parameters":         "present len=80",
		// The configuration identifier is random without a configuration of the server.
		"tls.extension.65037_encrypted_client_hello": "present ech=outer-0001-0001-32-208",
		"tls.grease.exts":                           manAbsent,
		"tls.extension.unregistered":                "present 4a4a",
		"http2.settings_order":                      manNotApplicable,
		"http3.settings_order":                      "present 1-6-7-51-64",
		"http3.setting.01_qpack_max_table_capacity": "present 65536",
		"http3.setting.51_h3_datagram":              "present 1",
		"http3.setting.08_enable_connect_protocol":  manAbsent,
		"http3.setting.grease":                      "present x1",
		"http3.setting.unregistered":                manAbsent,
	})
}

// What the UDP socket tells of the IP header depends on the system of the Traefix server.
func TestManifest_quicIPHeader(t *testing.T) {
	const initial = "proto=udp,ipv=%s,quic_ver=1,initial_size=1250,ttl=57,ttl_init=64,hops=7,dscp=0,ecn=1"

	// A usual IPv6 client on Linux: a flow label, no extension header.
	checkManifest(t, manifestOf(t, map[string]string{
		"Proto":     "h3",
		"Transport": fmt.Sprintf(initial, "6") + ",flow_label=0x0,ip6_ext=none",
	}), map[string]string{
		"ip6.flow_label":                        "present zero",
		"ip6.extension_headers":                 manAbsent,
		"ip6.extension.000_hop_by_hop_options":  manAbsent,
		"ip6.extension.043_routing":             manAbsent,
		"ip6.extension.060_destination_options": manAbsent,
		"ip6.extension.044_fragment":            manNotCollected,
		"ip6.extension.051_authentication":      manNotCollected,
	})

	// IPv6 on macOS, or a Traefix that does not report these fields.
	checkManifest(t, manifestOf(t, map[string]string{
		"Proto":     "h3",
		"Transport": fmt.Sprintf(initial, "6"),
	}), map[string]string{
		"ip6.flow_label":                       manNotCollected,
		"ip6.extension_headers":                manNotCollected,
		"ip6.extension.000_hop_by_hop_options": manNotCollected,
	})

	// IPv4 on Linux, without options then with a router alert.
	checkManifest(t, manifestOf(t, map[string]string{
		"Proto":     "h3",
		"Transport": fmt.Sprintf(initial, "4") + ",ipopt=0",
	}), map[string]string{
		"ip4.ihl":                            "present 5",
		"ip4.options":                        manAbsent,
		"ip4.option.148_rtralt_router_alert": manAbsent,
		"ip4.option.unregistered":            manAbsent,
		"ip4.identification":                 manNotCollected,
		"ip4.flag_df":                        manNotCollected,
		"ip6.flow_label":                     manNotApplicable,
		"ip6.extension.043_routing":          manNotApplicable,
	})
	checkManifest(t, manifestOf(t, map[string]string{
		"Proto":     "h3",
		"Transport": fmt.Sprintf(initial, "4") + ",ipopt=4,ip_opts_hex=94040000",
	}), map[string]string{
		"ip4.ihl":                            "present 6",
		"ip4.options":                        "present 4 bytes",
		"ip4.option.148_rtralt_router_alert": manPresent,
		"ip4.option.007_rr_record_route":     manAbsent,
	})

	// IPv4 on macOS.
	checkManifest(t, manifestOf(t, map[string]string{
		"Proto":     "h3",
		"Transport": fmt.Sprintf(initial, "4"),
	}), map[string]string{
		"ip4.ihl":                            manNotCollected,
		"ip4.options":                        manNotCollected,
		"ip4.option.148_rtralt_router_alert": manNotCollected,
	})
}

func TestManifest_options(t *testing.T) {
	got := manifestOf(t, map[string]string{
		"Transport": "proto=tcp,ipv=4,ipopt=4,ip_frag=0xa000,ip_opts_hex=94040000,syn_hdr_len=56,syn_flags=0x902," +
			"syn_payload=10,syn_urg=7,syn_opts_hex=020405b4220a0102030405060708fd04f9890101630400001e0c0081aabbccddeeff0011",
	})

	checkManifest(t, got, map[string]string{
		"ip4.ihl":                            "present 6",
		"ip4.flag_reserved":                  manPresent,
		"ip4.flag_df":                        manAbsent,
		"ip4.flag_mf":                        manPresent,
		"ip4.options":                        "present 4 bytes",
		"ip4.option.148_rtralt_router_alert": manPresent,
		"ip4.option.007_rr_record_route":     manAbsent,
		"tcp.reserved_bit_4":                 manPresent,
		"tcp.flag_ae":                        manPresent,
		"tcp.urgent_pointer":                 "present nonzero",
		"tcp.payload":                        "present 10 bytes",
		"tcp.option.034_fast_open":           "present cookie=8 bytes",
		"tcp.option.253_experiment_1":        "present exid=0xf989 len=4",
		"tcp.option.030_mptcp":               "present subtype=0 len=12",
		"tcp.option.unregistered":            "present 99",
		"tcp.options_order":                  "present 2-34-253-1-1-99-30",
	})

	// A list of options that does not fit the header is not read.
	cut := manifestOf(t, map[string]string{"Transport": "proto=tcp,ipv=4,syn_hdr_len=44,syn_flags=0x2,syn_opts_hex=0204"})
	checkManifest(t, cut, map[string]string{
		"tcp.flag_syn":       manPresent,
		"tcp.options":        manNotCollected,
		"tcp.option.002_mss": manNotCollected,
	})
}

func TestInfoSections(t *testing.T) {
	rw := httptest.NewRecorder()
	infoMarkdownHandler(rw, newInfoRequest(t, "/info.md?section=manifest,derived"))

	body := rw.Body.String()
	if !strings.Contains(body, "## manifest") || !strings.Contains(body, "## derived") {
		t.Error("section missing")
	}
	if strings.Contains(body, "## header") || strings.Contains(body, "## score") {
		t.Error("section not filtered")
	}
	if !strings.Contains(body, "- manifest.tcp.option.008_timestamps: not_collected\n") {
		t.Error("manifest line missing")
	}
}
