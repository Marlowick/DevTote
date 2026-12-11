package app

import (
	"slices"
	"testing"

	"github.com/Marlowick/DevTote/internal/plugin"
	"github.com/Marlowick/DevTote/internal/tool"
	"github.com/Marlowick/DevTote/internal/tools/diff"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/tools/timeconv"
	"github.com/Marlowick/DevTote/internal/workspace"
)

type onlyToolPlugin struct{}

func (onlyToolPlugin) Name() string { return "test.only" }

func (onlyToolPlugin) Mount(h *plugin.Host) {
	h.AddTool(plugin.Tool{
		Descriptor: tool.Descriptor{Name: "only", Title: "Only", Category: tool.CategoryTools},
		Factory:    func(workspace.TabID) (workspace.Tab, error) { return nil, nil },
	})
}

func TestBuiltMountsCoreWhenPluginsAreNil(t *testing.T) {
	host := built(workspace.New(workspace.NewRegistry()), nil, nil)
	names := make([]string, 0, 8)
	for _, d := range host.Tools().All() {
		names = append(names, d.Name)
	}
	want := []string{"plain", "json", "markdown", "calc", "diff", "diff.preview", "time", "notes.notebook"}
	if !slices.Equal(names, want) {
		t.Fatalf("core tools = %v, want %v", names, want)
	}
}

func TestBuiltMountsOnlyTheGivenPlugins(t *testing.T) {
	host := built(workspace.New(workspace.NewRegistry()), nil, []plugin.Plugin{onlyToolPlugin{}})
	if got := len(host.Modes()); got != 0 {
		t.Fatalf("modes = %d, want none", got)
	}
	all := host.Tools().All()
	if len(all) != 1 || all[0].Name != "only" {
		t.Fatalf("tools = %+v, want only", all)
	}
	if got := len(host.Factories()); got != 1 {
		t.Fatalf("factories = %d, want 1", got)
	}
}

func TestBuiltWithAnEmptyPluginListMountsNothing(t *testing.T) {
	host := built(workspace.New(workspace.NewRegistry()), nil, []plugin.Plugin{})
	if got := len(host.Tools().All()); got != 0 {
		t.Fatalf("tools = %d, want none", got)
	}
}

func TestResolveDefaultToolUsesPlainAndChecksTheMount(t *testing.T) {
	core := built(workspace.New(workspace.NewRegistry()), nil, nil).Tools()
	if got := resolveDefaultTool(core, ""); got != tool.Plain {
		t.Fatalf("default = %q, want %q", got, tool.Plain)
	}
	if got := resolveDefaultTool(core, tool.Diff); got != tool.Diff {
		t.Fatalf("explicit default = %q, want %q", got, tool.Diff)
	}
	for _, wanted := range []string{"missing", tool.Plain} {
		t.Run(wanted, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("default %q was accepted without a mount", wanted)
				}
			}()
			set := tool.NewSet(tool.Descriptor{Name: "other"})
			resolveDefaultTool(set, wanted)
		})
	}
}

func TestCoreToolsOpenFromTheirPlugins(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })

	for _, mode := range []editorTool.Mode{editorTool.Plain, editorTool.JSON, editorTool.Markdown, editorTool.Calc} {
		name := string(mode)
		a.open(name)
		tab, ok := a.ws.Current().(*editorTool.Tab)
		if !ok {
			t.Fatalf("%s did not open an editor", name)
		}
		if tab.Mode() != mode {
			t.Errorf("%s opened mode %s", name, tab.Mode())
		}
	}
	for _, name := range []string{tool.Diff, tool.DiffPreview} {
		a.open(name)
		if _, ok := a.ws.Current().(*diff.Tab); !ok {
			t.Errorf("%s did not open a comparison", name)
		}
	}
	a.open(tool.Time)
	if _, ok := a.ws.Current().(*timeconv.Tab); !ok {
		t.Error("time did not open its tool tab")
	}
	a.open(tool.Notebook)
	if _, ok := a.ws.Current().(*notes.Notebook); !ok {
		t.Error("notes did not open the notebook")
	}
}

func TestPalettePanelCommandsFollowTheActiveEditor(t *testing.T) {
	a, factories := commandTestApp(t, "en")
	a.tools.Bind(a.ws.Registry(), factories)
	t.Cleanup(func() { _ = a.ws.CloseAll() })
	a.open(string(editorTool.JSON))
	a.open(string(editorTool.Plain))
	jsonAt := a.ws.Find(a.ws.Tabs()[0].ID())
	plainAt := a.ws.Find(a.ws.Tabs()[1].ID())
	a.commands = a.buildCommands()

	a.ws.SetActive(jsonAt)
	items := a.paletteCommands()
	if _, ok := commandByID(items, toolCommandPrefix+"jq"); !ok {
		t.Error("JSON does not offer the jq panel in the palette")
	}
	if _, ok := commandByID(items, toolCommandPrefix+"qr"); !ok {
		t.Error("JSON does not offer the QR panel in the palette")
	}

	a.ws.SetActive(plainAt)
	items = a.paletteCommands()
	if _, ok := commandByID(items, toolCommandPrefix+"jq"); ok {
		t.Error("Plain still offers the jq panel in the palette")
	}
	// A command captured from the other tab must not open a tool this mode
	// does not have.
	a.run(toolCommandPrefix + "jq")
	plain, ok := a.ws.Current().(*editorTool.Tab)
	if !ok || plain.PanelName() != "" {
		t.Fatalf("stale jq command opened %q in Plain", plain.PanelName())
	}
}
