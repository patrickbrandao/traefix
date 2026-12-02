package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// infoVersion names the layout of /info.md and /info.json: a test that reads them can tell a change of keys.
const infoVersion = "infopage.info/v1"

// infoParam is one line of /info.md and one key of /info.json: both list the same parameters, so that a test can
// read either.
type infoParam struct {
	Section string
	Key     string
	Value   string
}

type infoBuilder struct {
	section string
	params  []infoParam
}

func (b *infoBuilder) add(key, value string) {
	// A header can't hold a line break, but a query or an environment variable can: one parameter per line.
	value = strings.NewReplacer("\r", `\r`, "\n", `\n`).Replace(value)
	b.params = append(b.params, infoParam{Section: b.section, Key: b.section + "." + key, Value: value})
}

// opt adds the parameter only when it has a value, for the fields that are absent more often than not.
func (b *infoBuilder) opt(key, value string) {
	if value != "" {
		b.add(key, value)
	}
}

// infoParams collects everything infopage knows about the request: the server, the request line, the direct TLS,
// every header, the Traefix headers split into their fields, the score with each rule, and the session.
func infoParams(r *http.Request) []infoParam {
	b := &infoBuilder{}
	sc := computeScore(r.Context(), r, prefix, false, lists)

	b.section = "infopage"
	b.add("version", infoVersion)
	b.add("time", time.Now().UTC().Format(time.RFC3339Nano))

	infoServer(b)
	infoRequest(b, r)
	infoTLS(b, r)
	infoHeaders(b, r)
	infoTraefix(b, r)
	infoClient(b, sc)
	infoDerived(b, r, sc)
	infoManifest(b, r)
	infoScore(b, sc)
	infoRules(b, sc)
	infoSession(b, r)
	infoEnv(b, r)

	return b.params
}

func infoServer(b *infoBuilder) {
	b.section = "server"
	hostname, _ := os.Hostname()
	b.opt("name", name)
	b.add("hostname", hostname)
	b.add("header_prefix", prefix)
	for i, ip := range getIPs() {
		b.add("ip."+strconv.Itoa(i+1), ip)
	}
}

func infoRequest(b *infoBuilder, r *http.Request) {
	b.section = "request"
	b.add("method", r.Method)
	b.add("uri", r.URL.RequestURI())
	b.add("path", r.URL.Path)
	b.add("query", r.URL.RawQuery)
	b.add("host", r.Host)
	b.add("proto", r.Proto)
	b.add("remote_addr", r.RemoteAddr)
	if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		b.add("remote_ip", ap.Addr().Unmap().String())
		b.add("remote_port", strconv.Itoa(int(ap.Port())))
	}
	b.add("content_length", strconv.FormatInt(r.ContentLength, 10))
	b.opt("transfer_encoding", strings.Join(r.TransferEncoding, ","))
	b.add("close", strconv.FormatBool(r.Close))
	b.add("tls", strconv.FormatBool(r.TLS != nil))
	b.add("header_count", strconv.Itoa(len(r.Header)))

	q := r.URL.Query()
	for _, k := range slices.Sorted(maps.Keys(q)) {
		addValues(b, "query."+k, q[k])
	}
	for i, c := range r.Cookies() {
		b.add("cookie."+strconv.Itoa(i+1)+".name", c.Name)
	}
}

// infoTLS is the TLS that infopage terminated itself, with -cert and -key; behind Traefix, the TLS of the visitor is
// in the Traefix headers.
func infoTLS(b *infoBuilder, r *http.Request) {
	if r.TLS == nil {
		return
	}
	b.section = "tls"
	b.add("version", tls.VersionName(r.TLS.Version))
	b.add("cipher", tls.CipherSuiteName(r.TLS.CipherSuite))
	b.opt("curve", r.TLS.CurveID.String())
	b.opt("sni", r.TLS.ServerName)
	b.opt("alpn", r.TLS.NegotiatedProtocol)
	b.add("resumed", strconv.FormatBool(r.TLS.DidResume))
	b.add("ech", strconv.FormatBool(r.TLS.ECHAccepted))
	for i, cert := range r.TLS.PeerCertificates {
		b.add("peer_cert."+strconv.Itoa(i+1)+".subject", cert.Subject.String())
	}
}

func infoHeaders(b *infoBuilder, r *http.Request) {
	b.section = "header"
	for _, k := range slices.Sorted(maps.Keys(r.Header)) {
		addValues(b, k, r.Header[k])
	}

	// Go keeps the headers in a map: the order sent by the client only survives in the Traefix header.
	order := r.Header.Get(prefix + "Header-Order")
	if order == "" {
		return
	}
	b.section = "header_order"
	for i, h := range strings.Split(order, ",") {
		b.add(strconv.Itoa(i+1), h)
	}
}

// infoTraefix splits each Traefix header in the form key=value,... into one parameter per field, besides the raw
// value: the timing, the transport, the TLS and the ClientHello can be checked field by field.
func infoTraefix(b *infoBuilder, r *http.Request) {
	b.section = "traefix"
	canon := http.CanonicalHeaderKey(prefix)
	for _, k := range slices.Sorted(maps.Keys(r.Header)) {
		if !strings.HasPrefix(k, canon) || len(k) == len(canon) {
			continue
		}
		key := strings.ToLower(k[len(canon):])
		v := strings.Join(r.Header[k], ",")
		b.add(key, v)
		fields, ok := kvFields(v)
		if !ok {
			continue
		}
		for _, f := range fields {
			b.add(key+"."+f[0], f[1])
		}
	}
}

// kvFields reads key=value,... in the order sent, and refuses a value where any part has no "=" (the JA3 string,
// the header order).
func kvFields(s string) ([][2]string, bool) {
	var out [][2]string
	for p := range strings.SplitSeq(s, ",") {
		k, v, ok := strings.Cut(p, "=")
		if !ok || k == "" || strings.ContainsAny(k, " ;:") {
			return nil, false
		}
		out = append(out, [2]string{k, v})
	}
	return out, len(out) > 0
}

func infoClient(b *infoBuilder, sc *Score) {
	b.section = "client"
	c := sc.Client
	b.add("engine", c.Engine)
	b.add("browser", c.Browser)
	b.add("version", strconv.Itoa(c.Version))
	b.add("os", c.OS)
	b.add("mobile", strconv.FormatBool(c.Mobile))
	b.add("tool", c.Tool)
	b.add("crawler", c.Crawler)
	b.add("known_tls", c.Known)
}

// infoDerived lists what infopage computes from the Traefix headers, and the TCP/IP evaluation of the page.
func infoDerived(b *infoBuilder, r *http.Request, sc *Score) {
	derived, findings := derive(r, prefix, &sc.Client)
	if len(derived) > 0 {
		b.section = "derived"
		for _, d := range derived {
			b.add(d.Key, d.Value)
		}
	}
	if len(findings) > 0 {
		b.section = "analysis"
		for _, f := range findings {
			b.add(f.ID+".state", f.State)
			b.add(f.ID+".name", f.Name)
			b.add(f.ID+".value", f.Value)
			b.add(f.ID+".text", f.Text)
		}
	}
}

// infoManifest lists every attribute of the layers of the connection with its state, the same lines for every
// request, so that two clients are compared with a diff.
func infoManifest(b *infoBuilder, r *http.Request) {
	b.section = "manifest"
	for _, line := range buildManifest(r, prefix) {
		b.add(line.Key, line.Value)
	}
}

// infoSections keeps the sections named in the section query parameter, separated by commas, and all of them
// without it: /info.md?section=manifest answers only what two clients are compared by.
func infoSections(r *http.Request, params []infoParam) []infoParam {
	want := r.URL.Query().Get("section")
	if want == "" {
		return params
	}
	names := strings.Split(want, ",")
	return slices.DeleteFunc(params, func(p infoParam) bool { return !slices.Contains(names, p.Section) })
}

func infoScore(b *infoBuilder, sc *Score) {
	b.section = "score"
	p := sc.Passive
	b.add("version", sc.Version)
	b.add("role", sc.Role)
	b.add("ip", sc.IP)
	b.add("r", strconv.Itoa(p.R))
	b.add("s", strconv.Itoa(p.S))
	b.add("band", p.Band)
	b.add("coverage", strconv.Itoa(p.Coverage))
	b.add("insufficient", strconv.FormatBool(p.Insufficient))
	for _, f := range slices.Sorted(maps.Keys(p.Families)) {
		b.add("family."+f, strconv.Itoa(p.Families[f]))
	}
	if m := sc.Network; m != nil {
		b.add("network.lists_loaded", strconv.FormatBool(m.Loaded))
		b.add("network.cloud", m.Cloud)
		b.add("network.relay", m.Relay)
		b.opt("network.relay_detail", m.RelayDetail)
		b.add("network.crawlers", strings.Join(m.Crawlers, ","))
		b.opt("network.crawler_label", m.CrawlerLabel)
	}
}

func infoRules(b *infoBuilder, sc *Score) {
	b.section = "rule"
	for _, res := range sc.Results {
		id := res.ID
		b.add(id+".family", res.Family)
		b.add(id+".name", res.Name)
		b.add(id+".state", res.State)
		b.add(id+".points", strconv.Itoa(res.Points))
		b.add(id+".weight", strconv.Itoa(res.Weight))
		b.opt(id+".value", res.Value)
		b.opt(id+".expected", res.Expected)
		b.opt(id+".reason", strings.TrimSpace(res.Reason))
		b.opt(id+".benign", res.Benign)
	}
}

// infoSession lists the earlier requests of the session cookie, which only a page navigation creates.
func infoSession(b *infoBuilder, r *http.Request) {
	reqs := sessions.requests(sessionID(r))
	if len(reqs) == 0 {
		return
	}
	b.section = "session"
	b.add("requests", strconv.Itoa(len(reqs)))
	for _, q := range reqs {
		n := strconv.Itoa(q.N)
		b.add(n+".time", q.Time)
		b.add(n+".method", q.Method)
		b.add(n+".path", q.Path)
		b.add(n+".status", strconv.Itoa(q.Status))
		b.add(n+".proto", q.Proto)
		b.opt(n+".dest", q.Dest)
		b.opt(n+".conn_id", q.ConnID)
		b.opt(n+".accepted", q.Accepted)
		b.opt(n+".req_seq", q.ReqSeq)
		b.opt(n+".transport", q.Transp)
		b.opt(n+".timing", q.Timing)
	}
}

// infoEnv shows the environment of the container only when asked, as / and /api do.
func infoEnv(b *infoBuilder, r *http.Request) {
	if ok, _ := strconv.ParseBool(r.URL.Query().Get("env")); !ok {
		return
	}
	b.section = "env"
	env := os.Environ()
	slices.Sort(env)
	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		b.add(k, v)
	}
}

// addValues gives a repeated header or query parameter one line per value.
func addValues(b *infoBuilder, key string, values []string) {
	if len(values) == 1 {
		b.add(key, values[0])
		return
	}
	for i, v := range values {
		b.add(key+"."+strconv.Itoa(i+1), v)
	}
}

func infoMarkdownHandler(w http.ResponseWriter, r *http.Request) {
	params := infoSections(r, infoParams(r))

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	_, _ = fmt.Fprintln(w, "# Infopage")
	section := ""
	for _, p := range params {
		if p.Section != section {
			section = p.Section
			_, _ = fmt.Fprintf(w, "\n## %s\n\n", section)
		}
		_, _ = fmt.Fprintf(w, "- %s: %s\n", p.Key, p.Value)
	}
}

func infoJSONHandler(w http.ResponseWriter, r *http.Request) {
	params := infoSections(r, infoParams(r))

	out := struct {
		Version  string            `json:"version"`
		Sections []string          `json:"sections"`
		Params   map[string]string `json:"params"`
	}{Version: infoVersion, Params: make(map[string]string, len(params))}
	for _, p := range params {
		if len(out.Sections) == 0 || out.Sections[len(out.Sections)-1] != p.Section {
			out.Sections = append(out.Sections, p.Section)
		}
		out.Params[p.Key] = p.Value
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
