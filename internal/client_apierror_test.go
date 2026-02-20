package internal

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAPIErrorFromResponse_UsesJSONMessage(t *testing.T) {
	cfg := DefaultConfig()
	resp := &http.Response{
		StatusCode: http.StatusBadRequest,
		Body:       io.NopCloser(strings.NewReader(`{"message":"bad request payload"}`)),
	}

	err := cfg.APIErrorFromResponse(resp)
	if err == nil || !strings.Contains(err.Error(), "bad request payload") {
		t.Fatalf("expected json message in error, got %v", err)
	}
}

func TestAPIErrorFromResponse_UsesRawBodyFallback(t *testing.T) {
	cfg := DefaultConfig()
	resp := &http.Response{
		StatusCode: http.StatusUnauthorized,
		Body:       io.NopCloser(strings.NewReader("unauthorized")),
	}

	err := cfg.APIErrorFromResponse(resp)
	if err == nil || !strings.Contains(err.Error(), "unauthorized") {
		t.Fatalf("expected raw body in error, got %v", err)
	}
}
