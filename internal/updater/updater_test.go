package updater

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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

			err := Update(Config{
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
			if !tt.wantErr && gotBody != tt.wantBody {
				t.Errorf("request body = %q, want %q", gotBody, tt.wantBody)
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

	_ = Update(Config{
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

	_ = Update(Config{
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

			_ = Update(Config{
				Method:       http.MethodPut,
				URL:          "http://" + ln.Addr().String(),
				BodyTemplate: `{}`,
				Headers:      map[string]string{tt.configuredKey: "testvalue"},
				SuccessCode:  http.StatusOK,
			}, "1.2.3.4")

			raw := <-rawReqCh
			if !strings.Contains(raw, tt.wantOnWire) {
				t.Errorf("wire bytes do not contain %q\nraw request:\n%s", tt.wantOnWire, raw)
			}
		})
	}
}
