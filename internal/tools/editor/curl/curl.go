// Package curl is the editor's curl panel: the command in the text on the
// left, the request it makes on the right, and what came back.
package curl

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Marlowick/DevTote/internal/ui/components"
	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/convert"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/tools/editor/result"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// State is the panel's state.
type State struct {
	// req is the command as it reads, and err what did not read.
	req convert.Request
	err error
	// from is the text req came from, so that it is read once per change.
	from string
	// goCode shows the request as Go rather than as the command's parts.
	goCode bool

	// page is the answer's tab: the raw response, or its JSON.
	page int
	// running says a request is in flight.
	running bool
	// sent is what was asked for, kept while the answer is read.
	sent *sent
	// view is the editor the answer shows in, kept across frames: the raw
	// response and the JSON are two documents, and each keeps its scroll.
	view result.Code
	// request is the editor the request shows in, in the same font as the
	// answer: a request and its response are read together, and one in a
	// proportional face beside one in a fixed face reads as two things.
	request result.Code
}

// sent is a request that was made and what came back.
type sent struct {
	method, url   string
	status        string
	headers       string
	body          string
	truncated     bool
	structured    string
	structuredErr error
	took          time.Duration
	err           error
}

// View uses a background request lifetime. UI owners should use ViewContext.
func (s *State) View(c *ui.Context, document string, reload func(func())) {
	s.ViewContext(context.Background(), c, document, reload)
}

// ViewContext builds the panel and binds explicitly sent requests to ctx.
func (s *State) ViewContext(ctx context.Context, c *ui.Context, document string, reload func(func())) {
	t := c.Theme()
	s.read(document)
	components.PanelFixed(c, "curl", func() {
		// The request and the answer are two editors, one over the other:
		// each finds, and each is as tall as its share. The request takes
		// what its lines need up to a third of the panel, and the answer
		// the rest.
		s.viewRequest(ctx, c, t, reload)
		s.viewAnswer(c, t)
	})
}

// read reads the command again when the text changed.
func (s *State) read(document string) {
	if document == s.from {
		return
	}
	s.from = document
	s.err = nil
	s.req = convert.Request{}
	if strings.TrimSpace(document) == "" {
		return
	}
	req, err := convert.ParseCurl(document)
	if err != nil {
		s.err = err
		return
	}
	s.req = req
}

// viewRequest builds what the command asks for.
func (s *State) viewRequest(ctx context.Context, c *ui.Context, t *ui.Theme, reload func(func())) {
	if s.err != nil {
		components.Error(c, t, "curl-error", s.err.Error())
		return
	}
	if s.req.URL == "" {
		components.Empty(c, t, "curl-idle", l10n.T("curl.empty.title"),
			l10n.T("curl.empty.body"), nil)
		return
	}
	components.Toolbar(c, "request-line", func() {
		// The method is a label on the request rather than a word of it:
		// The accent marks it, so that a row of them scanning
		// down the panel reads the verbs first.
		ui.Text(c, s.req.Method).FontSize(11).Bold().TextColor(t.Accent)
		ui.Text(c, s.req.URL).FontSize(11).SingleLine()
		ui.Box(c).Grow(1)
		code := ui.Box(c.Key("go")).Padding(3, 10).Radius(uitheme.RadiusSmall).
			Focusable().Role(ui.RoleButton).Label(l10n.T("curl.showGo"))
		code.Children(func() {
			label := "Go"
			if s.goCode {
				label = l10n.T("curl.parts")
			}
			ui.Text(c, label).FontSize(11).TextColor(t.TextMuted)
		})
		if s.goCode {
			code.Background(uitheme.SurfaceHigh(t))
		}
		if code.Clicked() {
			s.goCode = !s.goCode
		}
		run := ui.PrimaryButton(c.Key("send"), l10n.T("curl.send"))
		run.Label(l10n.T("curl.sendHint")).Disabled(s.running)
		if run.Clicked() && !s.running {
			s.sendContext(ctx, reload)
		}
	})
	// The request as code, in an editor that finds: the command's parts, or
	// the Go that makes it.
	name := "request.txt"
	text := s.req.Parts()
	if s.goCode {
		name, text = "request.go", s.req.GoCode()
	}
	// The request takes what its lines need, up to a third of the panel:
	// a command of three headers is not given the room of one of twenty.
	lines := strings.Count(text, "\n") + 1
	height := float32(lines) * 20
	if height > 200 {
		height = 200
	}
	s.request.ShowSized(c, "request", text, name, height)
}

const (
	maxResponseBody   = 4 << 20
	maxResponseHeader = 1 << 20
)

// sendContext makes the explicitly requested network call on a goroutine.
func (s *State) sendContext(ctx context.Context, reload func(func())) {
	req := s.req
	s.running = true
	started := time.Now()
	go func() {
		out := perform(ctx, req)
		reload(func() { s.finish(out, started) })
	}()
}

// perform executes one request and retains a bounded response. Redirects use
// the standard ten-hop limit; the client timeout covers redirects and body
// reads as well as connection establishment.
func perform(ctx context.Context, req convert.Request) *sent {
	out := &sent{method: req.Method, url: req.URL}
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, strings.NewReader(req.Body))
	if err != nil {
		out.err = err
		return out
	}
	for _, h := range req.Headers {
		httpReq.Header.Set(h.Name, h.Value)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxResponseHeaderBytes = maxResponseHeader
	defer transport.CloseIdleConnections()
	client := &http.Client{Timeout: 20 * time.Second, Transport: transport}
	resp, err := client.Do(httpReq)
	if err != nil {
		out.err = err
		return out
	}
	defer func() { _ = resp.Body.Close() }()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody+1))
	if readErr != nil {
		out.err = readErr
		return out
	}
	out.truncated = len(body) > maxResponseBody
	if out.truncated {
		body = body[:maxResponseBody]
	}
	out.status = resp.Status
	var heads strings.Builder
	for _, h := range convert.Headers(resp.Header) {
		fmt.Fprintf(&heads, "%s: %s\n", h.Name, h.Value)
	}
	out.headers = heads.String()
	out.body = string(body)
	out.structured, out.structuredErr = convert.Structured(out.body)
	return out
}

// finish takes the answer, on the UI thread.
func (s *State) finish(out *sent, started time.Time) {
	out.took = time.Since(started).Round(time.Millisecond)
	s.running = false
	s.sent = out
	s.page = 0
}

// viewAnswer builds what came back, in its two tabs.
func (s *State) viewAnswer(c *ui.Context, t *ui.Theme) {
	if s.running {
		ui.Row(c.Key("sending")).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Spinner(c.Key("spinner")).Label(l10n.T("curl.sending"))
			ui.Text(c, l10n.T("curl.sending")).FontSize(11).TextColor(t.TextMuted)
		})
		return
	}
	if s.sent == nil {
		return
	}
	out := s.sent
	if out.err != nil {
		ui.Text(c, out.err.Error()).FontSize(11).TextColor(t.TextMuted).Wrap()
		return
	}
	ui.Row(c.Key("answer-head")).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Segmented(c.Key("page"), &s.page, l10n.T("curl.raw"), "JSON")
		ui.Text(c, out.status).FontSize(11).Bold()
		ui.Text(c, out.took.String()).FontSize(11).TextColor(t.TextMuted)
	})
	// The answer is code — a response's headers and body, or the JSON of
	// one — and is read as code: highlighted, wrapped, and read-only.
	if s.page == 1 {
		if out.structuredErr != nil {
			result.Error(c, "answer-error", l10n.Tf("curl.invalidJSON", map[string]any{"error": out.structuredErr.Error()}))
			return
		}
		s.view.Show(c, "answer", out.structured, "answer.json")
		return
	}
	if out.truncated {
		ui.Text(c, l10n.T("curl.truncated")).FontSize(11).TextColor(t.TextMuted).Wrap()
	}
	// The raw response, as a person pastes it into a report: the status
	// line, the headers, and the body.
	raw := out.status + "\n" + out.headers + "\n" + out.body
	// The headers are "Name: value" lines, which the TOML reader colors as
	// a document's fields: there is no HTTP language, and a page of one
	// color is harder to read than one with its names set apart.
	s.view.Show(c, "answer", raw, "answer.ini")
}

// SetText makes the panel read text as if the document held it.
func (s *State) SetText(text string) {
	s.from = ""
	s.read(text)
}
