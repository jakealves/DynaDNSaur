// Package updater handles rendering the update request and sending it to the
// configured DNS provider endpoint.
package updater

import (
	"context"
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
	// Timeout controls the per-request HTTP timeout. Defaults to 15s when zero.
	Timeout time.Duration
}

// UpdateError is returned when the DNS provider responds with an unexpected
// HTTP status code. Callers can inspect Retryable to decide whether to retry:
// 5xx responses are retryable (transient server error); 4xx are not (the
// request itself is invalid and retrying will not help).
type UpdateError struct {
	Got      int
	Expected int
	Body     string
	// Retryable is true for 5xx (server) errors and false for 4xx (client) errors.
	Retryable bool
}

func (e *UpdateError) Error() string {
	return fmt.Sprintf("unexpected status code %d (expected %d): %s",
		e.Got, e.Expected, strings.TrimSpace(e.Body))
}

// Update renders the body template with the given IP and sends the HTTP
// request. It returns an error if the request fails or the response status
// does not match Config.SuccessCode. The returned error may be an *UpdateError
// when the server returns an unexpected status code.
func Update(ctx context.Context, cfg Config, currentIP string) error {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 15 * time.Second
	}

	body := strings.ReplaceAll(cfg.BodyTemplate, "{{ip}}", currentIP)

	req, err := http.NewRequestWithContext(ctx, cfg.Method, cfg.URL, strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range cfg.Headers {
		// Write directly into the header map instead of using Set so that the
		// configured key casing is preserved exactly. Set calls
		// textproto.CanonicalMIMEHeaderKey which silently rewrites e.g.
		// "X-API-Key" to "X-Api-Key", breaking providers that do case-sensitive
		// header matching.
		req.Header[k] = []string{v}
	}

	client := &http.Client{Timeout: timeout}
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
		return &UpdateError{
			Got:       resp.StatusCode,
			Expected:  cfg.SuccessCode,
			Body:      string(respBody),
			Retryable: resp.StatusCode >= 500,
		}
	}

	return nil
}
