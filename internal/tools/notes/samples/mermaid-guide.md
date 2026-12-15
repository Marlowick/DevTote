---
title: Mermaid guide
tags: [guide, diagrams, mermaid]
---

# Mermaid guide

Mermaid writes diagrams as text. Open the **Mermaid** tool from `Cmd+K`,
beside a document, paste a block below, and choose **Render diagram**. The
renderer is the local `mmdc` program; when it is not on PATH, set its path in
Settings → Optional programs (or under `commands` in `settings.json`). Once
rendering is allowed, a fenced block in a note renders as it scrolls into view
with the local renderer. The same block opens in the Mermaid panel.

## Flowcharts

```mermaid
flowchart LR
  A[Write the source] --> B{Does it parse?}
  B -->|Yes| C[Run the renderer]
  B -->|No| A
  C --> D[Read the picture]
  D --> A
```

## Sequences

```mermaid
sequenceDiagram
  participant U as User
  participant A as DevTote
  participant R as Renderer
  U->>A: Choose Run
  A->>R: mmdc input.mmd
  R-->>A: output.png
  A-->>U: show the picture
```

## Classes

```mermaid
classDiagram
  class Note {
    +string path
    +string title
    +string[] tags
    +save()
  }
  class Notebook {
    +Note[] cards
    +append(Note)
  }
  Notebook --> Note
```

## States

```mermaid
stateDiagram-v2
  [*] --> Rendered
  Rendered --> Source: Edit
  Source --> Rendered: Done
  Rendered --> [*]: Close
```

## Entity relationships

```mermaid
erDiagram
  NOTE ||--o{ LINK : has
  NOTE {
    string path
    string title
  }
  LINK {
    string target
    string anchor
  }
```

## Gantt charts

```mermaid
gantt
  title A small release
  dateFormat YYYY-MM-DD
  section Design
  Paper prototype :done, p1, 2025-01-06, 3d
  Review           :done, p2, after p1, 2d
  section Build
  Notes notebook  :active, b1, after p2, 5d
  Polish          :b2, after b1, 3d
```

## Pie charts

```mermaid
pie showData
  title Where the notes go
  "Reading" : 45
  "Writing" : 30
  "Linking" : 25
```

## Git graphs

```mermaid
gitGraph
  commit id: "root"
  branch guide
  checkout guide
  commit id: "draft"
  commit id: "examples"
  checkout main
  merge guide
  commit id: "publish"
```

## Mind maps

```mermaid
mindmap
  root((DevTote notes))
    Markdown
      headings
      tables
      pictures
    Diagrams
      Mermaid
      PlantUML
    Search
      tags
      titles
      text
```

## Timelines

```mermaid
timeline
  title A note over a week
  Monday : Outline
  Tuesday : Draft
  Wednesday : Links
  Thursday : Pictures
  Friday : Review
```

## Which diagram to use

| Need | Diagram |
| --- | --- |
| A process with branches | flowchart |
| Messages between parts | sequenceDiagram |
| Types and their members | classDiagram |
| A thing changing state | stateDiagram-v2 |
| Records and relations | erDiagram |
| Work against dates | gantt |
| A share of a whole | pie |
| Commit history | gitGraph |
| A topic and its parts | mindmap |
| Events in order | timeline |

## Keep reading

- [PlantUML guide](note:plantuml-guide.md)
- [Markdown guide](note:markdown-guide.md)
- [Notebook guide](note:notebook-guide.md)
