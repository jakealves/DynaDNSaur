// Package ip provides public IP address detection.
package ip

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Fetch retrieves the machine's current public IP address by making a GET
// request to sourceURL and returning the trimmed response body.
func Fetch(sourceURL string) (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(sourceURL)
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
