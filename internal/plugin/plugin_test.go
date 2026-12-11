package plugin

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/tool"
	"github.com/Marlowick/DevTote/internal/workspace"
)

type testOpener struct{ tabs []workspace.Tab }

func (o *testOpener) Tabs() []workspace.Tab { return o.tabs }

type testPlugin struct {
	name string
	mode *Mode
	tool *Tool
}

func (p testPlugin) Name() string { return p.name }
func (p testPlugin) Mount(h *Host) {
	if p.mode != nil {
		h.AddMode(*p.mode)
	}
	if p.tool != nil {
		h.AddTool(*p.tool)
	}
}

func TestHostMountsModesAndToolsInOrder(t *testing.T) {
	opener := &testOpener{}
	mode := Mode{
		Name: "plain", Title: "Plain text", Detail: "Plain.",
		Descriptor: tool.Descriptor{Name: "plain", Title: "Editor", Detail: "A document."},
		Factory:    func(workspace.TabID) (workspace.Tab, error) { return nil, nil },
	}
	entry := Tool{
		Descriptor: tool.Descriptor{Name: "diff", Category: tool.CategoryCompare},
		Factory:    func(workspace.TabID) (workspace.Tab, error) { return nil, nil },
	}
	host := Mount(opener, []editor.Binding{{Key: 1}}, testPlugin{name: "one", mode: &mode}, testPlugin{name: "two", tool: &entry})
	if got := host.Modes(); len(got) != 1 || got[0].Name != "plain" {
		t.Fatalf("modes = %+v", got)
	}
	descriptors := host.Descriptors()
	if len(descriptors) != 2 || descriptors[0].Name != "plain" || descriptors[1].Name != "diff" {
		t.Fatalf("descriptors = %+v", descriptors)
	}
	if descriptors[0].Category != tool.CategoryCreate {
		t.Errorf("mode category = %q, want create", descriptors[0].Category)
	}
	if got := len(host.Factories()); got != 2 {
		t.Errorf("factories = %d, want 2", got)
	}
	if got := host.Bindings(); len(got) != 1 || got[0].Key != 1 {
		t.Errorf("bindings = %+v", got)
	}
	if got := host.Tools().All(); len(got) != 2 {
		t.Errorf("tool set = %d, want 2", len(got))
	}
}

func TestHostRefusesDuplicateNames(t *testing.T) {
	host := NewHost(&testOpener{}, nil)
	mode := Mode{
		Name: "plain", Descriptor: tool.Descriptor{Name: "plain"},
		Factory: func(workspace.TabID) (workspace.Tab, error) { return nil, nil },
	}
	host.AddMode(mode)
	defer func() {
		if recover() == nil {
			t.Fatal("a duplicate mode was accepted")
		}
	}()
	host.AddTool(Tool{
		Descriptor: tool.Descriptor{Name: "plain"},
		Factory:    func(workspace.TabID) (workspace.Tab, error) { return nil, nil },
	})
}

func TestModeAndToolNamesMustMatch(t *testing.T) {
	host := NewHost(&testOpener{}, nil)
	mode := Mode{
		Name: "plain", Descriptor: tool.Descriptor{Name: "other"},
		Factory: func(workspace.TabID) (workspace.Tab, error) { return nil, nil },
	}
	defer func() {
		if recover() == nil {
			t.Fatal("a mode with another descriptor name was accepted")
		}
	}()
	host.AddMode(mode)
}

func TestMountOrderIsKept(t *testing.T) {
	opener := &testOpener{}
	factory := func(workspace.TabID) (workspace.Tab, error) { return nil, nil }
	plugins := []Plugin{
		testPlugin{name: "one", tool: &Tool{Descriptor: tool.Descriptor{Name: "first"}, Factory: factory}},
		testPlugin{name: "two", tool: &Tool{Descriptor: tool.Descriptor{Name: "second"}, Factory: factory}},
	}
	host := Mount(opener, nil, plugins...)
	names := make([]string, 0, 2)
	for _, d := range host.Descriptors() {
		names = append(names, d.Name)
	}
	if !slices.Equal(names, []string{"first", "second"}) {
		t.Fatalf("descriptor order = %v", names)
	}
}
