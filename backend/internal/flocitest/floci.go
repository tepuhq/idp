//go:build integration

package flocitest

import (
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func StartFloci(t *testing.T) string {
	t.Helper()
	ctx := t.Context()

	c, err := testcontainers.Run(ctx, "floci/floci:2.3.0-compat",
		testcontainers.WithExposedPorts("4566/tcp"),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP("/_floci/health").WithPort("4566/tcp").WithStartupTimeout(time.Minute),
		),
	)
	testcontainers.CleanupContainer(t, c)
	if err != nil {
		t.Fatalf("start Floci: %v", err)
	}

	endpoint, err := c.PortEndpoint(ctx, "4566/tcp", "http")
	if err != nil {
		t.Fatalf("get Floci endpoint: %v", err)
	}
	return endpoint
}
