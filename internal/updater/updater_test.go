package updater

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdate(t *testing.T) {
	tests := []struct {
		name        string
		ip          string
		template    string
		serverCode  int
		successCode int
		wantErr     bool
		wantBody    string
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
			name:        "unexpected status code returns error",
			ip:          "1.2.3.4",
			template:    `{"ip":"{{ip}}"}`,
			serverCode:  http.StatusForbidden,
			successCode: http.StatusOK,
			wantErr:     true,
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

