package ip

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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
			name:       "trims whitespace",
			response:   "  5.6.7.8  \n",
			statusCode: http.StatusOK,
			wantIP:     "5.6.7.8",
		},
		{
			name:       "non-200 status returns error",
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

			got, err := Fetch(context.Background(), srv.URL, 5*time.Second)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Fetch() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.wantIP {
				t.Errorf("Fetch() = %q, want %q", got, tt.wantIP)
			}
		})
	}
}

func TestFetch_CancelledContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("1.2.3.4"))
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := Fetch(ctx, srv.URL, 5*time.Second)
	if err == nil {
		t.Fatal("expected error with cancelled context, got nil")
	}
}
