package watchdog

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"time"

	"github.com/kewegmey/ziti-watchdog/internal/config"
)

// Watchdog probes the health endpoint and restarts the local router when
// connectivity is consistently lost.
type Watchdog struct {
	cfg           *config.Config
	client        *http.Client
	healthURL     string
	failureCount  int
	restartCount  int
	lastRestart   time.Time
}

// New creates a Watchdog using the provided config and HTTP client.
// healthURL is the full URL to probe (e.g. "http://ziti-watchdog-health/health").
func New(cfg *config.Config, client *http.Client, healthURL string) *Watchdog {
	return &Watchdog{
		cfg:       cfg,
		client:    client,
		healthURL: healthURL,
	}
}

// Run starts the watchdog loop. It blocks until ctx is cancelled.
func (w *Watchdog) Run(ctx context.Context) {
	log.Printf("watchdog starting: url=%s interval=%s threshold=%d cooldown=%s maxRestarts=%d",
		w.healthURL, w.cfg.CheckInterval, w.cfg.FailureThreshold, w.cfg.Cooldown, w.cfg.MaxRestarts)

	ticker := time.NewTicker(w.cfg.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("watchdog stopping")
			return
		case <-ticker.C:
			w.probe(ctx)
		}
	}
}

func (w *Watchdog) probe(ctx context.Context) {
	reqCtx, cancel := context.WithTimeout(ctx, w.cfg.CheckTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, w.healthURL, nil)
	if err != nil {
		w.onFailure(fmt.Sprintf("building request: %v", err))
		return
	}

	resp, err := w.client.Do(req)
	if err != nil {
		w.onFailure(fmt.Sprintf("HTTP error: %v", err))
		return
	}
	resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		w.onFailure(fmt.Sprintf("unexpected status: %d", resp.StatusCode))
		return
	}

	w.onSuccess()
}

func (w *Watchdog) onSuccess() {
	if w.failureCount > 0 {
		log.Printf("health check recovered after %d failure(s)", w.failureCount)
	}
	w.failureCount = 0
}

func (w *Watchdog) onFailure(reason string) {
	w.failureCount++
	log.Printf("health check failed (%d/%d): %s", w.failureCount, w.cfg.FailureThreshold, reason)

	if w.failureCount < w.cfg.FailureThreshold {
		return
	}

	w.triggerRestart()
}

func (w *Watchdog) triggerRestart() {
	// Check whether we've exhausted the restart budget.
	if w.cfg.MaxRestarts > 0 && w.restartCount >= w.cfg.MaxRestarts {
		log.Printf("max restarts (%d) reached — no further restart attempts will be made", w.cfg.MaxRestarts)
		// Reset failure count so we keep logging new failures but don't spam the restart path.
		w.failureCount = 0
		return
	}

	// Enforce cooldown between restarts.
	if !w.lastRestart.IsZero() {
		elapsed := time.Since(w.lastRestart)
		if elapsed < w.cfg.Cooldown {
			remaining := w.cfg.Cooldown - elapsed
			log.Printf("cooldown active — next restart allowed in %s", remaining.Round(time.Second))
			return
		}
	}

	w.restartCount++
	w.lastRestart = time.Now()
	w.failureCount = 0

	budgetMsg := fmt.Sprintf("%d/%d", w.restartCount, w.cfg.MaxRestarts)
	if w.cfg.MaxRestarts == 0 {
		budgetMsg = fmt.Sprintf("%d (unlimited)", w.restartCount)
	}

	log.Printf("triggering restart [%s]: %s", budgetMsg, w.cfg.RestartCommand)

	cmd := exec.Command("sh", "-c", w.cfg.RestartCommand)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("restart command failed: %v — output: %s", err, string(output))
	} else {
		log.Printf("restart command succeeded — output: %s", string(output))
	}
}
