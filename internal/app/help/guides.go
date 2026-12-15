package help

import (
	"embed"
	"strings"
)

// The tutorials that ship with the app, in the language of the interface: a
// Chinese interface reads the Chinese guides, anything else the English ones.
// They are read from the program and shown in the notebook's reading view, so
// that they are never written into the person's notes folder.
//
//go:embed guides/*.md guides/zh-Hans/*.md guides/assets/*
var guides embed.FS

// Guide is one tutorial: the file name it would have in a notes folder, and
// its text.
type Guide struct {
	File string
	Text string
}

// names are the tutorials, in the order the notebook guide links to them.
var names = []string{
	"notebook-guide.md",
	"markdown-guide.md",
	"mermaid-guide.md",
	"plantuml-guide.md",
}

// All returns the tutorials of locale, in that order.
func All(locale string) []Guide {
	directory := "guides"
	if strings.HasPrefix(strings.ToLower(locale), "zh") {
		directory = "guides/zh-Hans"
	}
	out := make([]Guide, 0, len(names))
	for _, name := range names {
		data, err := guides.ReadFile(directory + "/" + name)
		if err != nil {
			continue
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		out = append(out, Guide{File: name, Text: text})
	}
	return out
}

// Drawings returns the picture the tutorials show, which a guide's Markdown
// links to by its relative path.
func Drawings() (file string, data []byte) {
	data, err := guides.ReadFile("guides/assets/devtote-mark.svg")
	if err != nil {
		return "", nil
	}
	return "assets/devtote-mark.svg", data
}
