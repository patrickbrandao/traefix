package fingerprint

import (
	"strings"
	"time"

	"github.com/quic-go/quic-go"
)

// Schema identifies the format of the exported batches, documented with the entry point fingerprint option.
const Schema = "traefix.fingerprint/v1"

const (
	recordConnection = "connection"
	recordRequest    = "request"

	// maxRecordPath bounds the exported request path.
	maxRecordPath = 256
)

type addrRecord struct {
	IP   string `json:"ip"`
	Port uint16 `json:"port"`
}

type tlsRecord struct {
	SNI                  string   `json:"sni,omitempty"`
	ALPNOffered          []string `json:"alpnOffered,omitempty"`
	ALPN                 string   `json:"alpn,omitempty"`
	Version              string   `json:"version,omitempty"`
	Cipher               string   `json:"cipher,omitempty"`
	JA3                  string   `json:"ja3,omitempty"`
	JA3String            string   `json:"ja3String,omitempty"`
	JA3N                 string   `json:"ja3n,omitempty"`
	JA3NString           string   `json:"ja3nString,omitempty"`
	JA4                  string   `json:"ja4,omitempty"`
	JA4R                 string   `json:"ja4r,omitempty"`
	JA4O                 string   `json:"ja4o,omitempty"`
	ClientHello          []byte   `json:"clientHello,omitempty"`
	ClientHelloTruncated bool     `json:"clientHelloTruncated,omitempty"`
	// QUICTransportParameters are the identifiers of the QUIC transport parameters, in the client order.
	QUICTransportParameters []uint64 `json:"quicTransportParameters,omitempty"`
}

type tcpRecord struct {
	JA4T      string `json:"ja4t,omitempty"`
	P0F       string `json:"p0f,omitempty"`
	TTL       int    `json:"ttl"`
	RTTMicros int64  `json:"rttMicros,omitempty"`
	SYN       []byte `json:"syn,omitempty"`
}

// udpRecord is the IP header of the first QUIC Initial.
type udpRecord struct {
	TTL  *int `json:"ttl,omitempty"`
	DSCP *int `json:"dscp,omitempty"`
	ECN  *int `json:"ecn,omitempty"`
	// FlowLabel is the IPv6 flow label, when the kernel reports it.
	FlowLabel *int `json:"flowLabel,omitempty"`
	// IPv6Extensions are the types of the IPv6 extension headers in order, and IPv6ExtensionsRaw their bytes.
	IPv6Extensions    []int  `json:"ipv6Extensions,omitempty"`
	IPv6ExtensionsRaw []byte `json:"ipv6ExtensionsRaw,omitempty"`
	// IPOptions are the bytes of the IPv4 options.
	IPOptions []byte `json:"ipOptions,omitempty"`
}

func newUDPRecord(h quic.IPHeaderInfo) *udpRecord {
	rec := &udpRecord{}
	if h.HasTTL {
		rec.TTL = new(int(h.TTL))
	}
	if h.HasTOS {
		rec.DSCP = new(int(h.TOS >> 2))
		rec.ECN = new(int(h.TOS & 0x3))
	}
	if h.HasFlowLabel {
		rec.FlowLabel = new(int(h.FlowLabel))
	}
	if h.HasExtensionHeaders {
		types, raw := quicIPv6Extensions(h.ExtensionHeaders)
		for _, t := range types {
			rec.IPv6Extensions = append(rec.IPv6Extensions, int(t))
		}
		rec.IPv6ExtensionsRaw = raw
	}
	if h.HasOptions {
		rec.IPOptions = h.Options
	}
	return rec
}

type http3Record struct {
	Settings string `json:"settings,omitempty"`
}

type http2Record struct {
	Akamai          string `json:"akamai,omitempty"`
	HeadersPriority string `json:"headersPriority,omitempty"`
	Prefix          []byte `json:"prefix,omitempty"`
	PrefixTruncated bool   `json:"prefixTruncated,omitempty"`
}

type connectionRecord struct {
	Type       string        `json:"type"`
	ConnID     string        `json:"connId"`
	Time       time.Time     `json:"time"`
	EntryPoint string        `json:"entryPoint"`
	Src        addrRecord    `json:"src"`
	Dst        addrRecord    `json:"dst"`
	Proto      string        `json:"proto,omitempty"`
	TLS        *tlsRecord    `json:"tls,omitempty"`
	HTTP2      *http2Record  `json:"http2,omitempty"`
	HTTP3      *http3Record  `json:"http3,omitempty"`
	TCP        *tcpRecord    `json:"tcp,omitempty"`
	UDP        *udpRecord    `json:"udp,omitempty"`
	Timing     *timingRecord `json:"timing,omitempty"`
}

func (r *connectionRecord) size() int {
	n := 256
	if r.TLS != nil {
		n += 320 + 2*len(r.TLS.JA3String) + len(r.TLS.JA4R) + 4*len(r.TLS.ClientHello)/3
	}
	if r.HTTP2 != nil {
		n += 64 + 4*len(r.HTTP2.Prefix)/3
	}
	if r.TCP != nil {
		n += 160 + 4*len(r.TCP.SYN)/3
	}
	if r.UDP != nil {
		n += 96 + 4*len(r.UDP.IPv6Extensions) + 4*(len(r.UDP.IPv6ExtensionsRaw)+len(r.UDP.IPOptions))/3
	}
	return n
}

type requestRecord struct {
	Type             string    `json:"type"`
	ConnID           string    `json:"connId,omitempty"`
	Start            time.Time `json:"start"`
	End              time.Time `json:"end"`
	EntryPoint       string    `json:"entryPoint"`
	Proto            string    `json:"proto"`
	Method           string    `json:"method"`
	Authority        string    `json:"authority,omitempty"`
	Path             string    `json:"path"`
	HTTPVersion      string    `json:"httpVersion"`
	FieldNames       []string  `json:"fieldNames,omitempty"`
	Fields           []Field   `json:"fields,omitempty"`
	CookieNames      []string  `json:"cookieNames,omitempty"`
	JA4H             string    `json:"ja4h,omitempty"`
	HeadersTruncated bool      `json:"headersTruncated,omitempty"`
	Status           int       `json:"status"`
	Router           string    `json:"router,omitempty"`
	Service          string    `json:"service,omitempty"`
}

func (r *requestRecord) size() int {
	n := 320 + len(r.Authority) + len(r.Path) + len(r.Router) + len(r.Service)
	for _, name := range r.FieldNames {
		n += len(name) + 3
	}
	for _, f := range r.Fields {
		n += len(f.Name) + len(f.Value) + 24
	}
	for _, name := range r.CookieNames {
		n += len(name) + 3
	}
	return n
}

func recordPath(path string) string {
	if len(path) > maxRecordPath {
		return path[:maxRecordPath]
	}
	return path
}

// cookieNames returns the names of the cookies in the received order, without their values.
func cookieNames(cookies []string) []string {
	var names []string
	for _, cookie := range cookies {
		for crumb := range strings.SplitSeq(cookie, ";") {
			name, _, _ := strings.Cut(strings.TrimSpace(crumb), "=")
			if name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}
