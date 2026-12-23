package proxy

import (
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPeekHTTPHostAndPreludeEnforcesLimit(t *testing.T) {
	t.Parallel()

	server, client := net.Pipe()
	defer server.Close()

	limit := 128
	go func() {
		defer client.Close()
		filler := strings.Repeat("a", limit+32)
		fmt.Fprintf(client, "GET / HTTP/1.1\r\nHost: example.com\r\nX-Fill: %s\r\n\r\n", filler)
	}()

	_, _, _, err := PeekHTTPHostAndPrelude(server, PeekTimeouts{
		FirstByte:     time.Second,
		IdleExtension: 500 * time.Millisecond,
		AbsDeadline:   time.Now().Add(time.Second),
	}, limit)
	require.ErrorIs(t, err, ErrHTTPPreludeTooLarge)
}

func TestPeekHTTPHostAndPreludeStopsReadingAtLimit(t *testing.T) {
	t.Parallel()

	const limit = 1 << 10
	server, client := net.Pipe()
	defer server.Close()

	// A pipe has no buffer, so the count is exactly what the peek read.
	read := make(chan int, 1)
	go func() {
		n, _ := io.WriteString(client, "GET / HTTP/1.1\r\nHost: example.com\r\nX-Fill: "+strings.Repeat("a", 1<<20)+"\r\n\r\n")
		read <- n
	}()

	_, _, _, err := PeekHTTPHostAndPrelude(server, PeekTimeouts{
		FirstByte:     5 * time.Second,
		IdleExtension: 5 * time.Second,
		AbsDeadline:   time.Now().Add(5 * time.Second),
	}, limit)
	require.ErrorIs(t, err, ErrHTTPPreludeTooLarge)

	server.Close()
	require.Equal(t, limit+1, <-read, "the peek must stop reading once it is over the limit")
}
