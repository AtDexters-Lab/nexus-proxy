package hub

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/AtDexters-Lab/nexus-proxy/internal/config"
)

// TestRunAppliesHeaderLimits checks the limits on the server that Run starts.
func TestRunAppliesHeaderLimits(t *testing.T) {
	certs := httptest.NewTLSServer(http.NotFoundHandler()) // lends its certificate and a client that trusts it
	defer certs.Close()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())

	h := New(&config.Config{BackendListenAddress: addr}, certs.TLS.Clone(), jsonClaimsValidator{}, &http.Client{})
	h.Run()
	defer h.Stop()
	require.Equal(t, hubReadHeaderTimeout, h.backendServer.ReadHeaderTimeout)

	status := func(headerBytes int) (int, error) {
		req, err := http.NewRequest(http.MethodGet, "https://"+addr+"/connect", nil)
		require.NoError(t, err)
		req.Header.Set("X-Fill", strings.Repeat("a", headerBytes))
		resp, err := certs.Client().Do(req)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()
		return resp.StatusCode, nil
	}

	// An ordinary request reaches the handler, which wants a WebSocket.
	require.Eventually(t, func() bool {
		code, err := status(1 << 10)
		return err == nil && code == http.StatusBadRequest
	}, 5*time.Second, 20*time.Millisecond)

	code, err := status(hubMaxHeaderBytes + 16<<10)
	require.NoError(t, err)
	require.Equal(t, http.StatusRequestHeaderFieldsTooLarge, code)
}
