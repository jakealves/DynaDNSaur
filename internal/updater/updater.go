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
		// Write directly into the header map instead of using Set so that the
		// configured key casing is preserved exactly. Set calls
		// textproto.CanonicalMIMEHeaderKey which would silently rewrite e.g.
		// "X-API-Key" to "X-Api-Key", breaking providers that do case-sensitive
		// header matching.
		req.Header[k] = []string{v}
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send update request: %w", err)
	}
	defer resp.Body.Close()

	// Read up to 512 bytes so error messages are useful without allocating
	// unbounded memory for large or unexpected response bodies.
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	// Drain any remaining bytes so the connection can be reused.
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != cfg.SuccessCode {
		return fmt.Errorf("unexpected status code %d (expected %d): %s",
			resp.StatusCode, cfg.SuccessCode, strings.TrimSpace(string(respBody)))
	}

	return nil
}
