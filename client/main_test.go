package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name   string
		code   int
		length string
		ok     bool
	}{{"success", 200, "2", true}, {"error", 500, "2", false}, {"truncated", 200, "3", false}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", tc.length)
				w.WriteHeader(tc.code)
				w.Write([]byte("ok"))
			}))
			defer srv.Close()
			_, err := roundTrip(srv.URL, "application/json", []byte("{}"))
			if (err == nil) != tc.ok {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}
