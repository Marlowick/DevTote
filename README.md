# DevTote

DevTote is an offline-first, keyboard-first desktop toolbox for developers. It
combines text and JSON editing, diffs, notes, conversion, jq, curl, diagrams,
and QR codes in one native window. It uses [mygo](https://github.com/egoist/mygo)
and a shared GitHub-style light/dark theme—no webview and no frontend build.

## Screenshots

<table>
  <tr>
    <td width="50%">
      <img src="docs/screenshots/editor.png" alt="DevTote Markdown editor with source and live preview side by side">
      <br><sub>Markdown source and live preview</sub>
    </td>
    <td width="50%">
      <img src="docs/screenshots/tools.png" alt="DevTote JSON editor with the regex panel showing aggregated matches">
      <br><sub>Regex panel beside a JSON document</sub>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="docs/screenshots/palette.png" alt="DevTote command palette searching for JSON commands">
      <br><sub>Command palette</sub>
    </td>
    <td width="50%">
      <img src="docs/screenshots/notes.png" alt="DevTote notes notebook showing the built-in Notebook guide tutorial">
      <br><sub>Notes notebook and built-in tutorials</sub>
    </td>
  </tr>
  <tr>
    <td colspan="2" align="center">
      <img src="docs/screenshots/settings.png" alt="DevTote settings page with appearance, notes, JQ and regex presets, optional programs and settings file" width="720">
      <br><sub>Settings: appearance, notes, JQ and regex presets, optional programs and settings file</sub>
    </td>
  </tr>
</table>

## Features

- **Editors:** Plain, JSON, Markdown, and line-oriented Calc modes.
- **Compare:** typed text, open tabs, and files; preview a unified diff.
- **Transform:** Base64, URL parsing/encoding, data conversion, and timestamps.
- **Query and request:** jq filters and a Go-regexp match panel, each with
  recipes and a persisted history of its last ten runs; an explicit-send curl
  panel.
- **Visualize:** Mermaid, PlantUML, and QR output with explicit run controls.
- **Notes:** Markdown notes with tags, backlinks, pasted-image attachments,
  notebook navigation, tag/title/text search with regular expressions, and
  confirmed deletion. Mermaid and PlantUML fences render as they scroll into
  view. Your own notes, read from your notes folder, render straight away; a
  Markdown file from anywhere else renders only after you allow it for that
  document, and the question comes again when its text changes. The tutorials are compiled into the app and opened from **Help**, in
  the interface language, without writing anything into your notes folder;
  the folder for your own notes is asked for the first time notes are used.
- **Tool discovery:** a native **Tools** menu shows the current editor's panels;
  the command palette adds stable shortcuts, useful categories, and English/Chinese
  aliases searchable in either interface language.
- **Data safety:** atomic saves, preserved file permissions, and one shared
  Save/Cancel/Don't Save flow for tab close, Close All, window close, and Quit.
- **Work continuity:** the files open at quit reopen on the next run, unsaved
  text is kept as a draft, and a file changed by another program asks whether
  to reload, keep, or compare.

## Plugins

Language modes and tools are mounted through `internal/plugin`. The core
build's set lives in `internal/plugins/core.go`: one plugin for each editor
mode, plus the diff, time, and notes plugins. A plugin registers a tool
descriptor, its tab factory, and, for language modes, the mode picker's
title and description. The workspace registry, New menus, mode picker, and
command palette all read the mounted set.

This is compile-time wiring, not a dynamic shared library. `app.Options.Plugins`
can replace the core list for another product build; `Options.DefaultTool`
names the stable default tab, and a custom set without Plain must set it.
A new core tool is one more plugin in that list rather than a switch in the
shell.

Plugins cover registration and tab construction, not every lifecycle. Diff,
Notes, and the editor still have explicit shell bindings for file pickers,
indexes, settings, and shortcuts.

## Build and run

DevTote depends on `github.com/egoist/mygo v0.11.1` from the Go module proxy.
There is no local `replace`, no source checkout beside the repository, and no
code generation, Node.js, or frontend install.

Requirements:

- Go **1.27.5** or a compatible newer release. With Go toolchain auto-selection
  enabled, the declared toolchain can be downloaded automatically.
- A desktop platform supported by mygo. The development host is macOS;
  Linux and Windows receive cross-platform compile/vet checks, but release
  runtime behavior must also be exercised on each target.

```sh
git clone https://github.com/Marlowick/DevTote.git
cd DevTote
GOWORK=off go run ./cmd/devtote
```

On Windows PowerShell, use `$env:GOWORK = "off"; go run ./cmd/devtote`.

Build a binary:

```sh
make build                 # writes ./devtote
make dmg                   # writes dist/darwin-arm64/devtote-<version>-<arch>.dmg
# or
GOWORK=off go build -trimpath -o devtote ./cmd/devtote
```

Build the macOS app bundle and disk image (macOS only; needs Xcode's
command line tools for `hdiutil` and `codesign`):

```sh
GOWORK=off go run github.com/egoist/mygo/cmd/mygo@v0.11.1 build
# dist/darwin-arm64/DevTote.app
# dist/darwin-arm64/devtote-0.2.4-arm64.dmg
```

`mygo.json` names the bundle identifier, version, icon, output directory, and
the document types the app opens (`.txt`, `.json`, `.md`, `.toml`, `.yaml`,
`.csv`, `.diff`, …), which is what lets the Finder offer DevTote for them. A build without `macos.signingIdentity` is ad-hoc signed, which
runs on the machine that built it; shipping outside the Mac App Store needs a
Developer ID identity and notarization.

### Command line

```sh
devtote                               # open the window
devtote a.txt b.txt                   # open files in tabs
devtote diff a.txt b.txt              # compare two files
diff -u a.txt b.txt | devtote diff    # preview a unified diff from stdin
devtote --help                        # print usage and exit
devtote --version                     # print the version and exit
```

During development, replace `devtote` with `go run ./cmd/devtote`.

## Optional helper programs

Core editing, conversion, diff, notes, and Calc work without external tools.
Install only the helpers you use:

| Feature | Default executable | Package |
| --- | --- | --- |
| jq | `jq` | `jq` |
| Mermaid | `mmdc` | `@mermaid-js/mermaid-cli` through npm |
| PlantUML | `plantuml` | `plantuml`, plus a compatible Java runtime |
| QR | `qrencode` | `qrencode` |

Package-manager examples:

```sh
# macOS (Homebrew)
brew install jq qrencode plantuml

# Debian/Ubuntu
sudo apt-get install jq qrencode plantuml

# Windows (Scoop)
scoop install jq qrencode plantuml

# Mermaid on every platform
npm install -g @mermaid-js/mermaid-cli
```

The curl panel uses Go's HTTP implementation; it does not require a `curl`
executable. Helpers must be on `PATH`, or their absolute paths can be set in
`settings.json`:

```json
{
  "theme": "system",
  "font": "Inter",
  "notesDir": "/path/to/your/notes",
  "commands": {
    "qr": "/opt/homebrew/bin/qrencode",
    "mermaid": "/opt/homebrew/bin/mmdc",
    "plantuml": "/opt/plantuml/bin/plantuml"
  },
  "jqRecipes": [
    { "expr": ".items[] | .id", "say": "All item IDs" },
    { "expr": "map(select(.enabled)) | length", "say": "Count enabled items" }
  ],
  "regexRecipes": [
    { "expr": "\\bTODO\\b", "flags": "i", "say": "TODO markers" }
  ]
}
```

DevTote stores `settings.json` in its platform user-data directory. Open
**Settings** (**Cmd/Ctrl+,**); its **Settings file** section reveals
`settings.json` and reloads it after edits. If the file cannot be read, a
persistent notification names the error and these recovery steps. Paths for
optional helper programs can also be chosen directly in **Settings → Optional
programs**. Set `notesDir` to choose where notes are read and created; existing
files are not moved automatically.
**Help → DevTote user guide** opens the embedded tutorial offline. Recent
files, jq history, and regex history each retain at most ten
entries, separately, across restarts. User recipes are displayed verbatim.
The regex panel takes `i`, `m`, `s`, and `U` flags, aggregates equal matches
with their counts, and sorts them by text or count in either direction. Its
`?` button opens a short Go regexp guide.

## Notes

Notes are Markdown files in the notes folder. **New note** creates one,
opens its source, and adds it to the notebook when saved. **Cmd/Ctrl+Shift+N** searches
tags, titles, and prose; words separated by spaces must all match, quotes keep
a phrase, `-` leaves a word out, `tag:`, `title:`, and `body:` narrow the
field, and a word between slashes is a case-insensitive regular expression.
A note's footer lists the notes that link to it.

While a note's source is open, **Cmd/Ctrl+V** with an image on the clipboard
writes it to `attachments/YYYY-MM-DD/` and inserts a relative image link.
Deleting a note asks first and names the notes that link to it. Tutorial notes
for Markdown, Mermaid, PlantUML, and the notebook are compiled into the app and
opened by **Help → Open the tutorials**, in the interface language, as cards
that are never written to the notes folder. Notes an earlier release seeded
there are removed when they are still untouched; edited notes and your own
files are kept.

## Language, theme, and commands

Choose **View → Language → Follow system**, **English**, or **简体中文**.
The choice is persisted by mygo. Changing language updates menus, commands,
panels, empty states, and accessibility copy without renaming stable command
IDs or changing shortcuts.

Choose **View → Theme → Follow system**, **Light**, or **Dark**. The choice
is saved in `settings.json` as `theme`; **Follow system** keeps the window in
step with the desktop appearance. The interface and Markdown follow GitHub's
Primer look: system type, canvas and border roles, compact rounded controls,
and gutter-style Markdown. See [`docs/GITHUB_STYLE.md`](docs/GITHUB_STYLE.md)
for the color, type, shape, and component rules.

The interface uses the platform's system sans by default. Choose
**View → Choose interface font…** to pick an installed family, or set `font`
in `settings.json`; an empty value uses the system font. Markdown follows the
same family, while code blocks and the editor stay monospaced. A missing
family falls back to the platform's font, and CJK glyphs use the platform's
CJK fallback.

The menu bar follows the platform's conventions: the application menu (About,
Settings), **File**, **Edit**, **View**, **Tools**, **Notes**, **Window**, and **Help**.
The application menu’s **Settings…** (**Cmd/Ctrl+,**) opens a settings tab that
shows the appearance, the interface font, the notes folder, the JQ and regex
presets, the optional programs and the settings file in one place; each
change is written to `settings.json` as it is made. Help holds the user guide, tutorials, and
keyboard shortcuts, not preferences. The File menu creates text, JSON, Markdown, and Calc tabs directly. **Cmd/Ctrl+N**
always creates a plain text file; **Ctrl+Option+Cmd+N** on macOS
(**Ctrl+Alt+N** elsewhere) opens the top command menu to choose Plain, JSON,
Markdown, or Calc. File and tab commands live in
their menus and shortcuts rather than the palette.

The palette groups its remaining commands into **Tools, Editor, Compare,
Notes, and Application**. Editor commands name their mode where it matters:
**JSON: Format**, **JSON: Minify**, **Markdown: Preview**, **Markdown: Split
preview**, and **Tools: jq** are examples. While an editor is shown, the
palette also offers **Editor: Change language mode…**, which opens a picker for
Plain text, JSON, Markdown, or Calc. Type either an English or Chinese alias
regardless of the selected interface language.

Common tasks have direct menu entries as well: **Tools → Base64** opens the
encoder beside the current editor, **View → Open comparison page** starts a comparison,
and **Notes → New note** creates a note. Available editor panels appear under
**Tools**, so they can be browsed without knowing their palette aliases.

Common shortcuts:

| Shortcut | Action |
| --- | --- |
| `Cmd/Ctrl+K` | Command palette |
| `Cmd/Ctrl+N` | New plain text file |
| `Ctrl+Option+Cmd+N` / `Ctrl+Alt+N` | New file from an editor mode |
| `Cmd/Ctrl+T` | New tab |
| `Cmd/Ctrl+O` | Open file |
| `Cmd/Ctrl+S` / `Cmd/Ctrl+Shift+S` | Save / Save As |
| `Cmd/Ctrl+W` | Close tab |
| `Cmd/Ctrl+Shift+N` | Search notes |
| `Cmd/Ctrl+Enter` | Run the current panel action |
| `Ctrl+Tab` / `Ctrl+Shift+Tab` | Next / previous tab |
| `Cmd/Ctrl+Q` | Quit through the unsaved-change flow |

## Security and privacy

DevTote has no telemetry. Local documents stay local unless an explicit action
sends or opens something externally, such as curl Send, a confirmed notes
link, or a document renderer with its own behavior.

**DevTote is not a sandbox.** A Markdown diagram block runs its local renderer
when it scrolls into view; allowing an untrusted document can therefore start
`mmdc` or `plantuml` with the document's source. Editor files, Diff file inputs,
and piped CLI input are limited to 32 MiB. Helpers
have deadlines, output/image limits, and tab-scoped cancellation;
Darwin/Linux helpers use process groups. PlantUML document
includes are restricted with its `SANDBOX` profile, but the Java renderer is
not sandboxed by DevTote. Windows cannot currently guarantee descendant cleanup.
Read [`SECURITY.md`](SECURITY.md) before processing untrusted content or
configuring executable paths.

## Development and verification

```sh
make test                  # DevTote race tests
make vet                   # host, Linux, and Windows vet
make lint                  # pinned golangci-lint checks
make vuln                  # pinned govulncheck scan
make fmt                   # format DevTote sources
GOWORK=off go test ./...
GOWORK=off go build ./cmd/devtote

# Exercise installed jq, Mermaid, PlantUML, and QR programs when available:
DEVTOTE_INTEGRATION=1 GOWORK=off go test -v \
  ./internal/core/diagram ./internal/tools/editor/jq ./internal/tools/editor/qr \
  -run TestReal -count=1

```
See [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) for module boundaries,
localization identity, lifecycle, and the mygo dependency. **Help** holds the
user guide, a keyboard list built from the commands, and the optional programs
the tools use.

## License

DevTote is available under the [MIT License](LICENSE). The mygo framework
and Go dependencies retain their own licenses; see
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md). DevTote's interface icons
are original drawings, and the optional external helper programs are not
distributed with DevTote.
