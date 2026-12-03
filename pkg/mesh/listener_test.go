package mesh

import (
	"context"
	"net"
	"net/http"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type transientErrorListener struct {
	net.Listener

	failCount atomic.Int32
	accepted  chan struct{}
}

func (l *transientErrorListener) Accept() (net.Conn, error) {
	if l.failCount.Add(-1) >= 0 {
		return nil, syscall.EMFILE
	}

	conn, err := l.Listener.Accept()
	if err == nil {
		select {
		case l.accepted <- struct{}{}:
		default:
		}
	}

	return conn, err
}

func TestListener_retriesTransientTCPAcceptErrors(t *testing.T) {
	raw, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	flaky := &transientErrorListener{
		Listener: raw,
		accepted: make(chan struct{}, 1),
	}
	flaky.failCount.Store(2)

	id, err := NewIdentity(testToken, "srv1", "inst1", nil)
	require.NoError(t, err)

	l := &listener{
		identity:    id,
		linkTimeout: time.Second,
		tcp:         flaky,
		conns:       map[net.Conn]struct{}{},
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		l.serve(ctx, http.NotFoundHandler(), nil)
	}()

	conn, err := net.DialTimeout("tcp", raw.Addr().String(), 2*time.Second)
	require.NoError(t, err)
	_ = conn.Close()

	select {
	case <-flaky.accepted:
	case <-time.After(2 * time.Second):
		t.Fatal("listener stopped accepting after transient Accept errors")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("listener did not stop on context cancellation")
	}

	assert.LessOrEqual(t, flaky.failCount.Load(), int32(0))
}
