// Package ip provides public IP address detection.
package ip

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Fetch retrieves the machine's current public IP address by making a GET
// request to sourceURL and returning the trimmed response body. The request
// is cancelled if ctx is done. timeout controls how long the HTTP client
// waits for a response; pass 0 to use the default of 10 seconds.
func Fetch(ctx context.Context, sourceURL string, timeout time.Duration) (string, error) {
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	client := &http.Client{Timeout: timeout}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
	if err != nil {
		return "", fmt.Errorf("build ip fetch request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ip fetch request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ip fetch returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("ip fetch read body: %w", err)
	}

	return strings.TrimSpace(string(body)), nil
}
