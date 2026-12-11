package curl

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/convert"
)

func TestPerformTruncatesLargeBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(strings.Repeat("x", maxResponseBody+1)))
	}))
	defer server.Close()

	out := perform(context.Background(), convert.Request{Method: http.MethodGet, URL: server.URL})
	if out.err != nil {
		t.Fatalf("perform: %v", out.err)
	}
	if !out.truncated || len(out.body) != maxResponseBody {
		t.Fatalf("truncated=%v, body=%d", out.truncated, len(out.body))
	}
}

func TestPerformRetainsBodyReadError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Errorf("hijack: %v", err)
			return
		}
		defer conn.Close()
		_, _ = fmt.Fprint(conn, "HTTP/1.1 200 OK\r\nContent-Length: 100\r\n\r\nshort")
	}))
	defer server.Close()

	out := perform(context.Background(), convert.Request{Method: http.MethodGet, URL: server.URL})
	if out.err == nil {
		t.Fatal("partial response was accepted without an error")
	}
}

func TestPerformLimitsResponseHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Large", strings.Repeat("h", maxResponseHeader+1024))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	out := perform(context.Background(), convert.Request{Method: http.MethodGet, URL: server.URL})
	if out.err == nil || !strings.Contains(out.err.Error(), "headers") {
		t.Fatalf("header-limit error = %v", out.err)
	}
}

func TestPerformHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	out := perform(ctx, convert.Request{Method: http.MethodGet, URL: "http://example.invalid"})
	if out.err == nil || !strings.Contains(out.err.Error(), context.Canceled.Error()) {
		t.Fatalf("cancellation error = %v", out.err)
	}
}
