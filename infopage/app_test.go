package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestInfopageWaitHonorsContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/?wait=10s", http.NoBody)
	rec := httptest.NewRecorder()

	done := make(chan struct{})
	start := time.Now()
	go func() {
		defer close(done)
		infopageHandler(rec, req)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("infopageHandler did not return after context cancellation")
	}

	if time.Since(start) >= time.Second {
		t.Fatalf("infopageHandler waited too long: %v", time.Since(start))
	}
}

func TestDataHandlerSizeLimit(t *testing.T) {
	testCases := []struct {
		query  string
		status int
		length int
	}{
		{query: "size=10&unit=kb", status: http.StatusOK, length: 10 * int(KB)},
		{query: "size=101&unit=mb", status: http.StatusBadRequest},
		{query: "size=999&unit=tb", status: http.StatusBadRequest},
		{query: "size=9223372036854775807&unit=kb", status: http.StatusBadRequest},
	}

	for _, tc := range testCases {
		t.Run(tc.query, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/data?"+tc.query, http.NoBody)
			rec := httptest.NewRecorder()
			dataHandler(rec, req)

			if rec.Code != tc.status {
				t.Fatalf("got status %d, want %d", rec.Code, tc.status)
			}
			if tc.status == http.StatusOK && rec.Body.Len() != tc.length {
				t.Fatalf("got body length %d, want %d", rec.Body.Len(), tc.length)
			}
		})
	}
}

func TestEchoHandlerReadLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(echoHandler))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	defer func() { _ = conn.Close() }()

	oversized := bytes.Repeat([]byte("a"), maxEchoMessageBytes+1024)
	if writeErr := conn.WriteMessage(websocket.TextMessage, oversized); writeErr != nil {
		// Server may already close while reading the oversized frame.
		return
	}

	if _, _, readErr := conn.ReadMessage(); readErr == nil {
		t.Fatal("expected error after sending oversized websocket message")
	}
}

func TestEchoHandlerConnectionLimitAndIdleTimeout(t *testing.T) {
	slots := make(chan struct{}, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveEcho(w, r, slots, 100*time.Millisecond, time.Second)
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	c1, r1, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial 1 failed: %v", err)
	}
	defer func() { _ = r1.Body.Close(); _ = c1.Close() }()

	c2, r2, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial 2 failed: %v", err)
	}
	defer func() { _ = r2.Body.Close(); _ = c2.Close() }()

	// Third concurrent connection must be rejected with 503.
	c3, r3, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err == nil {
		_ = c3.Close()
		t.Fatal("expected 3rd websocket connection to fail")
	}
	if r3 == nil || r3.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("got status %v, want 503", r3)
	}
	_ = r3.Body.Close()

	// Idle connection must be closed by echoReadTimeout and release its slot.
	if _, _, readErr := c1.ReadMessage(); readErr == nil {
		t.Fatal("expected idle connection to close after read timeout")
	}

	c4, r4, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("expected slot to be released after idle timeout: %v", err)
	}
	_ = r4.Body.Close()
	_ = c4.Close()
}

func TestHealthHandlerStatusCodeValidation(t *testing.T) {
	t.Cleanup(func() {
		mutexHealthState.Lock()
		currentHealthState.StatusCode = http.StatusOK
		mutexHealthState.Unlock()
	})

	for _, body := range []string{"-1", "0", "99", "600", "1000"} {
		t.Run("invalid_"+body, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/health", strings.NewReader(body))
			rec := httptest.NewRecorder()
			healthHandler(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("POST /health (%s): got %d, want 400", body, rec.Code)
			}

			getReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", http.NoBody)
			getRec := httptest.NewRecorder()
			healthHandler(getRec, getReq)
			if getRec.Code != http.StatusOK {
				t.Fatalf("GET /health after invalid POST (%s): got %d, want 200", body, getRec.Code)
			}
		})
	}

	t.Run("oversized_body", func(t *testing.T) {
		body := strings.Repeat(" ", maxHealthBodyBytes+1) + "503"
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/health", strings.NewReader(body))
		rec := httptest.NewRecorder()
		healthHandler(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("POST /health (oversized): got %d, want 400", rec.Code)
		}

		getReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", http.NoBody)
		getRec := httptest.NewRecorder()
		healthHandler(getRec, getReq)
		if getRec.Code != http.StatusOK {
			t.Fatalf("GET /health after oversized POST: got %d, want 200", getRec.Code)
		}
	})
}
