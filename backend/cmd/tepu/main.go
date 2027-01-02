// Command tepu is the HTTP server of the Tepu backend.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tepuhq/idp/backend/internal/config"
	"github.com/tepuhq/idp/backend/internal/httpapi"
	"github.com/tepuhq/idp/backend/internal/s3store"
	"github.com/tepuhq/idp/backend/internal/site"
)

const addr = "127.0.0.1"

// version can be replaced at build time: go build -ldflags "-X main.version=v2"
var version = "v1"

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	serverUrl := fmt.Sprintf("%s:%d", addr, cfg.Server.Port)

	log.SetOutput(os.Stdout)

	store, err := s3store.New(context.Background(), cfg.AWS.EndpointUrl)
	if err != nil {
		log.Fatalf("failed to create S3 store: %v", err)
	}
	api := httpapi.New(site.NewService(store))

	server := &http.Server{
		Addr:              serverUrl,
		Handler:           logRequests(api),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// SIGTERM is what kill, docker stop and ECS send to stop a process.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("tepu %s listening on %s", version, serverUrl)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		log.Fatalf("server failed: %v", err)
	case <-ctx.Done():
	}

	log.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutdown stops accepting connections and waits for in-flight requests.
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown failed: %v", err)
	}
	if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server failed: %v", err)
	}
	log.Print("stopped")
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
