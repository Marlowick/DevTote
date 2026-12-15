// Package diagram draws Mermaid and PlantUML source with explicitly chosen
// local programs. It does not provide a sandbox for untrusted diagram source.
package diagram

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Marlowick/DevTote/internal/core/fileio"
	"github.com/Marlowick/DevTote/internal/core/shell"
)

// Language names a diagram's kind, as a fenced code block names it.
type Language string

const (
	Mermaid  Language = "mermaid"
	PlantUML Language = "plantuml"
)

// Commands are the programs used to render each language. Settings replace
// these only with paths chosen by the user. A render task snapshots the
// program it needs before it starts and carries it explicitly, so these are
// read on the UI thread rather than by a running task.
var Commands = map[Language]string{
	Mermaid:  "mmdc",
	PlantUML: "plantuml",
}

// commandKey carries one language's chosen program in a context, for a
// renderer that starts with the command already snapshotted.
type commandKey struct{ lang Language }

// WithCommand returns ctx carrying command for lang. It lets a caller pass
// the executable chosen when a task was scheduled without racing the shared
// Commands map when the task runs.
func WithCommand(ctx context.Context, lang Language, command string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, commandKey{lang: lang}, command)
}

func commandFrom(ctx context.Context, lang Language) (string, bool) {
	if ctx == nil {
		return "", false
	}
	command, ok := ctx.Value(commandKey{lang: lang}).(string)
	return command, ok
}

const (
	// Timeout bounds one renderer invocation.
	Timeout = 30 * time.Second
	// MaxSourceSize bounds source passed to an external renderer.
	MaxSourceSize = 1 << 20 // 1 MiB
	// MaxImageSize bounds a generated image read back into the process.
	MaxImageSize = 16 << 20 // 16 MiB
)

// Style selects presentation supported by the external renderer.
type Style struct {
	Theme      string
	Background string
	// PlantUSVG selects SVG instead of PNG for PlantUML. Mermaid is always PNG.
	PlantUSVG bool
}

// Error retains the renderer's diagnostic for troubleshooting.
type Error struct {
	Language Language
	Said     string
	// Missing reports that the configured renderer program was not found.
	Missing bool
}

func (e *Error) Error() string { return string(e.Language) + ": " + e.Said }

// Draw renders with the default Markdown preview style.
func Draw(ctx context.Context, lang Language, source string) ([]byte, error) {
	return DrawStyled(ctx, lang, source, Style{PlantUSVG: true})
}

// DrawStyled renders one diagram with bounded source, process output and image
// size. A task scheduled with WithCommand uses that snapshot; otherwise it
// reads the current choice from Commands. It blocks and therefore belongs on
// a goroutine in UI code.
func DrawStyled(ctx context.Context, lang Language, source string, style Style) ([]byte, error) {
	command, ok := commandFrom(ctx, lang)
	if !ok {
		command = Commands[lang]
	}
	return Render(ctx, lang, source, command, style)
}

// Render is DrawStyled with an explicit executable, used by panels whose
// command setting predates the shared renderer.
func Render(ctx context.Context, lang Language, source, command string, style Style) ([]byte, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, &Error{Language: lang, Said: "the diagram is empty"}
	}
	if len(source) > MaxSourceSize {
		return nil, &Error{Language: lang, Said: fmt.Sprintf("source exceeds %d bytes", MaxSourceSize)}
	}
	if command == "" {
		return nil, &Error{Language: lang, Said: "no program draws it"}
	}
	dir, err := os.MkdirTemp("", "devtote-diagram-*")
	if err != nil {
		return nil, &Error{Language: lang, Said: err.Error()}
	}
	defer func() { _ = os.RemoveAll(dir) }()

	var in, out string
	var args []string
	switch lang {
	case Mermaid:
		in, out = filepath.Join(dir, "in.mmd"), filepath.Join(dir, "out.png")
		background := style.Background
		if background == "" {
			background = "transparent"
		}
		args = []string{"-i", in, "-o", out, "-b", background, "-s", "2"}
		if style.Theme != "" && style.Theme != "default" {
			args = append(args, "-t", style.Theme)
		}
	case PlantUML:
		in = filepath.Join(dir, "in.puml")
		format := "-tpng"
		out = filepath.Join(dir, "in.png")
		if style.PlantUSVG {
			format = "-tsvg"
			out = filepath.Join(dir, "in.svg")
		}
		// SANDBOX denies local-file and network includes. DevTote is not a
		// sandbox for the renderer itself, but it must not grant document
		// source ambient access to user files or remote endpoints.
		args = []string{"-DPLANTUML_SECURITY_PROFILE=SANDBOX", format, "-charset", "UTF-8"}
		if style.Theme != "" && style.Theme != "default" {
			args = append(args, "-theme", style.Theme)
		}
		args = append(args, in)
	default:
		return nil, &Error{Language: lang, Said: "no program draws it"}
	}
	if err := os.WriteFile(in, []byte(source), 0o600); err != nil {
		return nil, &Error{Language: lang, Said: err.Error()}
	}
	res, err := shell.Run(ctx, shell.Command{Name: command, Args: args, Timeout: Timeout})
	if err != nil {
		return nil, &Error{Language: lang, Said: err.Error(), Missing: errors.Is(err, shell.ErrNotFound)}
	}
	if !res.OK() {
		return nil, &Error{Language: lang, Said: strings.TrimSpace(res.Error())}
	}
	data, err := fileio.ReadFileLimited(out, MaxImageSize)
	if err != nil {
		return nil, &Error{Language: lang, Said: fmt.Sprintf("the program wrote no usable picture: %v", err)}
	}
	return data, nil
}
