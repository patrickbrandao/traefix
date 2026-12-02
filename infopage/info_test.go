package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// toolCurl is the program parseUA reads from the User-Agent of newInfoRequest.
const toolCurl = "curl"

func newInfoRequest(t *testing.T, target string) *http.Request {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, http.NoBody)
	req.Header.Set("User-Agent", "curl/8.7.1")
	req.Header.Add("Accept-Language", "pt-BR")
	req.Header.Add("Accept-Language", "en")
	req.Header.Set("X-Traefix-Timing", "src=kernel,proto=tcp,tcp_rtt_us=32438")
	req.Header.Set("X-Traefix-Header-Order", "user-agent,accept-language")
	req.Header.Set("X-Traefix-Ja4", "t13d4907h2_0d8feac7bc37_7395dae3b2f3")
	return req
}

func TestInfoJSONHandler(t *testing.T) {
	rw := httptest.NewRecorder()
	infoJSONHandler(rw, newInfoRequest(t, "/info.json?a=1&a=2"))

	var out struct {
		Version  string            `json:"version"`
		Sections []string          `json:"sections"`
		Params   map[string]string `json:"params"`
	}
	if err := json.Unmarshal(rw.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"infopage.version":              infoVersion,
		"request.method":                http.MethodGet,
		"request.path":                  "/info.json",
		"request.query.a.2":             "2",
		"header.User-Agent":             "curl/8.7.1",
		"header.Accept-Language.2":      "en",
		"header_order.2":                "accept-language",
		"traefix.timing":                "src=kernel,proto=tcp,tcp_rtt_us=32438",
		"traefix.timing.tcp_rtt_us":     "32438",
		"derived.rtt.path_us":           "32438",
		"derived.rtt.path_source":       "tcp_rtt_us",
		"analysis.latency.state":        stOK,
		"traefix.ja4":                   "t13d4907h2_0d8feac7bc37_7395dae3b2f3",
		"client.tool":                   toolCurl,
		"score.version":                 scoreVersion,
		"request.tls":                   txtFalse,
		"traefix.header-order":          "user-agent,accept-language",
		"server.header_prefix":          prefix,
		"request.header_count":          "5",
		"request.content_length":        "0",
		"header.X-Traefix-Header-Order": "user-agent,accept-language",
	}
	for k, v := range want {
		if got, ok := out.Params[k]; !ok || got != v {
			t.Errorf("%s: got %q (present %v), want %q", k, got, ok, v)
		}
	}
	if _, ok := out.Params["traefix.ja4.t13d4907h2_0d8feac7bc37_7395dae3b2f3"]; ok {
		t.Error("a value without key=value split into fields")
	}
	if _, ok := out.Params["env.PATH"]; ok {
		t.Error("environment shown without env=true")
	}
	if len(out.Sections) == 0 || out.Sections[0] != "infopage" {
		t.Errorf("sections: %v", out.Sections)
	}
}

func TestInfoMarkdownHandler(t *testing.T) {
	t.Setenv("INFOPAGE_TEST", "a\nb")

	rw := httptest.NewRecorder()
	infoMarkdownHandler(rw, newInfoRequest(t, "/info.md?env=true"))

	if ct := rw.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/markdown") {
		t.Fatalf("content type %q", ct)
	}

	body := rw.Body.String()
	for _, line := range []string{"# Infopage", "## request", "- request.method: GET", "- traefix.timing.proto: tcp", "- env.INFOPAGE_TEST: a\\nb"} {
		if !strings.Contains(body, line+"\n") {
			t.Errorf("missing line %q", line)
		}
	}
	for line := range strings.SplitSeq(strings.TrimSpace(body), "\n") {
		if line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "- ") {
			t.Errorf("line outside the format: %q", line)
		}
	}
}

func TestKVFields(t *testing.T) {
	for in, ok := range map[string]bool{
		"ver=1.3,cipher=TLS_AES_128_GCM_SHA256":     true,
		"user-agent,accept":                         false,
		"3:100;4:10485760;2:0|1048510465|0|m,s,a,p": false,
		"settings=3:100;4:10485760,window_update=1": true,
		"": false,
	} {
		if _, got := kvFields(in); got != ok {
			t.Errorf("%q: got %v, want %v", in, got, ok)
		}
	}
}
