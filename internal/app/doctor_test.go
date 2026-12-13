package app

import "testing"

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
