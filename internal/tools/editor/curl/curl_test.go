package curl

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/convert"
	"github.com/Marlowick/DevTote/internal/l10n"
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

func TestCancelRequestStopsTheInFlightRequest(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
		close(stopped)
	}))
	defer server.Close()

	var s State
	s.SetText("curl '" + server.URL + "'")
	queued := make(chan func(), 2)
	s.sendContext(context.Background(), func(fn func()) { queued <- fn })
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not start")
	}
	if !s.running {
		t.Fatal("request was not running")
	}
	s.cancelRequest()
	if s.running {
		t.Fatal("cancel left the request marked running")
	}
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("canceling did not stop the server request")
	}
	select {
	case fn := <-queued:
		fn()
	case <-time.After(2 * time.Second):
		t.Fatal("cancelled request did not return")
	}
	if s.sent != nil || s.running {
		t.Fatalf("cancelled request result was applied: sent=%v running=%v", s.sent != nil, s.running)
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

func TestCurlPanelActionsAndResultCards(t *testing.T) {
	cmd := `curl 'https://example.com/api?x=1' -H 'accept: */*'`
	var s State
	s.SetText(cmd)
	out := &sent{
		method:     "GET",
		url:        s.req.URL,
		status:     "200 OK",
		headers:    "accept: */*\n",
		body:       `{"ok":true}`,
		structured: "{\n  \"ok\": true\n}\n",
		took:       280 * time.Millisecond,
	}
	s.sent = out
	s.page = 1
	var actionKey, actionText string
	s.SetResultActions(func(c *ui.Context, key, text string, replace func() bool) {
		actionKey, actionText = key, text
		ui.Row(c.Key(key)).Shrink(0).Gap(6).Children(func() {
			ui.Button(c.Key(key+"-copy"), l10n.T("panel.action.copy")).Height(24)
			ui.Button(c.Key(key+"-save"), l10n.T("panel.action.saveAs")).Height(24)
		})
	})
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		s.View(c, cmd, nil)
	}, 720, 500)
	tester.Frame()
	if actionKey != "curl-answer-json" || actionText != out.structured {
		t.Fatalf("json result actions = key %q text %q, want the structured body", actionKey, actionText)
	}
	if !tester.HasText(l10n.T("panel.action.copy")) || !tester.HasText(l10n.T("panel.action.saveAs")) {
		t.Fatalf("result actions missing from answer header: %v", tester.Texts())
	}
	if err := tester.Click(l10n.T("curl.copyURL")); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if got := tester.Clipboard(); got != s.req.URL {
		t.Fatalf("copied URL = %q, want %q", got, s.req.URL)
	}

	s.page = 0
	tester.Frame()
	wantRaw := out.status + "\n" + out.headers + "\n" + out.body
	if actionKey != "curl-answer-raw" || actionText != wantRaw {
		t.Fatalf("raw result actions = key %q text %q, want the raw response", actionKey, actionText)
	}
}

func TestRequestHeightClampsToCompactCard(t *testing.T) {
	if got := requestHeight("GET /\n"); got != 44 {
		t.Fatalf("short request height = %v, want 44", got)
	}
	if got := requestHeight(strings.Repeat("header: value\n", 30)); got != 132 {
		t.Fatalf("long request height = %v, want cap 132", got)
	}
}
