package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kewegmey/ziti-watchdog/internal/config"
	"github.com/kewegmey/ziti-watchdog/internal/watchdog"
	"github.com/kewegmey/ziti-watchdog/internal/zitihttp"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmsgprefix)
	log.SetPrefix("ziti-watchdog ")

	configPath := flag.String("config", "/etc/ziti-watchdog/config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("failed to load config from %q: %v", *configPath, err)
	}

	client, err := zitihttp.NewClient(cfg.IdentityFile, cfg.ServiceName, cfg.CheckTimeout)
	if err != nil {
		log.Fatalf("failed to create ziti HTTP client: %v", err)
	}

	healthURL := buildHealthURL(cfg)
	log.Printf("health URL: %s", healthURL)

	wd := watchdog.New(cfg, client.Client, healthURL)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		sig := <-sigCh
		log.Printf("received signal %s, shutting down", sig)
		cancel()
	}()

	wd.Run(ctx)
}

// buildHealthURL constructs the health probe URL.
// We use the service name as the HTTP host; the ziti transport ignores
// the host/port and always dials the configured service directly.
func buildHealthURL(cfg *config.Config) string {
	path := cfg.HealthPath
	if len(path) == 0 || path[0] != '/' {
		path = "/" + path
	}
	return fmt.Sprintf("http://%s%s", cfg.ServiceName, path)
}
