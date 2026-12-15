# GitHub Style

DevTote follows GitHub's Primer design: a system sans, a canvas and border
system, compact rounded controls, and Markdown that reads like a repository
document.

## Canvas and color

The app uses Primer's light and dark roles:

- **Canvas default / subtle / inset**: page, cards, side navigation, toolbars,
  and fields.
- **Border default / muted**: boxes, separators, inputs, and menu edges.
- **Foreground default / muted**: body text and secondary text.
- **Accent**: links, selected navigation, primary actions, and focus.
- **Accent subtle**: selected rows, labels, and counts.
- **Danger, attention, success**: errors, warnings, and positive state.
- **Top bar**: a light canvas above the tab strip in the light appearance,
  and GitHub's quiet dark bar in the dark one, with a compact search field.
- **Inverse**: tooltips and transient feedback.

The light and dark schemes are defined once in `internal/ui/theme`; tool panels
ask for roles rather than carrying colors of their own.

## Type

DevTote defaults to the platform's system sans, as GitHub does, with the 14-DIP
body size that makes a developer tool dense enough to scan. A person can
choose an installed family from **View → Choose interface font…** or set the
`font` key in `settings.json`; an empty value restores the system sans.
Markdown follows the chosen family, while code stays monospaced. If a chosen
family lacks CJK glyphs or is not installed, the platform fallback supplies
them:

| Token | Size | Use |
| --- | --- | --- |
| `TextCaption` | 12 | tags, metadata, shortcut hints |
| `TextSmall` | 12 | labels, help copy, dense controls |
| `TextBody` | 14 | interface body and controls |
| `TextTitle` | 16 | sheet, card, and panel titles |
| `TextDisplay` | 20 | dialog titles and prominent headings |

The document Markdown theme (notes and Help) uses 16-DIP body copy with a
1.5 line height. Its heading scale runs from 32 DIPs at level one to 14 DIPs
at level six; levels one and two carry GitHub's bottom rule.

The editor's Markdown preview and split view use a compact variant of that
theme so the rendered text reads as the same document as its source: 14-DIP
body copy with a 1.45 line height, code at the editor's 13-DIP rhythm, a
tighter heading scale, and 8/16-DIP padding instead of the centered reading
measure. Source and preview keep the same left edge and top rhythm when
switching or sitting side by side.

## Shape and spacing

GitHub's compact scale is shared from `internal/ui/theme`:

- 6: buttons, fields, cards, menus, selected navigation rows
- 12: dialogs and overlays
- full: labels and count pills

Cards and panels are canvas inside a border, not tonal elevations. The header
is a light canvas in the light appearance and GitHub's quiet dark bar in
the dark one. Toolbars, side navigation, status bars, and Markdown code blocks
use the subtle canvas.

## Components

- **Shell**: dark global header with search, a canvas tab strip with an
  accent-underlined selected tab, and a subtle status bar.
- **Panels**: shared panel, toolbar, section, field, box, menu, dialog, error,
  and empty-state primitives from `internal/ui/components`.
- **Notes**: side navigation with accent-subtle selection, boxed note cards
  with a subtle header and metadata footer, and label-style tags.
- **Markdown**: system sans, GitHub heading scale, bordered headings, gray
  inline and block code, bordered tables with a subtle header and stripe, gray
  quote rules, and GitHub syntax colors.
- **Editor**: GitHub token colors, selection, caret, gutter, diagnostics, and
  rendered code results.
- **Tool panels**: shared primitives, compact 6-DIP controls, and the canvas
  roles.

## Visual QA

The migration is checked manually in both appearances for:

1. the full shell: dark title-bar search, tab strip, editor, and status bar;
2. the notes navigation drawer, boxed cards, metadata, and tags;
3. Markdown preview: headings and rules, links, inline code, code blocks,
   quotes, and tables;
4. regex/jq panels: fields, flags/selects, actions, table headers, and rows;
5. the command palette, mode picker, and a help dialog;
6. a Chinese interface with the platform's CJK fallback type.

There are no golden-image tests. Automated checks cover behavior, theme roles,
contrast, and shapes; visual regressions require this checklist.

## Boundaries

Native operating-system menus, file pickers, and message dialogs keep the
platform's presentation. Diagram renderers such as Mermaid and PlantUML render
the diagrams in their own style, using the theme's background and light/dark
preset where their API permits. User-authored Markdown and code retain their own content
and structure.
