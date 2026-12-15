package editor

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/ui/components"
)

// ResultActions builds the row a tool shows over its answer: the same three
// things for every tool, so that a result can always be taken out of a
// panel even when it cannot be written back.
//
//   - Copy puts the text on the clipboard;
//   - Save As writes it to a file the person names;
//   - Replace input writes it into the document, which is offered only for
//     a tool that declares it writes back.
func (t *Tab) ResultActions(c *ui.Context, key, text string, replace func() bool) {
	if text == "" {
		return
	}
	components.Toolbar(c, key, func() {
		ui.Box(c).Grow(1)
		t.resultActionButtons(c, key, text, replace)
	})
}

// ResultActionsInline draws the same buttons in the current row, without a
// toolbar of its own, for a panel whose answer already has a header. The
// caller places the buttons at the end of that header, after the flexible
// space that pushes them to the right.
func (t *Tab) ResultActionsInline(c *ui.Context, key, text string, replace func() bool) {
	t.resultActionButtons(c, key, text, replace)
}

// resultActionButtons builds the copy, save and replace controls themselves,
// in a compact row that a toolbar or a panel header can both hold.
func (t *Tab) resultActionButtons(c *ui.Context, key, text string, replace func() bool) {
	if text == "" {
		return
	}
	theme := c.Theme()
	copied := t.copiedKey == key
	ui.Row(c.Key(key + "-actions")).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
		copyButton := ui.Button(c.Key(key+"-copy"), l10n.T("panel.action.copy")).Height(24)
		copyButton.Label(l10n.T("panel.action.copyHint"))
		if copyButton.Clicked() {
			c.Services().WriteClipboard(text)
			t.copiedKey = key
		}
		if copied {
			ui.Text(c, l10n.T("panel.action.copied")).FontSize(11).TextColor(theme.TextMuted)
		}
		save := ui.Button(c.Key(key+"-save"), l10n.T("panel.action.saveAs")).Height(24)
		save.Label(l10n.T("panel.action.saveAsHint"))
		if save.Clicked() {
			t.askSaveResult(text)
		}
		if replace != nil {
			apply := ui.Button(c.Key(key+"-replace"), l10n.T("panel.action.replace")).Height(24)
			apply.Label(l10n.T("panel.action.replaceHint"))
			if apply.Clicked() && replace() {
				t.copiedKey = ""
			}
		}
	})
}

// askSaveResult writes a tool's answer to a file the person names. The
// dialog blocks, so it runs on a goroutine and the write happens on the UI
// thread once it answers.
func (t *Tab) askSaveResult(text string) {
	picker := t.saveDialog
	if picker == nil {
		t.toast(l10n.T("panel.action.noSaveDialog"))
		return
	}
	go func() {
		path, err := picker(l10n.T("panel.action.saveTitle"), l10n.T("panel.action.saveName"))
		if err != nil || path == "" {
			return
		}
		if t.after != nil {
			t.after(func() { t.writeResult(path, text) })
			return
		}
		t.writeResult(path, text)
	}()
}

// writeResult writes the answer beside the file it names, atomically.
func (t *Tab) writeResult(path, text string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.toast(l10n.Tf("panel.action.saveFailed", map[string]any{"error": err.Error()}))
		return
	}
	if err := fileio.WriteFileAtomic(path, []byte(text), 0o644); err != nil {
		t.toast(l10n.Tf("panel.action.saveFailed", map[string]any{"error": err.Error()}))
		return
	}
	t.toast(l10n.Tf("panel.action.saved", map[string]any{"name": filepath.Base(path)}))
}

// SetSaveDialog gives the tab the way to ask where a result goes, which the
// app sets; a tab in a test keeps the default.
func (t *Tab) SetSaveDialog(fn func(title, name string) (string, error)) { t.saveDialog = fn }

// SetAfter gives the tab the way to run work on the UI thread once a dialog
// answered elsewhere, as the window's Update.
func (t *Tab) SetAfter(fn func(func())) { t.after = fn }
