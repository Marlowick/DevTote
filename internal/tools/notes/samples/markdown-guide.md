---
title: Markdown guide
tags: [guide, markdown, reference]
---

# Markdown guide

Notes are ordinary Markdown files, so anything that reads Markdown can
edit them. DevTote adds note links, notes' backlinks and a document theme
on top.

![The DevTote mark, drawn by an SVG in the notes assets folder](assets/devtote-mark.svg)

## Headings

Use `#` through `######` for levels. The first level-one heading is the
note's title when the front matter has none.

## Emphasis and code

*Italic*, **bold**, ***both***, ~~struck through~~, and `inline code`.
A line break within a paragraph is a space; end a line with two spaces
to keep the break.

## Lists

- A bullet
- Another, with a nested list
  - Nested once
  - Nested twice

1. First
2. Second
3. Third

- [x] A finished task
- [x] A task with links
- [ ] A task for later

## Links

[A web page](https://github.com/Marlowick/DevTote), [a heading here](#a-table),
and [another note](note:notebook-guide.md). A `note:` link may name a
heading: [flowcharts](note:mermaid-guide.md#flowcharts).

## A table

| Type | Fence | What it is for |
| --- | --- | --- |
| Mermaid | `mermaid` | Flowcharts, sequences, state, timelines |
| PlantUML | `plantuml` | UML, components, deployment, mind maps |

## Quotes and alerts

> A quote draws a bar down its left edge.

> [!NOTE]
> Alerts have a kind, an icon and a color: NOTE, TIP, IMPORTANT,
> WARNING and CAUTION.

> [!WARNING]
> A Mermaid or PlantUML block in a file outside your notes folder is rendered
> by a local program only after you allow it for that document. Read the
> diagram's source before allowing it.

## Code

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello from DevTote")
}
```

## Icons and pictures

Emoji are text, and render with the note: :sparkles: is not special here,
but ✨ is a glyph. Images use ordinary Markdown:

![The DevTote mark](assets/devtote-mark.svg)

A picture paragraph shows the picture; a picture within a line shows
its description. Relative paths are read from the note's folder, so
`attachments/2025-12-08/pasted-image.png` works from a note beside that
folder.

## Footnotes

Footnotes are collected at the end: the parser reads them.[^why]

[^why]: This is a footnote, small and out of the way.

---

[Back to the top](#markdown-guide) · [Notebook guide](note:notebook-guide.md)
· [Mermaid guide](note:mermaid-guide.md) · [PlantUML guide](note:plantuml-guide.md)
