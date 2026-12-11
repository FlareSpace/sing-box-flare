package xhttp

import (
	"context"
	gotls "crypto/tls"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/sagernet/sing-box/option"
	"golang.org/x/net/http2"
)

func TestOpenStreamHonorsContextUntilConnected(t *testing.T) {
	dialStarted := make(chan struct{})
	var dialStartedOnce sync.Once
	transport := &http2.Transport{
		DialTLSContext: func(ctx context.Context, network string, addr string, cfg *gotls.Config) (net.Conn, error) {
			dialStartedOnce.Do(func() { close(dialStarted) })
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}
	client := &DefaultDialerClient{
		options:     &option.V2RayXHTTPBaseOptions{},
		client:      &http.Client{Transport: transport},
		httpVersion: "2",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	result := make(chan error, 1)
	go func() {
		_, _, _, err := client.OpenStream(ctx, "https://example.com/path", "session", nil, false)
		result <- err
	}()

	select {
	case <-dialStarted:
	case <-time.After(time.Second):
		t.Fatal("dial was not started")
	}

	select {
	case err := <-result:
		if err == nil {
			t.Fatal("expected context error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("OpenStream ignored context cancellation during connection setup")
	}
}
