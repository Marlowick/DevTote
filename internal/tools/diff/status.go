package diff

import (
	"github.com/Marlowick/DevTote/internal/core/diff"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// StatusItems implements workspace.Status: how the texts are read, whether
// they differ, and what the tool offers — the format, and swapping the
// sides.
func (t *Tab) StatusItems() []workspace.StatusItem {
	labels := make([]string, 0, 4)
	for _, f := range diff.Formats() {
		labels = append(labels, formatLabel(f))
	}
	items := []workspace.StatusItem{{
		ID:      "format",
		Kind:    workspace.StatusChoice,
		Label:   l10n.T("editor.format"),
		Options: labels,
		Chosen:  diff.Index(t.format),
		Choose: func(i int) {
			if f := diff.FormatAt(i); f != t.format {
				t.format = f
				t.compareAgain()
			}
		},
	}}

	if t.formatErr != nil {
		items = append(items, workspace.StatusItem{
			Kind:  workspace.StatusText,
			Label: l10n.Tf("diff.invalidFormat", map[string]any{"format": formatLabel(t.format), "error": firstLine(t.formatErr.Error())}),
		})
	} else if t.noChange {
		items = append(items, workspace.StatusItem{
			Kind:  workspace.StatusText,
			Label: l10n.T("diff.noDifferences"),
		})
	}

	if t.entry == NewDiff || !t.pasteOpen {
		items = append(items, workspace.StatusItem{
			ID:     "swap",
			Kind:   workspace.StatusAction,
			Label:  l10n.T("diff.swap"),
			Detail: l10n.T("diff.swapStatusHint"),
			Run: func() {
				t.old, t.new = t.new, t.old
				t.comparedOld, t.comparedNew = "", ""
				t.run = true
			},
		})
	}
	return items
}
