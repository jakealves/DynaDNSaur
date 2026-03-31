package ip

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetch(t *testing.T) {
	tests := []struct {
		name       string
		response   string
		statusCode int
		wantIP     string
		wantErr    bool
	}{
		{
			name:       "returns trimmed IP",
			response:   "1.2.3.4\n",
			statusCode: http.StatusOK,
			wantIP:     "1.2.3.4",
		},
		{
			name:       "non-200 status returns error",
			response:   "",
			statusCode: http.StatusServiceUnavailable,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			}))
			defer srv.Close()

			got, err := Fetch(srv.URL)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Fetch() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.wantIP {
				t.Errorf("Fetch() = %q, want %q", got, tt.wantIP)
			}
		})
	}
}
