package theme

import (
	"math"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/egoist/mygo/ui"
)

func TestMarkdown(t *testing.T) {
	tests := []struct {
		name  string
		base  *ui.Theme
		light bool
	}{
		{name: "light", base: Light(), light: true},
		{name: "dark", base: Dark()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			th := Markdown(tt.base)
			if th.FontSize != 16 || th.LineHeight != 1.5 {
				t.Fatalf("body typography = %v/%v, want 16/1.5", th.FontSize, th.LineHeight)
			}
			if th.Font != UIFont() || th.CodeFont != markdownCodeFont {
				t.Fatalf("document fonts = %q and %q", th.Font, th.CodeFont)
			}
			if th.Headings[0].Size <= th.Headings[1].Size {
				t.Fatalf("heading hierarchy = %+v", th.Headings)
			}
			if th.Text != tt.base.Text {
				t.Fatalf("text color %v does not follow the theme's %v", th.Text, tt.base.Text)
			}
			for _, color := range []struct {
				name  string
				value ui.Color
			}{
				{name: "text", value: th.Text},
				{name: "secondary text", value: th.Muted},
				{name: "links", value: th.Link},
			} {
				if ratio := contrastRatio(color.value, tt.base.Background); ratio < 4.5 {
					t.Errorf("%s contrast = %.2f:1, want at least 4.5:1", color.name, ratio)
				}
			}
		})
	}
}

func TestDocumentStyle(t *testing.T) {
	tests := []struct {
		name string
		base *ui.Theme
	}{
		{name: "light", base: Light()},
		{name: "dark", base: Dark()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := DocumentStyle(tt.base)
			md := Markdown(tt.base)
			if doc.Font != UIFont() {
				t.Errorf("contents font = %q, want the document's %q", doc.Font, UIFont())
			}
			if doc.Text != md.Text || doc.Muted != md.Muted || doc.Strong != md.Strong || doc.Rule != md.Rule {
				t.Errorf("contents inks = %+v, want the Markdown theme's", doc)
			}
			for _, color := range []struct {
				name  string
				value ui.Color
			}{
				{name: "text", value: doc.Text},
				{name: "secondary text", value: doc.Muted},
				{name: "emphasis", value: doc.Strong},
			} {
				if ratio := contrastRatio(color.value, tt.base.Background); ratio < 4.5 {
					t.Errorf("%s contrast = %.2f:1, want at least 4.5:1", color.name, ratio)
				}
			}
			if doc.Rule == tt.base.Background {
				t.Error("the contents' rule does not part the margin from the page")
			}
		})
	}
}

func TestDiagramStyle(t *testing.T) {
	tests := []struct {
		name           string
		base           *ui.Theme
		lang           diagram.Language
		wantTheme      string
		wantBackground string
	}{
		{name: "mermaid light", base: Light(), lang: diagram.Mermaid, wantTheme: "neutral", wantBackground: "#ffffff"},
		{name: "mermaid dark", base: Dark(), lang: diagram.Mermaid, wantTheme: "dark", wantBackground: "#0d1117"},
		{name: "plantuml light", base: Light(), lang: diagram.PlantUML, wantTheme: "plain"},
		{name: "plantuml dark", base: Dark(), lang: diagram.PlantUML, wantTheme: "carbon-gray"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := DiagramStyle(tt.base, tt.lang)
			if style.Theme != tt.wantTheme || style.Background != tt.wantBackground {
				t.Errorf("diagram style = %+v, want theme %q and background %q", style, tt.wantTheme, tt.wantBackground)
			}
			if !style.PlantUSVG {
				t.Error("PlantUML did not retain scalable output")
			}
		})
	}
}

func TestMarkdownColumn(t *testing.T) {
	tests := []struct {
		name  string
		width int
	}{
		{name: "wide preview", width: 1000},
		{name: "narrow split", width: 360},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tester := ui.NewTester(func(c *ui.Context) {
				MarkdownColumn(c, "md", func() {
					ui.Box(c).FillWidth().Height(4).Role(ui.RoleGroup).Label("probe")
				})
			}, tt.width, 160)
			probe, ok := tester.Access("probe")
			if !ok {
				t.Fatal("reading-column probe is missing")
			}
			wantWidth := min(float32(tt.width-48), MarkdownMeasure)
			if probe.Bounds.W != wantWidth {
				t.Errorf("measure width = %v, want %v", probe.Bounds.W, wantWidth)
			}
			wantX := (float32(tt.width) - wantWidth) / 2
			if math.Abs(float64(probe.Bounds.X-wantX)) > 0.01 {
				t.Errorf("measure x = %v, want centered at %v", probe.Bounds.X, wantX)
			}
		})
	}
}

func contrastRatio(a, b ui.Color) float64 {
	lighter := max(relativeLuminance(a), relativeLuminance(b))
	darker := min(relativeLuminance(a), relativeLuminance(b))
	return (lighter + 0.05) / (darker + 0.05)
}

func relativeLuminance(c ui.Color) float64 {
	channel := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}
