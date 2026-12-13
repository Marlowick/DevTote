package theme

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestGitHubThemeRolesAndContrast(t *testing.T) {
	for _, tt := range []struct {
		name string
		base *ui.Theme
		dark bool
	}{
		{name: "light", base: Light()},
		{name: "dark", base: Dark(), dark: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			base := tt.base
			if base.Font != UIFont() || base.FontSize != TextBody {
				t.Fatalf("type = %q/%v, want %q/%v", base.Font, base.FontSize, UIFont(), TextBody)
			}
			if base.Radius != RadiusSmall {
				t.Errorf("control radius = %v, want the GitHub small shape %v", base.Radius, RadiusSmall)
			}
			if FieldRadius(base) != RadiusSmall {
				t.Errorf("field radius = %v, want %v", FieldRadius(base), RadiusSmall)
			}
			if CardBorder(base) == (ui.Color{}) || Navigation(base) == (ui.Color{}) {
				t.Error("a card or navigation drawer has no border or canvas")
			}
			if base.Dark != tt.dark {
				t.Errorf("dark = %v, want %v", base.Dark, tt.dark)
			}
			for _, pair := range []struct {
				name      string
				ink, fill ui.Color
			}{
				{name: "text", ink: base.Text, fill: base.Background},
				{name: "muted text", ink: base.TextMuted, fill: base.Background},
				{name: "accent text", ink: base.AccentText, fill: base.Accent},
				{name: "inverse text", ink: base.InverseText, fill: base.Inverse},
				{name: "accent", ink: base.Accent, fill: base.Background},
			} {
				if ratio := contrastRatio(pair.ink, pair.fill); ratio < 4.5 {
					t.Errorf("%s contrast = %.2f:1, want at least 4.5:1", pair.name, ratio)
				}
			}
			for _, fill := range []struct {
				name  string
				value ui.Color
			}{
				{name: "accent", value: base.Accent},
				{name: "accent hover", value: base.AccentHover},
				{name: "accent pressed", value: base.AccentPressed},
			} {
				if ratio := contrastRatio(base.AccentText, fill.value); ratio < 4.5 {
					t.Errorf("%s state contrast = %.2f:1, want at least 4.5:1", fill.name, ratio)
				}
			}
			if base.Inverse == base.Background {
				t.Error("inverse feedback has no surface of its own")
			}
		})
	}
}

func TestGitHubMarkdownRoles(t *testing.T) {
	for _, base := range []*ui.Theme{Light(), Dark()} {
		md := Markdown(base)
		if md.Font != UIFont() || md.FontSize != 16 {
			t.Errorf("document type = %q/%v", md.Font, md.FontSize)
		}
		if md.CodeBlockRadius != RadiusMedium {
			t.Errorf("code block radius = %v, want %v", md.CodeBlockRadius, RadiusMedium)
		}
		if md.CodeColors == nil {
			t.Error("Markdown code has no GitHub syntax theme")
		}
		if md.TableHeader == (ui.Color{}) || md.TableStripe == (ui.Color{}) {
			t.Error("Markdown tables have no tonal header and stripe")
		}
		if md.Headings[0].Size != 2 || md.Headings[5].Size != 0.85 {
			t.Errorf("heading scale = %v … %v", md.Headings[0].Size, md.Headings[5].Size)
		}
		if !md.Headings[0].Rule || !md.Headings[1].Rule {
			t.Error("GitHub headings one and two have no bottom rule")
		}
	}
}

func TestUIFontAppliesToInterfaceAndMarkdown(t *testing.T) {
	old := UIFont()
	t.Cleanup(func() { SetUIFont(old) })
	SetUIFont("Test Sans")
	for _, base := range []*ui.Theme{Light(), Dark()} {
		if base.Font != "Test Sans" {
			t.Errorf("interface font = %q, want Test Sans", base.Font)
		}
		if md := Markdown(base); md.Font != "Test Sans" {
			t.Errorf("Markdown font = %q, want Test Sans", md.Font)
		}
	}
	SetUIFont("")
	if Light().Font != "" {
		t.Error("clearing the font did not return to the system sans")
	}
}

func TestTabStripSeparatesTheChosenTab(t *testing.T) {
	// The tab shown is drawn on the page's canvas, so the strip it stands on
	// must be another colour for the choice to be visible at all.
	for _, dark := range []bool{false, true} {
		th := For(dark)
		strip := TabStrip(th)
		if strip == th.Background {
			t.Errorf("dark=%v: the tab strip is the page's own colour", dark)
		}
	}
}
