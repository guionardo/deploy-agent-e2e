package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("HELLO OK"))
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})

	for _, test := range []struct {
		path string
		want string
	}{
		{path: "/", want: "HELLO OK"},
		{path: "/health", want: "OK"},
	} {
		req := httptest.NewRequest(http.MethodGet, test.path, nil)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		if got := res.Body.String(); got != test.want {
			t.Fatalf("%s: got %q, want %q", test.path, got, test.want)
		}
	}
}
