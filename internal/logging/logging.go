// Package logging constructs the application logger.
package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

// nopCloser is an io.Closer that does nothing, used when logging to stdout.
type nopCloser struct{}

func (nopCloser) Close() error { return nil }

// New returns a *log.Logger that writes to path. If path is empty the logger
// writes to stdout and the returned io.Closer is a no-op. When path is set
// the parent directory is created if needed and the file is opened in append
// mode so log lines accumulate across restarts.
//
// The caller must call Close() on shutdown to flush and release the file.
func New(path string) (*log.Logger, io.Closer, error) {
	if path == "" {
		return log.New(os.Stdout, "", log.LstdFlags), nopCloser{}, nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, nil, fmt.Errorf("create log directory: %w", err)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, fmt.Errorf("open log file: %w", err)
	}

	return log.New(f, "", log.LstdFlags), f, nil
}
