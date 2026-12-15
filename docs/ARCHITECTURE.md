# Architecture

DevTote is a native Go desktop application. It does not embed a webview and has
no frontend asset build.

## Layering at a glance

The layers point in one direction: the shell knows the plugins, plugins know
the tools, and the tools know the shared contracts and the foundation. A tool
never imports the shell; the shell owns the behavior around a tab.

```mermaid
flowchart TB
    subgraph Entry["Process"]
        CMD["cmd/devtote<br/>main + CLI input"]
    end

    subgraph Shell["Application shell"]
        APP["internal/app<br/>window · menus · palette · lifecycle"]
    end

    subgraph Composition["Composition"]
        CORE["internal/plugins<br/>core plugin list"]
    end

    subgraph Tools["Tools and views"]
        EDITOR["internal/tools/editor<br/>modes · half-screen panels"]
        DIFF["internal/tools/diff"]
        NOTES["internal/tools/notes"]
        TIME["internal/tools/timeconv"]
    end

    subgraph Contracts["Shared contracts"]
        HOST["internal/plugin<br/>Plugin · Host · Mode · Tool"]
        TOOL["internal/tool<br/>descriptors · categories · stable IDs"]
        WS["internal/workspace<br/>tabs · registry · tab bar"]
    end

    subgraph Foundation["Foundation"]
        COREUTIL["internal/core<br/>parsing · conversion · bounded I/O adapters"]
        UI["internal/ui<br/>theme · components"]
        L10N["internal/l10n"]
        MYGO["mygo<br/>native UI framework"]
    end

    CMD --> APP
    APP --> CORE
    APP --> EDITOR
    APP --> DIFF
    APP --> NOTES
    APP --> TIME
    APP --> HOST
    CORE --> HOST
    CORE --> EDITOR
    CORE --> DIFF
    CORE --> NOTES
    CORE --> TIME
    EDITOR --> HOST
    DIFF --> HOST
    NOTES --> HOST
    TIME --> HOST
    HOST --> TOOL
    HOST --> WS
    HOST --> MYGO
    TOOL --> WS
    TOOL --> L10N
    EDITOR --> TOOL
    EDITOR --> WS
    DIFF --> WS
    NOTES --> WS
    TIME --> WS
    EDITOR --> COREUTIL
    DIFF --> COREUTIL
    NOTES --> COREUTIL
    TIME --> COREUTIL
    EDITOR --> UI
    DIFF --> UI
    NOTES --> UI
    TIME --> UI
    APP --> UI
    APP --> L10N
    EDITOR --> L10N
    DIFF --> L10N
    NOTES --> L10N
    TIME --> L10N
    WS --> UI
    WS --> L10N
    UI --> L10N
    UI --> MYGO
```

The directory map beside the layers:

```text
cmd/devtote/                 process entry point and startup options
internal/app/             window, native menus, commands, dialogs, lifecycle
internal/workspace/       tab collection and tab bar; independent of tools
internal/plugin/          mounting point for language modes and tools
internal/plugins/         the core plugin set this build mounts
internal/tool/            stable tool and command-category metadata
internal/l10n/            embedded English and Simplified Chinese catalogs
internal/side/            typed, tab, and file inputs for comparisons
internal/tools/editor/    Plain, JSON, Markdown, and Calc editor
internal/tools/diff/      comparison UI
internal/tools/notes/     notes index, notebook, editor, and search
internal/tools/timeconv/  time conversion
internal/core/            deterministic logic, settings, bounded I/O adapters
internal/ui/theme/        shared GitHub-style light/dark theme
internal/ui/components/   shared panels, sections, fields, and cards
```

`internal/workspace` does not know concrete tools. `internal/tools/*` do not
know the application shell. Each tool package exposes a `Plugin` that mounts
its metadata and factory on `internal/plugin.Host`; `internal/plugins`
lists the core set, and `internal/app` mounts that list. Deterministic
parsing and conversion live in `internal/core`; file, process and clock
side effects are kept in narrow adapters such as `fileio`, `shell` and
`diagram`, so the domain pieces can be tested without a window.

## Plugins: modes and tools

The editor's language modes and the tools opened in tabs are mounted by
plugins. A plugin implements `plugin.Plugin`: it is named, and its `Mount`
registers editor modes and tools on a `plugin.Host`. A mode carries its
picker title and description, the tool descriptor used by the tabs and
menus, and its tab factory. A tool carries a tool descriptor and its factory.

The shell reads the mounted list for everything it builds: the workspace
registry, New menus, the mode picker, the command palette, the default tool, and
tab identity. Adding a core tool means adding a plugin to
`internal/plugins/core.go`; a build with another product can mount another
list. This is compile-time wiring, not a dynamic shared library, so a plugin
is tested and versioned with the app.

Modes precede tools in mount order. The default tool is the stable ID
`tool.Plain` unless `Options.DefaultTool` names another; a default that was
not mounted is a startup error, so reordering plugins cannot silently change
which tab opens. `plugin.Host` refuses duplicate names, which proves unique
identity; mounted descriptor/factory pairs are also opened by name in tests,
because uniqueness alone cannot prove that the two mean the same thing.

### Mounting and publication

```mermaid
sequenceDiagram
    autonumber
    participant Main as cmd/devtote
    participant App as internal/app
    participant Plugins as plugins.Core
    participant Host as plugin.Host
    participant Plugin as one tool plugin
    participant Registry as workspace.Registry
    participant UI as menus / palette / picker

    Main->>App: New(Options)
    App->>Plugins: Core()
    Plugins-->>App: []plugin.Plugin
    App->>Host: plugin.Mount(workspace, bindings, plugins...)
    loop every plugin, in mount order
        Host->>Plugin: Mount(host)
        Plugin->>Host: AddMode / AddTool
        Host->>Host: reject duplicate name
    end
    App->>Host: Tools()
    App->>Host: Modes()
    App->>Host: Factories()
    App->>Registry: Bind(factories)
    App->>UI: descriptors + mode metadata
    Registry-->>App: tab factories by stable name
```

`Host` keeps modes and tools separately, then publishes three views:

- **Modes** drive the mode picker and New File entries, with their picker
  titles and descriptions.
- **Descriptors** become the immutable `tool.Set`: menu items, palette items,
  the default tool, and tab identity.
- **Factories** fill the workspace registry, so a tab is made by its stable
  name rather than by a switch in the shell.

A nil `Options.Plugins` mounts `plugins.Core()`. A non-nil empty list mounts
nothing and is a configuration error; the app refuses to start without a
default tool. The default is resolved by stable ID, not by mount position.

### What is not a plugin

Plugins cover registration and tab construction, not every tool lifecycle.
Diff needs the shell's tab reader and file picker; Notes needs the index,
notebook callbacks and save flow; the editor needs settings, reload hooks
and app-owned shortcuts. These remain explicit bindings in `internal/app`.
A simple tab tool needs only a plugin; a tool that integrates with the shell
may still require a small app change. A general `OnOpen`/`OnRestore` hook is
deliberately not introduced until the bindings show a repeated shape.

Stable tool IDs are tab identity and registry keys; they are not a
persisted-state compatibility promise.

### Command aggregation

The command palette is a second aggregation point, built on top of the
mounted descriptors:

```mermaid
flowchart LR
    MOUNT["mounted tool descriptors"] --> BASE["App.commands<br/>buildCommands"]
    BASE --> PAL["paletteCommands"]
    EDITOR["editor panels<br/>e.Panels()"] --> PAL
    ACTIONS["editor actions<br/>editorCommandItems"] --> PAL
    HIDE["hiddenFromPalette<br/>file and tab commands"] --> PAL
    RANK["tool.Category.Rank<br/>Tools · Editor · Compare · Notes · Application"] --> PAL
    PAL --> MENU["top command menu"]
    BASE --> NATIVE["native menus"]
    SET["tool.Set"] --> NATIVE
    MODES["App.modes"] --> PICKER["mode picker / New File"]
    PANELS["panelSpecs<br/>TriggerPalette"] --> EDITOR
    PANELS2["panelSpecs<br/>TriggerContextMenu"] --> CONTEXT["editor Tools submenu"]
    CONTEXT --> INPUT["selected text, or current editor"]
```

- Static tool commands come from descriptors; file and tab commands stay in
  menus and shortcuts, not the palette.
- Editor panel commands are dynamic: they depend on the shown editor and are
  ranked in the Editor/Tools group.
- Editor actions are filtered by mode and capability; commands that cannot
  act are hidden rather than shown disabled.
- Half-screen panels are a per-editor registry, not tabs: their palette and
  context entries read the same `panelSpecs`, while their input source is
  `panelInput` (whole editor or captured selection).

## Stable identity versus display copy

Command IDs, panel IDs, shortcuts, widget keys, enum values, filenames, and
note links are stable protocol/state values. They never change with the
interface language. `internal/l10n` supplies visible copy and bilingual
aliases. Both native menus and the command palette derive wording from the
same command metadata. Empty palette searches use stable category ordering;
nonempty searches retain fuzzy match-quality ranking and list virtualization.

Use `l10n.T`/`l10n.Tf` for UI text so ICU arguments are checked. Use
`l10n.Raw` only for literal samples whose braces and quotes are content.
User notes and user recipes are displayed verbatim, not translated or
rewritten on a locale change.

## UI ownership and helper lifetime

A tab owns the lifetime of work started from its panels. Background helpers
receive a tab-scoped `context.Context`; results return through a guarded UI
dispatch function. Closing a tab cancels work and causes queued late results
to be ignored. Application/window shutdown closes all remaining tabs.

Shared execution code enforces deadlines and bounded output. Diagram panels
and Markdown blocks use the same renderer implementation. Markdown diagram
state is source-keyed, rendered when it scrolls into view, and bounded by a
per-tab LRU.
Image decode limits are centralized in mygo so compressed-byte checks are not
mistaken for decoded-dimension checks.

## Half-screen tools

The tools an editor opens beside its text are described by one table in
`internal/tools/editor/panels.go`: each tool's stable name, the modes it is
available in, and whether its command appears in the command palette, the
editor context menu, or both. Adding a tool entry point means adding it to
that table rather than to separate palette and menu lists.

The command palette opens a tool on the current editor. The context menu's
single Tools submenu opens it on the selected text when there is a
selection, and on the current editor otherwise. The panel heading names that
input source. A tool that writes back, such as the URL editor, replaces the
captured selection rather than the whole document.

## Commands, capabilities, and work continuity

The palette lists every command, file and tab commands included, sorted after
the tools: a keyboard-first app that hides Open or Save Tab behind a chord
makes them discoverable only by memory. One command ID runs one behavior;
`tab.new`, Cmd+T, the palette row and the menu all open a plain editor.

Language modes declare capabilities (`text`, `json`, `structured`,
`markdown`, `preview`, `diagrams`, `calculation`) and tools declare what they
need, so a new mode takes the tools that fit it without a switch being taught
about it. A sheet of calculation is text but not a document, so tools opt out
of it.

Three things keep work from being lost:

- **Workspace restore** (`workspace.json`): the files that were open, their
  modes and the active tab. Paths are stored, never text; a file that has
  gone is skipped.
- **Drafts** (`drafts/`): the unsaved text of an open editor is written when
  the window closes, owner-readable, bounded to 1 MiB a document, and laid
  back over the file on the next run as a dirty tab. Saving drops it.
- **Outside changes**: a tab remembers the size and modification time of its
  file as it last read or wrote it, and a check compares them; a change made
  elsewhere asks whether to reload from disk, keep this version, or compare.

Tool results carry one row — Copy, Save as…, Replace input — where the last
is offered only by a tool that writes back. A write-back into a captured
selection checks the buffer version first: unchanged replaces in place, a
still-unique occurrence replaces there and says where, and an ambiguous one is
refused with the answer left in the panel to copy.

The JQ and regex presets are edited in **Settings → JQ presets / Regex
presets**; they are stored in `settings.json` as `jqRecipes` and `regexRecipes`
and applied to open panels immediately. The optional programs are listed in
**Settings → Optional programs**, which probes each and shows the install
command when one is missing. Preferences and program setup live on the
Settings page; Help holds the guide, tutorials and keyboard shortcuts.

## Document types

`mygo.json` declares `fileAssociations`, which the bundle turns into
`CFBundleDocumentTypes`: without it macOS offers the app for no document at
all, and a double-clicked `.json` or `.md` cannot open. Files the system hands
the app arrive through `mygo.App.OnOpenFile` rather than argv, so a running
window opens them too; `watchOpenFiles` registers that once and drops it when
the window closes. A file dropped on the window is taken by the window
(`Window.OnFileDrop`), not by an element: the elements that would take it ask
for the pointer every frame, and an overlay drawn to say "drop here" changes
which of them is under the pointer — which flickers, and can swallow the drop. The command line stays the other way in (`openPath`), and
both go through the same tab.

## Menu bar

`installMenu` builds the menu in the platform's order — the application menu,
File, Edit, View, Notes, Window, Help — each from its own builder
(`appMenu`, `fileMenu`, `editMenu`, `viewMenu`, `notesMenu`, `helpMenu`). The
application menu takes the app's own name and carries About, Settings and the
platform roles; File makes, opens and writes documents; View holds what shows
of the work plus appearance, language and font; Notes is a menu rather than a
submenu of File; Help holds the guide, the shortcuts, the optional programs
and the settings file. Every entry reuses a stable command ID, so the menu,
the palette and the shortcuts stay one behavior. About opens its own window
(`about.go`) with the name, version, license and framework, since a bare role
panel says nothing about the app.

## Settings page

`internal/app/settingspage.go` is a tab of the shell's own: the workspace
registry gets it from `App.settingsPageFactory`, so it opens, restores and
closes like any other tab. It groups the choices — appearance, interface font,
notes folder, optional programs, and the settings file — and writes each
through the same store calls the menus use, so a page change and a menu change
cannot disagree.

## Notes folder and help

`settings.Settings.NotesDir` is the persisted notes source. **Notes →
Choose notes folder…** opens a native directory picker and writes the chosen
path to `settings.json`. Nothing reads the notes folder at startup: the first
use of the notebook or of notes search asks for a folder, and the answer is
remembered. Relative paths are resolved beside the settings file. Switching
folders reindexes and resets the notebook's reading trail, refuses while an
unsaved note is open, and never moves existing files. No folder is seeded: a
folder holds only notes its owner wrote.

**Help → DevTote user guide** renders the embedded Markdown guides offline.
`internal/app/help/guide_en.md` and `guide_zh-Hans.md` are selected by the
current locale and shown in a scrollable dialog.

## Built-in tutorials

The tutorial notes and the drawings they show are ordinary files under
`internal/app/help/guides/`, compiled into the binary with `go:embed`
(`help.All(locale)` and `help.Drawings()`). **Help → Open the tutorials** opens
them as notebook cards under `guide:` pseudo-paths, read-only and outside the
notes folder. `internal/tools/notes/samples/` keeps the copies an earlier
release wrote into the notes folder, so that `notes.RemoveSamples` can delete
them when they are still untouched; the catalogs keep the localized strings
those files were seeded with, as the exact-match baselines for that removal.

## Icons

Interface drawings are original line art in `internal/ui/icons/assets/`,
embedded with `go:embed` by `internal/ui/icons`. The app icon is `a grid of
tools`: its editable SVG and the embedded PNG sit in `internal/app/assets/`,
and the PNG is set on the window and the native Dock. The icons use a
24-by-24 canvas,
round strokes, and `currentColor`, so the surrounding control chooses size
and ink. No third-party icon paths are copied into the source package; the
one bundled sample mark is DevTote's own drawing too.

## Save and close paths

A document is marked saved only after its file is successfully written.
Single-tab close, Close All, native window close, and Quit share one
unsaved-change flow. Save, Cancel, and Don't Save have distinct outcomes;
Save As handles a document without a path; dialog/save failures abort the
flow. Only a second explicitly confirmed native close may bypass the close
guard. Operating-system session termination is not treated as cancellable.

## mygo dependency

DevTote uses `github.com/egoist/mygo v0.11.1` from the Go module proxy. There is
no `replace` and no vendored source. Behavior that used to be local to the
framework is owned here instead: palette categories are folded into item
details and ordering, the notes palette searches and ranks in the app, the
note editor takes Cmd+V through the editor's input hook, and the embedded
locale catalogs are read literally by `internal/l10n`. The source package
keeps its own MIT notice and `THIRD_PARTY_NOTICES.md`; third-party texts are
carried by the upstream modules, and a vendored or binary release reviews
those notices separately.
