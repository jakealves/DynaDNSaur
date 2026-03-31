package logging_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jakealves/dynadnsaur/internal/logging"
)

func TestNew_Stdout(t *testing.T) {
	logger, closer, err := logging.New("")
	if err != nil {
		t.Fatalf("New(\"\") unexpected error: %v", err)
	}
	if logger == nil {
		t.Fatal("expected non-nil logger")
	}
	if err := closer.Close(); err != nil {
		t.Errorf("closer.Close() = %v, want nil", err)
	}
}

func TestNew_File(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	logger, closer, err := logging.New(path)
	if err != nil {
		t.Fatalf("New(%q) unexpected error: %v", path, err)
	}
	defer closer.Close()

	logger.Println("hello from test")

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(data), "hello from test") {
		t.Errorf("log file does not contain expected line, got: %s", data)
	}
}

func TestNew_FileAppendsAcrossCalls(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")

	for _, msg := range []string{"first", "second"} {
		logger, closer, err := logging.New(path)
		if err != nil {
			t.Fatalf("New(%q): %v", path, err)
		}
		logger.Println(msg)
		if err := closer.Close(); err != nil {
			t.Fatalf("Close(): %v", err)
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if !strings.Contains(content, "first") || !strings.Contains(content, "second") {
		t.Errorf("expected both lines in log, got: %s", content)
	}
}

func TestNew_CreatesParentDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "c", "test.log")

	logger, closer, err := logging.New(path)
	if err != nil {
		t.Fatalf("New(%q): %v", path, err)
	}
	defer closer.Close()

	logger.Println("deep path test")

	if _, err := os.Stat(path); err != nil {
		t.Errorf("log file not created: %v", err)
	}
}
