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
	// running says a request is in flight, requestSeq identifies the
	// current request and cancel stops it.
	running    bool
	requestSeq int
	cancel     context.CancelFunc
	// sent is what was asked for, kept while the answer is read.
	sent *sent
	// view is the editor the answer shows in, kept across frames: the raw
	// response and the JSON are two documents, and each keeps its scroll.
	view result.Code
	// request is the editor the request shows in, in the same font as the
	// answer: a request and its response are read together, and one in a
	// proportional face beside one in a fixed face reads as two things.
	request result.Code
	// copiedURL says the full request URL was copied, for feedback.
	copiedURL bool
	// resultActions builds the row that copies or saves the response.
	resultActions func(*ui.Context, string, string, func() bool)
}

// SetResultActions gives the panel the editor's row of result actions.
func (s *State) SetResultActions(fn func(*ui.Context, string, string, func() bool)) {
	s.resultActions = fn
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
	s.copiedURL = false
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

// viewRequest builds what the command asks for, as one card whose header
// carries the method, URL and actions, over the request as code.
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
	// The request as code, in an editor that finds: the command's parts, or
	// the Go that makes it.
	name := "request.txt"
	text := s.req.Parts()
	if s.goCode {
		name, text = "request.go", s.req.GoCode()
	}
	card := panelCard(c, "request-card", t).Shrink(0)
	card.Children(func() {
		panelHeader(c, "request-head", t, func() {
			// The method is a label on the request rather than a word of
			// it: a subtle accent pill marks it, so that a row of them
			// scanning down the panel reads the verbs first.
			method := ui.Row(c.Key("method")).Shrink(0).Height(22).Padding(0, 7).
				Radius(uitheme.RadiusSmall).AlignItems(ui.Center).
				Background(uitheme.SecondaryContainer(t))
			method.Children(func() {
				ui.Text(c, s.req.Method).FontSize(11).Bold().TextColor(uitheme.OnSecondaryContainer(t))
			})
			ui.Text(c, s.req.URL).FontSize(11).SingleLine().Tooltip(s.req.URL).
				Selectable().Grow(1).MinWidth(0)
			copyLabel := l10n.T("curl.copyURL")
			if s.copiedURL {
				copyLabel = "✓"
			}
			copyURL := ui.Button(c.Key("copy-url"), copyLabel).Height(24)
			copyURL.Label(l10n.T("curl.copyURLHint")).Tooltip(l10n.T("curl.copyURLHint"))
			if copyURL.Clicked() {
				c.Services().WriteClipboard(s.req.URL)
				s.copiedURL = true
			}
			label := "Go"
			if s.goCode {
				label = l10n.T("curl.parts")
			}
			code := ui.Button(c.Key("go"), label).Height(24)
			code.Label(l10n.T("curl.showGo")).Tooltip(l10n.T("curl.showGo"))
			if s.goCode {
				code.Background(uitheme.SecondaryContainer(t)).
					TextColor(uitheme.OnSecondaryContainer(t))
			}
			if code.Clicked() {
				s.goCode = !s.goCode
			}
			run := ui.PrimaryButton(c.Key("send"), l10n.T("curl.send")).Height(24)
			run.Label(l10n.T("curl.sendHint")).Disabled(s.running)
			if run.Clicked() && !s.running {
				s.sendContext(ctx, reload)
			}
			if s.running {
				cancel := ui.Button(c.Key("cancel-request"), l10n.T("curl.cancel")).Height(24)
				cancel.Label(l10n.T("curl.cancelHint"))
				if cancel.Clicked() {
					s.cancelRequest()
				}
			}
		})
		// A long header or URL wraps within the request card. Cap the code
		// so that the response still has room to be read, and let the code
		// scroll inside it when the request has more lines to show.
		s.request.ShowSized(c, "request", text, name, requestHeight(text))
	})
}

// panelCard builds the shared surface of the request and answer panes: one
// border, radius and canvas, so the two read as the same kind of block.
func panelCard(c *ui.Context, key string, t *ui.Theme) ui.Element {
	return ui.Column(c.Key(key)).FillWidth().MinHeight(0).
		Radius(uitheme.RadiusSmall).Border(1, uitheme.CardBorder(t)).
		Background(uitheme.Card(t)).Clip()
}

// panelHeader builds the shared heading strip of a panel card: controls on
// one line over a quiet surface, separated from the code below.
func panelHeader(c *ui.Context, key string, t *ui.Theme, body func()) {
	ui.Row(c.Key(key)).Shrink(0).FillWidth().Padding(6, 8).Gap(8).
		AlignItems(ui.Center).Background(uitheme.SurfaceLow(t)).
		BorderWidth(0, 0, 1, 0).BorderColor(uitheme.OutlineVariant(t)).
		Children(body)
}

// requestHeight sizes the request card for the lines it holds, between a
// compact minimum and a cap that keeps the answer visible beside it.
func requestHeight(text string) float32 {
	const lineHeight, minHeight, maxHeight = float32(20), float32(44), float32(132)
	lines := strings.Count(text, "\n") + 1
	height := float32(lines) * lineHeight
	if height < minHeight {
		height = minHeight
	}
	if height > maxHeight {
		height = maxHeight
	}
	return height
}

const (
	maxResponseBody   = 4 << 20
	maxResponseHeader = 1 << 20
)

// sendContext makes the explicitly requested network call on a goroutine,
// with a cancel function kept for this request alone.
func (s *State) sendContext(ctx context.Context, reload func(func())) {
	req := s.req
	if s.cancel != nil {
		s.cancel()
	}
	requestCtx, cancel := context.WithCancel(ctx)
	s.requestSeq++
	seq := s.requestSeq
	s.running = true
	s.cancel = cancel
	if reload == nil {
		reload = func(fn func()) { fn() }
	}
	started := time.Now()
	go func() {
		out := perform(requestCtx, req)
		reload(func() { s.finish(seq, out, started) })
	}()
}

// cancelRequest stops the request in flight; its late answer is ignored.
func (s *State) cancelRequest() {
	if !s.running {
		return
	}
	s.requestSeq++
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.running = false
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

// finish takes the answer, on the UI thread, unless a newer request or a
// cancellation replaced it.
func (s *State) finish(seq int, out *sent, started time.Time) {
	if seq != s.requestSeq {
		return
	}
	out.took = time.Since(started).Round(time.Millisecond)
	s.running = false
	s.cancel = nil
	s.sent = out
	s.page = 0
}

// viewAnswer builds what came back, in its two tabs. The tabs, status and
// result actions share one header over a single code card, so the answer
// reads as one panel and keeps the height that separate toolbars took.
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
		components.ErrorTitled(c, t, "answer-error", l10n.T("curl.requestFailed"), out.err.Error())
		return
	}

	// The headers are "Name: value" lines, which the TOML reader colors as
	// a document's fields: there is no HTTP language, and a page of one
	// color is harder to read than one with its names set apart.
	text, filename, actionKey := out.status+"\n"+out.headers+"\n"+out.body, "answer.ini", "curl-answer-raw"
	invalidJSON := false
	if s.page == 1 {
		text, filename, actionKey = out.structured, "answer.json", "curl-answer-json"
		invalidJSON = out.structuredErr != nil
	}

	card := panelCard(c, "answer-card", t).Grow(1)
	card.Children(func() {
		panelHeader(c, "answer-head", t, func() {
			ui.Segmented(c.Key("page"), &s.page, l10n.T("curl.raw"), "JSON")
			statusInk := t.Text
			switch {
			case strings.HasPrefix(out.status, "2"):
				statusInk = t.Success
			case strings.HasPrefix(out.status, "4"):
				statusInk = t.Warning
			case strings.HasPrefix(out.status, "5"):
				statusInk = t.Danger
			}
			ui.Text(c, out.status).FontSize(11).Bold().TextColor(statusInk)
			ui.Text(c, out.took.String()).FontSize(11).TextColor(t.TextMuted)
			ui.Box(c).Grow(1)
			if !invalidJSON && s.resultActions != nil {
				s.resultActions(c, actionKey, text, nil)
			}
		})
		if invalidJSON {
			result.Error(c, "answer-error", l10n.Tf("curl.invalidJSON", map[string]any{"error": out.structuredErr.Error()}))
			return
		}
		if s.page == 0 && out.truncated {
			ui.Text(c, l10n.T("curl.truncated")).FontSize(11).TextColor(t.TextMuted).
				Wrap().Padding(4, 10)
		}
		// The answer is code — a response's headers and body, or the JSON
		// of one — and is read as code: highlighted, wrapped, and read-only.
		s.view.Show(c, "answer", text, filename)
	})
}

// SetText makes the panel read text as if the document held it.
func (s *State) SetText(text string) {
	s.from = ""
	s.read(text)
}
