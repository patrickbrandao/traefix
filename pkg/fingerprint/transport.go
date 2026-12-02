package fingerprint

import (
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"github.com/quic-go/quic-go"
)

// tcpLive is what the kernel knows of a TCP connection when a request arrives (TCP_INFO and TCP_CONGESTION).
type tcpLive struct {
	sndMSS, rcvMSS, advMSS, pmtu uint32
	// rtt, rttVar and minRTT are in microseconds.
	rtt, rttVar, minRTT  uint32
	cwnd, retrans, lost  uint32
	sndWScale, rcvWScale int
	timestamps, sack     bool
	ecn, wscale          bool
	// sndWnd is the window the client advertises now, scaled; -1 when the kernel does not tell it.
	sndWnd int64
	cc     string
}

// transportWriter writes the key=value pairs of the transport header.
type transportWriter struct {
	b []byte
}

func (w *transportWriter) key(k string) {
	if len(w.b) > 0 {
		w.b = append(w.b, ',')
	}
	w.b = append(w.b, k...)
	w.b = append(w.b, '=')
}

func (w *transportWriter) str(k, v string) {
	if v == "" {
		return
	}
	w.key(k)
	w.b = append(w.b, v...)
}

func (w *transportWriter) int(k string, v int64) {
	w.key(k)
	w.b = strconv.AppendInt(w.b, v, 10)
}

func (w *transportWriter) hex(k string, v uint64) {
	w.key(k)
	w.b = append(w.b, '0', 'x')
	w.b = strconv.AppendUint(w.b, v, 16)
}

func (w *transportWriter) bool(k string, v bool) {
	w.key(k)
	if v {
		w.b = append(w.b, '1')
	} else {
		w.b = append(w.b, '0')
	}
}

// initialTTL returns the usual initial TTL closest above ttl, as p0f guesses it.
func initialTTL(ttl int) int {
	for _, initial := range []int{32, 64, 128, 255} {
		if ttl <= initial {
			return initial
		}
	}
	return 255
}

// transportHeader returns the value of the transport header for a request of the connection: the IP and TCP
// headers of the saved SYN, what the kernel knows of the TCP connection now, or what the QUIC handshake and the
// QUIC library tell, then the age of the connection and the rank of the request.
func transportHeader(info *connInfo, now time.Time, seq int64) string {
	w := transportWriter{b: make([]byte, 0, 1024)}

	switch {
	case info.quic != nil:
		writeQUICTransport(&w, info)
	case info.synView != nil || info.tcpConn != nil:
		writeTCPTransport(&w, info)
	default:
		return ""
	}

	w.str("accepted", info.accepted.UTC().Format(time.RFC3339Nano))
	w.int("conn_age_us", now.Sub(info.accepted).Microseconds())
	w.int("req_seq", seq)

	return string(w.b)
}

func writeTCPTransport(w *transportWriter, info *connInfo) {
	w.str("proto", "tcp")

	if syn := info.synView; syn != nil {
		w.int("ipv", int64(syn.IPVersion))
		w.int("ttl", int64(syn.TTL))
		initial := initialTTL(syn.TTL)
		w.int("ttl_init", int64(initial))
		w.int("hops", int64(initial-syn.TTL))
		w.int("dscp", int64(syn.TrafficClass>>2))
		w.int("ecn", int64(syn.TrafficClass&0x3))
		if syn.IPVersion == 4 {
			w.bool("df", syn.DF)
			w.hex("ipid", uint64(syn.IPID))
			w.int("ipopt", int64(syn.IPOptionsLen))
			w.hex("ip_frag", uint64(syn.FragWord))
			w.hex("ip_csum", uint64(syn.IPChecksum))
			w.str("ip_opts_hex", hex.EncodeToString(syn.IPOptions))
		} else {
			w.hex("flow_label", uint64(syn.FlowLabel))
			writeIPv6Extensions(w, syn.IPv6Extensions, syn.IPv6ExtensionsRaw)
		}
		w.int("syn_len", int64(syn.Length))
		w.int("syn_win", int64(syn.Window))
		if syn.MSS >= 0 {
			w.int("syn_mss", int64(syn.MSS))
			overhead := 40
			if syn.IPVersion == 6 {
				overhead = 60
			}
			w.int("mtu_est", int64(syn.MSS+overhead))
		}
		if syn.WScale >= 0 {
			w.int("syn_wscale", int64(syn.WScale))
		}
		w.bool("syn_sack", syn.SACK)
		w.bool("syn_ts", syn.Timestamps)
		w.bool("syn_ecn", syn.ECN)
		w.bool("syn_tfo", syn.FastOpen)
		w.str("syn_opts", syn.Options)
		w.hex("syn_flags", uint64(syn.Flags))
		w.int("syn_seq", int64(syn.Seq))
		w.int("syn_ack", int64(syn.Ack))
		w.int("syn_urg", int64(syn.Urgent))
		w.hex("syn_csum", uint64(syn.Checksum))
		w.int("syn_hdr_len", int64(syn.HeaderLen))
		w.int("syn_payload", int64(syn.PayloadLen))
		if syn.Timestamps {
			w.int("syn_tsval", int64(syn.TSVal))
			w.int("syn_tsecr", int64(syn.TSEcr))
		}
		w.str("syn_opts_hex", hex.EncodeToString(syn.RawOptions))
	} else if a := info.src.Addr(); a.IsValid() {
		if a.Unmap().Is4() {
			w.int("ipv", 4)
		} else {
			w.int("ipv", 6)
		}
	}

	if info.tcpConn != nil {
		if live, err := readTCPLive(info.tcpConn); err == nil {
			w.int("mss_snd", int64(live.sndMSS))
			w.int("mss_rcv", int64(live.rcvMSS))
			w.int("mss_adv", int64(live.advMSS))
			w.int("pmtu", int64(live.pmtu))
			if live.sndWScale >= 0 {
				w.int("wscale_snd", int64(live.sndWScale))
				w.int("wscale_rcv", int64(live.rcvWScale))
			}
			w.bool("opt_ts", live.timestamps)
			w.bool("opt_sack", live.sack)
			w.bool("opt_ecn", live.ecn)
			w.bool("opt_wscale", live.wscale)
			if live.sndWnd >= 0 {
				w.int("wnd_snd", live.sndWnd)
			}
			if info.rtt > 0 {
				w.int("rtt_syn_us", info.rtt.Microseconds())
			}
			w.int("rtt_us", int64(live.rtt))
			w.int("rttvar_us", int64(live.rttVar))
			w.int("rtt_min_us", int64(live.minRTT))
			w.int("cwnd", int64(live.cwnd))
			w.int("retrans", int64(live.retrans))
			w.int("lost", int64(live.lost))
			w.str("cc", live.cc)
		}
	}
}

// maxExtensionsHex bounds the bytes of the IPv6 extension headers written in hexadecimal.
const maxExtensionsHex = 64

// writeIPv6Extensions writes the types of the IPv6 extension headers of a packet in order, none when it has no
// extension header, which is what the common systems send, then their bytes.
func writeIPv6Extensions(w *transportWriter, types []uint8, raw []byte) {
	if len(types) == 0 {
		w.str("ip6_ext", "none")
		return
	}
	w.key("ip6_ext")
	for i, t := range types {
		if i > 0 {
			w.b = append(w.b, '-')
		}
		w.b = strconv.AppendUint(w.b, uint64(t), 10)
	}
	if len(raw) <= maxExtensionsHex {
		w.str("ip6_ext_hex", hex.EncodeToString(raw))
	}
}

// quicIPv6Extensions returns the types and the bytes of the IPv6 extension headers that the QUIC library reports
// for the first datagram: hop-by-hop options, destination options and routing, the ones the kernel hands over.
func quicIPv6Extensions(headers []quic.IPv6ExtensionHeader) ([]uint8, []byte) {
	var (
		types []uint8
		raw   []byte
	)
	for _, h := range headers {
		types = append(types, h.Type)
		raw = append(raw, h.Data...)
	}
	return types, raw
}

func writeQUICTransport(w *transportWriter, info *connInfo) {
	w.str("proto", "udp")
	if a := info.src.Addr(); a.Is4() {
		w.int("ipv", 4)
	} else {
		w.int("ipv", 6)
	}

	writeQUICInitial(w, info.quicInitial)

	writeQUICIPHeader(w, info.quicIP)

	stats := info.quic.ConnectionStats()
	w.int("rtt_us", stats.SmoothedRTT.Microseconds())
	w.int("rttvar_us", stats.MeanDeviation.Microseconds())
	w.int("rtt_min_us", stats.MinRTT.Microseconds())
	w.int("cwnd", int64(stats.CongestionWindow))
	w.int("lost", int64(stats.PacketsLost))
}

// writeQUICIPHeader writes what the QUIC library reports of the IP header of the first Initial datagram, with the
// keys of TCP. Each field is there when the kernel hands it over with the datagram.
func writeQUICIPHeader(w *transportWriter, ip quic.IPHeaderInfo) {
	if ip.HasTTL {
		ttl := int(ip.TTL)
		w.int("ttl", int64(ttl))
		initial := initialTTL(ttl)
		w.int("ttl_init", int64(initial))
		w.int("hops", int64(initial-ttl))
	}
	if ip.HasTOS {
		w.int("dscp", int64(ip.TOS>>2))
		w.int("ecn", int64(ip.TOS&0x3))
	}
	if ip.HasOptions {
		w.int("ipopt", int64(len(ip.Options)))
		w.str("ip_opts_hex", hex.EncodeToString(ip.Options))
	}
	if ip.HasFlowLabel {
		w.hex("flow_label", uint64(ip.FlowLabel))
	}
	if ip.HasExtensionHeaders {
		types, raw := quicIPv6Extensions(ip.ExtensionHeaders)
		writeIPv6Extensions(w, types, raw)
	}
}

// writeQUICInitial writes what the first Initial datagram of the client tells: the fields of its long header, and,
// once decrypted, the packet number and the kinds of the frames of its first packet.
func writeQUICInitial(w *transportWriter, in quicInitialInfo) {
	if in.version != 0 {
		switch in.version {
		case quicVersion1:
			w.str("quic_ver", "1")
		case quicVersion2:
			w.str("quic_ver", "2")
		}
		w.int("initial_size", int64(in.size))
		w.int("dcid_len", int64(in.dcidLen))
		w.int("scid_len", int64(in.scidLen))
		w.int("initial_pkts", int64(in.packets))
		w.int("udp_len", int64(in.size+8))
		w.int("token_len", int64(in.tokenLen))
		if in.decrypted {
			w.int("pn_len", int64(in.pnLen))
			w.int("pn", int64(in.pn))
			w.int("initial_rsv", int64(in.reserved))
			w.str("initial_frames", strings.Join(in.frames, "-"))
		}
	}
}
