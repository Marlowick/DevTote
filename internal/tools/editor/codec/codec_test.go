package codec

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/l10n"
)

func TestURLSafeOptionIsDisabledWhenDecoding(t *testing.T) {
	var s State
	tester := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		s.View(c, "hello")
	}, 700, 400)
	tester.Frame()
	box, ok := tester.AccessByRole(ui.RoleCheckBox, l10n.T("codec.urlSafeHint"))
	if !ok || box.Disabled {
		t.Fatalf("encode URL-safe checkbox = %+v (ok=%v), want enabled", box, ok)
	}

	s.SetDecode(true)
	tester.Frame()
	box, ok = tester.AccessByRole(ui.RoleCheckBox, l10n.T("codec.urlSafeDecodeHint"))
	if !ok || !box.Disabled {
		t.Fatalf("decode URL-safe checkbox = %+v (ok=%v), want disabled with note", box, ok)
	}
}
