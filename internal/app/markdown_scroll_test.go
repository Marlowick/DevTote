package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Marlowick/DevTote/internal/core/settings"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

func TestMarkdownPreviewAndSplitReachDocumentEnd(t *testing.T) {
	for _, action := range []string{"preview", "split"} {
		t.Run(action, func(t *testing.T) {
			a, factories := commandTestApp(t, "en")
			a.tools.Bind(a.ws.Registry(), factories)
			t.Cleanup(func() { _ = a.ws.CloseAll() })
			a.bar = workspace.NewBarState()
			dir := t.TempDir()
			a.store = settings.Open(filepath.Join(dir, "settings.json"))
			a.applySettings()
			a.commands = a.buildCommands()

			var b strings.Builder
			b.WriteString("# Long document\n\n")
			for i := 0; i < 55; i++ {
				fmt.Fprintf(&b, "## Section %d\n\nParagraph %d with enough words to occupy a line or two in the rendered preview and test scrolling to the bottom of the document.\n\n", i, i)
			}
			b.WriteString("THE VERY LAST LINE OF THE DOCUMENT.\n")
			path := filepath.Join(dir, "long.md")
			if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
				t.Fatal(err)
			}
			if !a.openPathQuietly(path, string(editorTool.Markdown)) {
				t.Fatal("the Markdown document did not open")
			}
			a.ws.Current().(*editorTool.Tab).RunAction(action)

			tester := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				a.view(c)
			}, 1000, 700)
			tester.SetTitleBar(ui.TitleBar{Height: 48, Left: 78})
			for range 4 {
				tester.Frame()
			}
			for range 100 {
				tester.Scroll(750, 350, 0, 500)
				tester.Frame()
			}
			info, ok := tester.Access("THE VERY LAST LINE OF THE DOCUMENT.")
			if !ok || info.Offscreen || info.Bounds.W == 0 {
				t.Fatalf("the end of the document is not visible: ok=%v info=%+v", ok, info)
			}
			if info.Bounds.Y+info.Bounds.H > 700 {
				t.Fatalf("the end of the document is below the window: %+v", info.Bounds)
			}
		})
	}
}
