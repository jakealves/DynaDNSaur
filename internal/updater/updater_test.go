package updater

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestUpdate(t *testing.T) {
	tests := []struct {
		name           string
		ip             string
		template       string
		serverCode     int
		serverRespBody string
		successCode    int
		wantErr        bool
		wantErrContain string
		wantBody       string
	}{
		{
			name:        "renders template and succeeds",
			ip:          "1.2.3.4",
			template:    `{"ip":"{{ip}}"}`,
			serverCode:  http.StatusOK,
			successCode: http.StatusOK,
			wantBody:    `{"ip":"1.2.3.4"}`,
		},
		{
			name:           "error response body included in error message",
			ip:             "1.2.3.4",
			template:       `{"ip":"{{ip}}"}`,
			serverCode:     http.StatusForbidden,
			serverRespBody: `{"error":"invalid credentials"}`,
			successCode:    http.StatusOK,
			wantErr:        true,
			wantErrContain: `{"error":"invalid credentials"}`,
		},
		{
			name:           "status code included in error message",
			ip:             "1.2.3.4",
			template:       `{"ip":"{{ip}}"}`,
			serverCode:     http.StatusUnprocessableEntity,
			serverRespBody: "bad record type",
			successCode:    http.StatusOK,
			wantErr:        true,
			wantErrContain: "422",
		},
		{
			name:        "multiple ip occurrences in template",
			ip:          "5.6.7.8",
			template:    `{"primary":"{{ip}}","secondary":"{{ip}}"}`,
			serverCode:  http.StatusOK,
			successCode: http.StatusOK,
			wantBody:    `{"primary":"5.6.7.8","secondary":"5.6.7.8"}`,
		},
		{
			name:        "204 success code",
			ip:          "1.2.3.4",
			template:    `{}`,
			serverCode:  http.StatusNoContent,
			successCode: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotBody string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				gotBody = string(b)
				w.WriteHeader(tt.serverCode)
				_, _ = w.Write([]byte(tt.serverRespBody))
			}))
			defer srv.Close()

			err := Update(context.Background(), Config{
				Method:       http.MethodPut,
				URL:          srv.URL,
				BodyTemplate: tt.template,
				SuccessCode:  tt.successCode,
			}, tt.ip)

			if (err != nil) != tt.wantErr {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErrContain != "" && !strings.Contains(err.Error(), tt.wantErrContain) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.wantErrContain)
			}
			if !tt.wantErr && tt.wantBody != "" && gotBody != tt.wantBody {
				t.Errorf("request body = %q, want %q", gotBody, tt.wantBody)
			}
		})
	}
}

func TestUpdateError_Retryable(t *testing.T) {
	tests := []struct {
		name          string
		serverCode    int
		wantRetryable bool
	}{
		{"401 not retryable", http.StatusUnauthorized, false},
		{"403 not retryable", http.StatusForbidden, false},
		{"422 not retryable", http.StatusUnprocessableEntity, false},
		{"500 retryable", http.StatusInternalServerError, true},
		{"502 retryable", http.StatusBadGateway, true},
		{"503 retryable", http.StatusServiceUnavailable, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.serverCode)
			}))
			defer srv.Close()

			err := Update(context.Background(), Config{
				Method:      http.MethodPut,
				URL:         srv.URL,
				SuccessCode: http.StatusOK,
			}, "1.2.3.4")

			var ue *UpdateError
			if !errors.As(err, &ue) {
				t.Fatalf("expected *UpdateError, got %T: %v", err, err)
			}
			if ue.Retryable != tt.wantRetryable {
				t.Errorf("Retryable = %v, want %v (status %d)", ue.Retryable, tt.wantRetryable, tt.serverCode)
			}
		})
	}
}

// TestUpdateContentTypeHeader verifies that the Content-Type header is set.
func TestUpdateContentTypeHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ct := r.Header.Get("Content-Type")
		if ct != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
	}))
	defer srv.Close()

	_ = Update(context.Background(), Config{
		Method:       http.MethodPut,
		URL:          srv.URL,
		BodyTemplate: `{"ip":"{{ip}}"}`,
		SuccessCode:  http.StatusOK,
	}, "1.2.3.4")
}

// TestUpdateCustomHeaders verifies extra headers are forwarded.
func TestUpdateCustomHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v := r.Header.Get("X-Api-Key")
		if v != "secret" {
			t.Errorf("X-Api-Key = %q, want secret", v)
		}
	}))
	defer srv.Close()

	_ = Update(context.Background(), Config{
		Method:       http.MethodPut,
		URL:          srv.URL,
		BodyTemplate: `{}`,
		Headers:      map[string]string{"X-Api-Key": "secret"},
		SuccessCode:  http.StatusOK,
	}, "1.2.3.4")
}

// TestUpdateHeaderCasingPreserved verifies that header names are sent with
// exactly the casing specified in config. Go's http.Header.Set canonicalizes
// names (e.g. "X-API-Key" → "X-Api-Key") which breaks providers that do
// case-sensitive header matching. We use a raw TCP listener to inspect the
// wire bytes directly, since httptest.Server also canonicalizes r.Header.
func TestUpdateHeaderCasingPreserved(t *testing.T) {
	tests := []struct {
		configuredKey string
		wantOnWire    string
	}{
		{"X-API-Key", "X-API-Key:"},
		{"X-API-Secret", "X-API-Secret:"},
		{"x-custom-header", "x-custom-header:"},
	}

	for _, tt := range tests {
		t.Run(tt.configuredKey, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()

			rawReqCh := make(chan string, 1)
			go func() {
				conn, err := ln.Accept()
				if err != nil {
					rawReqCh <- ""
					return
				}
				defer conn.Close()
				buf := make([]byte, 4096)
				n, _ := conn.Read(buf)
				rawReqCh <- string(buf[:n])
				_, _ = conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n"))
			}()

			_ = Update(context.Background(), Config{
				Method:       http.MethodPut,
				URL:          "http://" + ln.Addr().String(),
				BodyTemplate: `{}`,
				Headers:      map[string]string{tt.configuredKey: "testvalue"},
				SuccessCode:  http.StatusOK,
				Timeout:      3 * time.Second,
			}, "1.2.3.4")

			raw := <-rawReqCh
			if !strings.Contains(raw, tt.wantOnWire) {
				t.Errorf("wire bytes do not contain %q\nraw request:\n%s", tt.wantOnWire, raw)
			}
		})
	}
}

func TestUpdate_CancelledContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Update(ctx, Config{
		Method:      http.MethodPut,
		URL:         srv.URL,
		SuccessCode: http.StatusOK,
	}, "1.2.3.4")
	if err == nil {
		t.Fatal("expected error with cancelled context, got nil")
	}
}
