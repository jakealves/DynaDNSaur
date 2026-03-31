// Package updater handles rendering the update request and sending it to the
// configured DNS provider endpoint.
package updater

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Config holds the parameters needed to perform a DNS update request.
type Config struct {
	// Method is the HTTP method to use (e.g. "PUT", "POST", "GET").
	Method string
	// URL is the endpoint that receives the update.
	URL string
	// BodyTemplate is a simple template where {{ip}} is replaced with the
	// current public IP address.
	BodyTemplate string
	// Headers is an optional map of extra request headers.
	Headers map[string]string
	// SuccessCode is the HTTP status code that indicates a successful update.
	SuccessCode int
}

// Update renders the body template with the given IP and sends the HTTP
// request. It returns an error if the request fails or the response status
// does not match Config.SuccessCode.
func Update(cfg Config, currentIP string) error {
	body := strings.ReplaceAll(cfg.BodyTemplate, "{{ip}}", currentIP)

	req, err := http.NewRequest(cfg.Method, cfg.URL, strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range cfg.Headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send update request: %w", err)
	}
	defer resp.Body.Close()

	// Drain body so the connection can be reused.
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != cfg.SuccessCode {
		return fmt.Errorf("unexpected status code %d (expected %d)", resp.StatusCode, cfg.SuccessCode)
	}

	return nil
}
