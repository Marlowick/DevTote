package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	uitheme "github.com/Marlowick/DevTote/internal/ui/theme"
)

// attachTrust gives an editor the way to ask whether a note's fenced
// diagrams may be drawn.
//
// A diagram is drawn by a program on this computer, on text that may have
// come from anyone: the note is shown as source, in the place the diagram
// would take, with a press that allows this note's diagrams. The answer is
// the document's — one tab, one question — and holds until the words change.
func (a *App) attachTrust(e *editorTool.Tab) {
	e.SetTrustPrompt(func(ask func(bool), languages []string) {
		a.trustAsk = ask
		a.trustTab = e
		a.trustLanguages = languages
	}, a.draw)
}

// answerDiagramTrust records the answer to the question about the note
// shown, and draws it again.
func (a *App) answerDiagramTrust(trusted bool) {
	ask := a.trustAsk
	a.trustAsk = nil
	a.trustTab = nil
	if ask != nil {
		ask(trusted)
	}
	a.draw()
}

// trustNotice is the question about drawing a note's diagrams, shown over
// the window in place of the note: the diagram is in view, and the answer
// belongs to that note rather than to a program.
func (a *App) trustNotice(c *ui.Context) {
	if a.trustAsk == nil {
		return
	}
	theme := c.Theme()
	languages := strings.Join(a.trustLanguages, " / ")
	open := true
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .40))
		// A press on the backdrop answers what is safe: the note stays
		// source.
		if backdrop.Clicked() {
			a.answerDiagramTrust(false)
		}
		panel.Width(420).MaxWidthPercent(92).Padding(16).Gap(10).
			Radius(uitheme.RadiusLarge).Background(theme.Surface).
			Border(1, uitheme.CardBorder(theme)).
			Shadow(0, 8, 24, 0, uitheme.CardShadowLift(theme))
		panel.Children(func() {
			ui.Text(c, l10n.T("diagram.question")).Bold().SingleLine()
			ui.Text(c, l10n.Tf("diagram.questionBody", map[string]any{"language": languages})).
				FontSize(uitheme.TextSmall).TextColor(theme.TextMuted).Wrap()
			ui.Row(c.Key("trust-actions")).Gap(8).Justify(ui.End).Children(func() {
				keep := ui.Button(c.Key("trust-keep"), l10n.T("diagram.leaveSource"))
				if keep.Clicked() {
					a.answerDiagramTrust(false)
				}
				draw := ui.PrimaryButton(c.Key("trust-allow"), l10n.T("diagram.trustDraw"))
				if draw.Clicked() {
					a.answerDiagramTrust(true)
				}
			})
		})
	})
}
