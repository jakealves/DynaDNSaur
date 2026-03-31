package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jakealves/dynadnsaur/internal/config"
	"github.com/jakealves/dynadnsaur/internal/ip"
	"github.com/jakealves/dynadnsaur/internal/logging"
	"github.com/jakealves/dynadnsaur/internal/state"
	"github.com/jakealves/dynadnsaur/internal/updater"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to YAML config file")
	printVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *printVersion {
		fmt.Printf("dynadnsaur %s (commit %s, built %s)\n", version, commit, date)
		os.Exit(0)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("ERROR: failed to load config: %v", err)
	}

	logger, logCloser, err := logging.New(cfg.LogFile)
	if err != nil {
		log.Fatalf("ERROR: failed to open log file: %v", err)
	}
	defer logCloser.Close()

	logger.Println("DynaDNSaur starting")
	logger.Printf("Config: %s", *configPath)
	logger.Printf("IP source: %s", cfg.IPSourceURL)
	logger.Printf("Update endpoint: %s %s", cfg.UpdateMethod, cfg.UpdateURL)

	if len(cfg.Headers) > 0 {
		names := make([]string, 0, len(cfg.Headers))
		for k := range cfg.Headers {
			names = append(names, k)
		}
		logger.Printf("Request headers configured: %v", names)
	}

	for _, w := range cfg.Warnings() {
		logger.Printf("WARNING: %s", w)
	}

	checkInterval, err := cfg.CheckIntervalDuration()
	if err != nil {
		logger.Fatalf("ERROR: %v", err)
	}
	timeout, err := cfg.TimeoutDuration()
	if err != nil {
		logger.Fatalf("ERROR: %v", err)
	}
	retryBaseDelay, err := cfg.RetryBaseDelayDuration()
	if err != nil {
		logger.Fatalf("ERROR: %v", err)
	}
	retryMaxDelay, err := cfg.RetryMaxDelayDuration()
	if err != nil {
		logger.Fatalf("ERROR: %v", err)
	}

	logger.Printf("Check interval: %s | Timeout: %s | Retries: %d", checkInterval, timeout, cfg.RetryMax)

	// ctx is cancelled on SIGINT or SIGTERM for graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// sighupCh receives SIGHUP for log-file reopen (logrotate integration).
	sighupCh := make(chan os.Signal, 1)
	signal.Notify(sighupCh, syscall.SIGHUP)
	defer signal.Stop(sighupCh)

	updCfg := updater.Config{
		Method:       cfg.UpdateMethod,
		URL:          cfg.UpdateURL,
		Headers:      cfg.Headers,
		BodyTemplate: cfg.BodyTemplate,
		SuccessCode:  cfg.SuccessCode,
		Timeout:      timeout,
	}

	// Load last known IP from disk if a state file is configured.
	var lastKnownIP string
	if cfg.StateFile != "" {
		lastKnownIP, err = state.Load(cfg.StateFile)
		if err != nil {
			logger.Printf("WARNING: could not load state file: %v", err)
		} else if lastKnownIP != "" {
			logger.Printf("Loaded last known IP from state: %s", lastKnownIP)
		}
	}

	run := func() {
		lastKnownIP = runCycle(ctx, logger, cfg, updCfg, timeout, retryBaseDelay, retryMaxDelay, lastKnownIP)
	}

	// Run immediately on startup, then on each tick.
	run()

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			run()

		case <-sighupCh:
			// Reopen the log file to support log rotation via logrotate.
			// The old file handle is closed and a new one is opened at the
			// same path, picking up any rename/truncate that logrotate performed.
			if cfg.LogFile != "" {
				newLogger, newCloser, err := logging.New(cfg.LogFile)
				if err != nil {
					logger.Printf("WARNING: could not reopen log file: %v", err)
				} else {
					logCloser.Close()
					logger = newLogger
					logCloser = newCloser
					logger.Println("Log file reopened (SIGHUP)")
				}
			}

		case <-ctx.Done():
			logger.Println("DynaDNSaur shutting down")
			return
		}
	}
}

// runCycle performs one IP-check-and-update cycle. It returns the current
// last known IP so the caller can carry it forward into the next cycle.
func runCycle(
	ctx context.Context,
	logger *log.Logger,
	cfg *config.Config,
	updCfg updater.Config,
	timeout, retryBaseDelay, retryMaxDelay time.Duration,
	lastKnownIP string,
) string {
	currentIP, err := fetchWithRetry(ctx, logger, cfg, timeout, retryBaseDelay, retryMaxDelay)
	if err != nil {
		logger.Printf("ERROR: failed to fetch public IP: %v", err)
		return lastKnownIP
	}
	logger.Printf("Detected public IP: %s", currentIP)

	if currentIP == lastKnownIP {
		logger.Printf("IP unchanged (%s), skipping update", currentIP)
		return lastKnownIP
	}

	if lastKnownIP != "" {
		logger.Printf("IP changed: %s → %s", lastKnownIP, currentIP)
	}

	updateErr := withRetry(ctx, logger, cfg.RetryMax, retryBaseDelay, retryMaxDelay, func() error {
		err := updater.Update(ctx, updCfg, currentIP)
		if err != nil {
			var ue *updater.UpdateError
			if errors.As(err, &ue) && !ue.Retryable {
				return &noRetryError{cause: err}
			}
		}
		return err
	})
	if updateErr != nil {
		var nre *noRetryError
		if errors.As(updateErr, &nre) {
			logger.Printf("ERROR: DNS update failed (will not retry): %v", nre.cause)
		} else {
			logger.Printf("ERROR: DNS update failed: %v", updateErr)
		}
		return lastKnownIP
	}

	logger.Println("DNS update succeeded")

	if cfg.StateFile != "" {
		if err := state.Save(cfg.StateFile, currentIP); err != nil {
			logger.Printf("WARNING: could not save state: %v", err)
		}
	}

	return currentIP
}

// fetchWithRetry fetches the public IP with retry/backoff.
func fetchWithRetry(
	ctx context.Context,
	logger *log.Logger,
	cfg *config.Config,
	timeout, baseDelay, maxDelay time.Duration,
) (string, error) {
	var result string
	err := withRetry(ctx, logger, cfg.RetryMax, baseDelay, maxDelay, func() error {
		var err error
		result, err = ip.Fetch(ctx, cfg.IPSourceURL, timeout)
		return err
	})
	return result, err
}

// noRetryError wraps an error to signal that withRetry must stop immediately.
type noRetryError struct{ cause error }

func (e *noRetryError) Error() string { return e.cause.Error() }
func (e *noRetryError) Unwrap() error { return e.cause }

// withRetry calls fn up to maxRetries+1 times, stopping early if ctx is
// cancelled or fn returns a *noRetryError. Delays between attempts follow
// exponential backoff starting at baseDelay, capped at maxDelay.
func withRetry(
	ctx context.Context,
	logger *log.Logger,
	maxRetries int,
	baseDelay, maxDelay time.Duration,
	fn func() error,
) error {
	attempts := maxRetries + 1
	var lastErr error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			delay := backoffDelay(i, baseDelay, maxDelay)
			logger.Printf("Retrying in %s (attempt %d/%d)…", delay, i+1, maxRetries)
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		// Stop immediately for non-retryable errors.
		var nre *noRetryError
		if errors.As(lastErr, &nre) {
			return lastErr
		}
	}
	return lastErr
}

// backoffDelay returns the delay for attempt n (1-indexed) using exponential
// backoff: baseDelay * 2^(n-1), capped at maxDelay.
func backoffDelay(n int, baseDelay, maxDelay time.Duration) time.Duration {
	d := baseDelay * (1 << uint(n-1))
	if d > maxDelay || d < 0 { // overflow guard
		d = maxDelay
	}
	return d
}
