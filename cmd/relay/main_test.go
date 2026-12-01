// Readiness checks prove DB failure is safe and the probe leaks no error text.
package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tourbut/KnowsLink/internal/relay"
)

func TestReadiness(t *testing.T) {
	for _, test := range []struct {
		method, path string
		pingError    error
		status       int
	}{
		{http.MethodGet, "/healthz", nil, http.StatusOK},
		{http.MethodGet, "/healthz", errors.New("example-secret"), http.StatusServiceUnavailable},
		{http.MethodPost, "/healthz", nil, http.StatusMethodNotAllowed},
	} {
		response := httptest.NewRecorder()
		healthHandler(func(context.Context) error { return test.pingError }).ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
		if response.Code != test.status || strings.Contains(response.Body.String(), "example-secret") {
			t.Fatalf("%s %s: unexpected response %d %s", test.method, test.path, response.Code, response.Body.String())
		}
	}
}

// SAR-MCP-RUST-001: the internal /mcp listener starts only with a strong shared secret.
func TestInternalServer(t *testing.T) {
	if s, err := internalServer(nil, "", ""); s != nil || err != nil {
		t.Fatal("no secret must leave the listener off", err)
	}
	if _, err := internalServer(nil, "short", ""); err == nil || strings.Contains(err.Error(), "short") {
		t.Fatal("weak secret accepted or echoed", err)
	}
	if _, err := internalServer(nil, strings.Repeat("s", 32), "nohost"); err == nil {
		t.Fatal("address without port accepted")
	}
	if s, err := internalServer(&relay.Service{}, strings.Repeat("s", 32), ""); err != nil || s.Addr != ":8081" {
		t.Fatal("default internal address", err)
	}
}
