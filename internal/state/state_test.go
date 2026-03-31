package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jakealves/dynadnsaur/internal/state"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) string // returns path
		wantIP  string
		wantErr bool
	}{
		{
			name: "returns empty string when file does not exist",
			setup: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "nonexistent.txt")
			},
			wantIP: "",
		},
		{
			name: "returns trimmed IP from existing file",
			setup: func(t *testing.T) string {
				path := filepath.Join(t.TempDir(), "state.txt")
				if err := os.WriteFile(path, []byte("1.2.3.4\n"), 0600); err != nil {
					t.Fatal(err)
				}
				return path
			},
			wantIP: "1.2.3.4",
		},
		{
			name: "trims whitespace from stored value",
			setup: func(t *testing.T) string {
				path := filepath.Join(t.TempDir(), "state.txt")
				if err := os.WriteFile(path, []byte("  5.6.7.8  \n"), 0600); err != nil {
					t.Fatal(err)
				}
				return path
			},
			wantIP: "5.6.7.8",
		},
		{
			name: "returns error when path is a directory",
			setup: func(t *testing.T) string {
				return t.TempDir()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setup(t)
			got, err := state.Load(path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.wantIP {
				t.Errorf("Load() = %q, want %q", got, tt.wantIP)
			}
		})
	}
}

func TestSave(t *testing.T) {
	tests := []struct {
		name    string
		ip      string
		setup   func(t *testing.T) string // returns path
		wantErr bool
	}{
		{
			name: "creates file when it does not exist",
			ip:   "1.2.3.4",
			setup: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "state.txt")
			},
		},
		{
			name: "creates intermediate parent directories",
			ip:   "1.2.3.4",
			setup: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "a", "b", "c", "state.txt")
			},
		},
		{
			name: "overwrites existing file with new IP",
			ip:   "9.8.7.6",
			setup: func(t *testing.T) string {
				path := filepath.Join(t.TempDir(), "state.txt")
				if err := os.WriteFile(path, []byte("1.2.3.4\n"), 0600); err != nil {
					t.Fatal(err)
				}
				return path
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setup(t)
			err := state.Save(path, tt.ip)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Save() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			got, err := state.Load(path)
			if err != nil {
				t.Fatalf("Load() after Save() error: %v", err)
			}
			if got != tt.ip {
				t.Errorf("Load() after Save() = %q, want %q", got, tt.ip)
			}
		})
	}
}

func TestSaveIsAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.txt")

	if err := state.Save(path, "1.1.1.1"); err != nil {
		t.Fatal(err)
	}
	if err := state.Save(path, "2.2.2.2"); err != nil {
		t.Fatal(err)
	}

	got, err := state.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != "2.2.2.2" {
		t.Errorf("got %q after two saves, want 2.2.2.2", got)
	}
}
