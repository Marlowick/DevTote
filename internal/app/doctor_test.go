package app

import (
	"errors"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/shell"
	"github.com/Marlowick/DevTote/internal/tools/editor/qr"
	"github.com/Marlowick/DevTote/internal/ui/theme"
)

func TestInstallCommandMatchesThePlatform(t *testing.T) {
	tests := []struct {
		name string
		goos string
		key  string
		want string
	}{
		{name: "macOS jq", goos: "darwin", key: "jq", want: "brew install jq"},
		{name: "Linux jq", goos: "linux", key: "jq", want: "sudo apt-get install jq"},
		{name: "Linux QR", goos: "linux", key: "qr", want: "sudo apt-get install qrencode"},
		{name: "Linux PlantUML", goos: "linux", key: "plantuml", want: "sudo apt-get install plantuml"},
		{name: "Windows jq", goos: "windows", key: "jq", want: "scoop install jq"},
		{name: "Windows QR", goos: "windows", key: "qr", want: "scoop install qrencode"},
		{name: "Windows PlantUML", goos: "windows", key: "plantuml", want: "scoop install plantuml"},
		{name: "Mermaid uses npm", goos: "windows", key: "mermaid", want: "npm install -g @mermaid-js/mermaid-cli"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := installCommand(test.goos, test.key); got != test.want {
				t.Errorf("installCommand(%q, %q) = %q, want %q", test.goos, test.key, got, test.want)
			}
		})
	}
}

func TestHelperStateTextCoversCheckingFailedAndReady(t *testing.T) {
	th := theme.For(false)
	if got, _ := helperStateText(th, shell.Probe{}, false); got != l10nText("help.helpers.checking") {
		t.Errorf("unanswered probe = %q, want checking", got)
	}
	if got, _ := helperStateText(th, shell.Probe{}, true); got != l10nText("help.helpers.missing") {
		t.Errorf("missing probe = %q", got)
	}
	if got, _ := helperStateText(th, shell.Probe{Path: "/bin/x", VersionErr: errors.New("no java")}, true); got != l10nText("help.helpers.failed") {
		t.Errorf("failed probe = %q", got)
	}
	if got, _ := helperStateText(th, shell.Probe{Path: "/bin/x", Version: "1.0"}, true); got != l10nText("help.helpers.ready") {
		t.Errorf("ready probe = %q", got)
	}
}

func TestApplyCommandPathCanBeCleared(t *testing.T) {
	oldQr := qr.Command
	t.Cleanup(func() { qr.Command = oldQr })
	applyCommands(map[string]string{"qr": "/custom/qrencode"})
	if qr.Command != "/custom/qrencode" {
		t.Fatalf("qr command = %q", qr.Command)
	}
	applyCommands(nil)
	if qr.Command != "qrencode" {
		t.Fatalf("cleared qr command = %q, want default", qr.Command)
	}
}
