package zitihttp

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/openziti/sdk-golang/ziti"
)

// Client wraps an *http.Client backed by an OpenZiti context.
type Client struct {
	*http.Client
	ztx         ziti.Context
	serviceName string
}

// NewClient loads the enrolled identity at identityFile and returns a Client
// whose HTTP transport dials serviceName directly over the OpenZiti fabric.
// The provided timeout is applied to each HTTP request.
func NewClient(identityFile, serviceName string, timeout time.Duration) (*Client, error) {
	cfg, err := ziti.NewConfigFromFile(identityFile)
	if err != nil {
		return nil, fmt.Errorf("loading ziti identity %q: %w", identityFile, err)
	}

	ztx, err := ziti.NewContext(cfg)
	if err != nil {
		return nil, fmt.Errorf("creating ziti context: %w", err)
	}

	// Authenticate eagerly so we surface credential problems at startup.
	if err := ztx.Authenticate(); err != nil {
		return nil, fmt.Errorf("authenticating ziti identity: %w", err)
	}

	dialCtxFn := func(ctx context.Context, _, _ string) (net.Conn, error) {
		// Ignore the network/address from the HTTP stack; always dial our
		// specific named service over the OpenZiti fabric.
		return ztx.DialContext(ctx, serviceName)
	}

	transport := &http.Transport{
		DialContext: dialCtxFn,
	}

	return &Client{
		Client:      &http.Client{Transport: transport, Timeout: timeout},
		ztx:         ztx,
		serviceName: serviceName,
	}, nil
}
