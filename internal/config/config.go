// Package config handles loading and validating DynaDNSaur configuration from
// a YAML file.
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds all application configuration loaded from a YAML file.
type Config struct {
	// IPSourceURL is the URL used to detect the machine's current public IP.
	IPSourceURL string `yaml:"ip_source_url"`
	// CheckInterval is how often the IP is checked (e.g. "5m", "1h").
	// Defaults to "5m" when empty.
	CheckInterval string `yaml:"check_interval"`
	// LogFile is the path to the log output file. Empty means stdout.
	LogFile string `yaml:"log_file"`
	// StateFile is the path used to persist the last known IP across restarts.
	// When empty, state is only tracked in memory for the current process lifetime.
	StateFile string `yaml:"state_file"`

	// UpdateMethod is the HTTP method for the DNS update request (e.g. "PUT").
	UpdateMethod string `yaml:"update_method"`
	// UpdateURL is the endpoint that receives the DNS update.
	UpdateURL string `yaml:"update_url"`
	// Headers is an optional map of HTTP headers for the update request.
	// Values may reference environment variables using ${VAR} syntax.
	Headers map[string]string `yaml:"headers"`
	// QueryParams is an optional map of URL query parameters.
	QueryParams map[string]string `yaml:"query_params"`
	// BodyTemplate is the request body; {{ip}} is replaced with the current IP.
	BodyTemplate string `yaml:"body_template"`
	// SuccessCode is the HTTP status code that signals a successful update.
	// Defaults to 200 when zero.
	SuccessCode int `yaml:"success_code"`
	// Timeout is the HTTP request timeout (e.g. "15s"). Defaults to "15s".
	Timeout string `yaml:"timeout"`

	// RetryMax is the maximum number of retry attempts after a transient failure.
	// Defaults to 3. Set to 0 to disable retries.
	RetryMax int `yaml:"retry_max"`
	// RetryBaseDelay is the initial delay between retry attempts (e.g. "2s").
	// Each subsequent delay doubles. Defaults to "2s".
	RetryBaseDelay string `yaml:"retry_base_delay"`
	// RetryMaxDelay caps the exponential backoff delay (e.g. "60s").
	// Defaults to "60s".
	RetryMaxDelay string `yaml:"retry_max_delay"`
}

// Load reads the YAML config file at path, expands environment variables in
// all string values, and validates the result.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	// Expand ${VAR} and $VAR references before parsing so secrets can be
	// injected via environment variables without being written to disk.
	expanded := os.ExpandEnv(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

// CheckIntervalDuration parses CheckInterval as a time.Duration.
// Returns 5 minutes when CheckInterval is unset.
func (c *Config) CheckIntervalDuration() (time.Duration, error) {
	if c.CheckInterval == "" {
		return 5 * time.Minute, nil
	}
	d, err := time.ParseDuration(c.CheckInterval)
	if err != nil {
		return 0, fmt.Errorf("parse check_interval %q: %w", c.CheckInterval, err)
	}
	return d, nil
}

// TimeoutDuration parses Timeout as a time.Duration.
// Returns 15 seconds when Timeout is unset.
func (c *Config) TimeoutDuration() (time.Duration, error) {
	if c.Timeout == "" {
		return 15 * time.Second, nil
	}
	d, err := time.ParseDuration(c.Timeout)
	if err != nil {
		return 0, fmt.Errorf("parse timeout %q: %w", c.Timeout, err)
	}
	return d, nil
}

// Warnings returns a list of non-fatal configuration issues that are likely
// to cause runtime problems — most commonly, header or query param values that
// expanded to an empty string because the referenced environment variable is
// not set.
func (c *Config) Warnings() []string {
	var warnings []string
	for k, v := range c.Headers {
		if v == "" {
			warnings = append(warnings, fmt.Sprintf("header %q has an empty value — is the environment variable set?", k))
		}
	}
	for k, v := range c.QueryParams {
		if v == "" {
			warnings = append(warnings, fmt.Sprintf("query_param %q has an empty value — is the environment variable set?", k))
		}
	}
	return warnings
}

// RetryBaseDelayDuration parses RetryBaseDelay as a time.Duration.
// Returns 2 seconds when RetryBaseDelay is unset.
func (c *Config) RetryBaseDelayDuration() (time.Duration, error) {
	if c.RetryBaseDelay == "" {
		return 2 * time.Second, nil
	}
	d, err := time.ParseDuration(c.RetryBaseDelay)
	if err != nil {
		return 0, fmt.Errorf("parse retry_base_delay %q: %w", c.RetryBaseDelay, err)
	}
	return d, nil
}

// RetryMaxDelayDuration parses RetryMaxDelay as a time.Duration.
// Returns 60 seconds when RetryMaxDelay is unset.
func (c *Config) RetryMaxDelayDuration() (time.Duration, error) {
	if c.RetryMaxDelay == "" {
		return 60 * time.Second, nil
	}
	d, err := time.ParseDuration(c.RetryMaxDelay)
	if err != nil {
		return 0, fmt.Errorf("parse retry_max_delay %q: %w", c.RetryMaxDelay, err)
	}
	return d, nil
}

func (c *Config) validate() error {
	if c.IPSourceURL == "" {
		return fmt.Errorf("ip_source_url is required")
	}
	if c.UpdateMethod == "" {
		return fmt.Errorf("update_method is required")
	}
	if c.UpdateURL == "" {
		return fmt.Errorf("update_url is required")
	}
	if c.SuccessCode == 0 {
		c.SuccessCode = 200
	}
	if c.RetryMax == 0 {
		c.RetryMax = 3
	}
	durations := []struct {
		name  string
		value string
	}{
		{"check_interval", c.CheckInterval},
		{"timeout", c.Timeout},
		{"retry_base_delay", c.RetryBaseDelay},
		{"retry_max_delay", c.RetryMaxDelay},
	}
	for _, d := range durations {
		if d.value != "" {
			if _, err := time.ParseDuration(d.value); err != nil {
				return fmt.Errorf("invalid %s %q: %w", d.name, d.value, err)
			}
		}
	}
	return nil
}
