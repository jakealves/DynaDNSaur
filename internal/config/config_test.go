package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jakealves/dynadnsaur/internal/config"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad_Valid(t *testing.T) {
	yaml := `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://api.example.com/update"
body_template: '{"ip":"{{ip}}"}'
success_code: 200
check_interval: "10m"
timeout: "30s"
headers:
  Content-Type: "application/json"
query_params:
  zone: "example.com"
`
	cfg, err := config.Load(writeConfig(t, yaml))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.IPSourceURL != "https://api.ipify.org" {
		t.Errorf("IPSourceURL = %q, want %q", cfg.IPSourceURL, "https://api.ipify.org")
	}
	if cfg.UpdateMethod != "PUT" {
		t.Errorf("UpdateMethod = %q, want %q", cfg.UpdateMethod, "PUT")
	}
	if cfg.UpdateURL != "https://api.example.com/update" {
		t.Errorf("UpdateURL = %q, want %q", cfg.UpdateURL, "https://api.example.com/update")
	}
	if cfg.SuccessCode != 200 {
		t.Errorf("SuccessCode = %d, want 200", cfg.SuccessCode)
	}
	if cfg.Headers["Content-Type"] != "application/json" {
		t.Errorf("Headers[Content-Type] = %q, want %q", cfg.Headers["Content-Type"], "application/json")
	}
	if cfg.QueryParams["zone"] != "example.com" {
		t.Errorf("QueryParams[zone] = %q, want %q", cfg.QueryParams["zone"], "example.com")
	}
}

func TestLoad_DefaultSuccessCode(t *testing.T) {
	yaml := `
ip_source_url: "https://api.ipify.org"
update_method: "POST"
update_url: "https://api.example.com/update"
`
	cfg, err := config.Load(writeConfig(t, yaml))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SuccessCode != 200 {
		t.Errorf("SuccessCode = %d, want default 200", cfg.SuccessCode)
	}
}

func TestLoad_EnvVarExpansion(t *testing.T) {
	t.Setenv("TEST_TOKEN", "secret-token")

	yaml := `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://api.example.com/update"
headers:
  Authorization: "Bearer ${TEST_TOKEN}"
`
	cfg, err := config.Load(writeConfig(t, yaml))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Headers["Authorization"] != "Bearer secret-token" {
		t.Errorf("Authorization = %q, want %q", cfg.Headers["Authorization"], "Bearer secret-token")
	}
}

func TestLoad_MissingFile(t *testing.T) {
	_, err := config.Load("/nonexistent/path/config.yaml")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	_, err := config.Load(writeConfig(t, ":::invalid yaml:::"))
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
}

func TestLoad_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{
			name: "missing ip_source_url",
			yaml: `
update_method: "PUT"
update_url: "https://example.com"
`,
		},
		{
			name: "missing update_method",
			yaml: `
ip_source_url: "https://api.ipify.org"
update_url: "https://example.com"
`,
		},
		{
			name: "missing update_url",
			yaml: `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
`,
		},
		{
			name: "invalid check_interval",
			yaml: `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
check_interval: "notaduration"
`,
		},
		{
			name: "invalid timeout",
			yaml: `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
timeout: "notaduration"
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Load(writeConfig(t, tt.yaml))
			if err == nil {
				t.Fatalf("expected validation error for %q, got nil", tt.name)
			}
		})
	}
}

func TestCheckIntervalDuration(t *testing.T) {
	tests := []struct {
		interval string
		want     time.Duration
	}{
		{"", 5 * time.Minute},
		{"10m", 10 * time.Minute},
		{"1h", time.Hour},
		{"30s", 30 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.interval, func(t *testing.T) {
			yaml := `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
check_interval: "` + tt.interval + `"
`
			if tt.interval == "" {
				yaml = `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
`
			}
			cfg, err := config.Load(writeConfig(t, yaml))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got, err := cfg.CheckIntervalDuration()
			if err != nil {
				t.Fatalf("CheckIntervalDuration error: %v", err)
			}
			if got != tt.want {
				t.Errorf("CheckIntervalDuration() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWarnings(t *testing.T) {
	tests := []struct {
		name         string
		yaml         string
		env          map[string]string
		wantWarnings []string // substrings that must appear in some warning
		wantCount    int
	}{
		{
			name: "no warnings when all headers are set",
			yaml: `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
headers:
  X-Api-Key: "${TEST_KEY}"
  X-Api-Secret: "${TEST_SECRET}"
`,
			env:       map[string]string{"TEST_KEY": "abc", "TEST_SECRET": "xyz"},
			wantCount: 0,
		},
		{
			name: "warns when header value is empty due to unset env var",
			yaml: `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
headers:
  X-Api-Key: "${TEST_UNSET_KEY}"
`,
			env:          map[string]string{},
			wantWarnings: []string{"X-Api-Key"},
			wantCount:    1,
		},
		{
			name: "warns when query param value is empty due to unset env var",
			yaml: `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
query_params:
  token: "${TEST_UNSET_TOKEN}"
`,
			env:          map[string]string{},
			wantWarnings: []string{"token"},
			wantCount:    1,
		},
		{
			name: "no warnings when no headers or query params are configured",
			yaml: `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
`,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Isolate env so unrelated variables don't interfere.
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			cfg, err := config.Load(writeConfig(t, tt.yaml))
			if err != nil {
				t.Fatalf("unexpected load error: %v", err)
			}
			got := cfg.Warnings()
			if len(got) != tt.wantCount {
				t.Errorf("Warnings() returned %d warning(s), want %d: %v", len(got), tt.wantCount, got)
			}
			for _, sub := range tt.wantWarnings {
				found := false
				for _, w := range got {
					if strings.Contains(w, sub) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected a warning containing %q, got: %v", sub, got)
				}
			}
		})
	}
}

func TestTimeoutDuration(t *testing.T) {
	tests := []struct {
		timeout string
		want    time.Duration
	}{
		{"", 15 * time.Second},
		{"30s", 30 * time.Second},
		{"1m", time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.timeout, func(t *testing.T) {
			yaml := `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
timeout: "` + tt.timeout + `"
`
			if tt.timeout == "" {
				yaml = `
ip_source_url: "https://api.ipify.org"
update_method: "PUT"
update_url: "https://example.com"
`
			}
			cfg, err := config.Load(writeConfig(t, yaml))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got, err := cfg.TimeoutDuration()
			if err != nil {
				t.Fatalf("TimeoutDuration error: %v", err)
			}
			if got != tt.want {
				t.Errorf("TimeoutDuration() = %v, want %v", got, tt.want)
			}
		})
	}
}
