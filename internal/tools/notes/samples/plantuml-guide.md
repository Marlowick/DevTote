---
title: PlantUML guide
tags: [guide, diagrams, plantuml]
---

# PlantUML guide

PlantUML writes UML as text. Open the **PlantUML** tool from `Cmd+K`
beside a document, paste a block below, and choose **Render diagram**. The
renderer is the local `plantuml` program; when it is not on PATH, set its path
in Settings → Optional programs (or under `commands` in `settings.json`). Once
rendering is allowed, a fenced block in a note renders as it scrolls into view
with the local renderer. The same block opens in the PlantUML panel.

## Sequences

```plantuml
@startuml
actor User
participant DevTote
participant Renderer
User -> DevTote: Choose Run
DevTote -> Renderer: plantuml -tsvg input.puml
Renderer --> DevTote: output.svg
DevTote --> User: show the picture
@enduml
```

## Use cases

```plantuml
@startuml
left to right direction
actor Writer
rectangle Notes {
  usecase "Search notes" as Search
  usecase "Follow a note link" as Follow
  usecase "Paste a picture" as Paste
}
Writer --> Search
Writer --> Follow
Writer --> Paste
@enduml
```

## Classes

```plantuml
@startuml
class Note {
  +path: string
  +title: string
  +tags: []string
  +save()
}
class Notebook {
  +cards: []Note
  +append(note: Note)
}
Notebook o-- Note
@enduml
```

## Activities

```plantuml
@startuml
start
:Write Markdown;
if (Rendered?) then (yes)
  :Read the note;
else (no)
  :Choose Edit;
  :Change the source;
endif
stop
@enduml
```

## States

```plantuml
@startuml
[*] --> Rendered
Rendered --> Source : Edit
Source --> Rendered : Done
Rendered --> [*] : Close
@enduml
```

## Components

```plantuml
@startuml
package "DevTote" {
  [Notebook] as NB
  [Notes index] as IX
  [Search] as S
}
NB --> IX : appends
NB --> S : queries
@enduml
```

## Deployment

```plantuml
@startuml
node "Desktop" {
  [DevTote] as App
  [mmdc] as M
  [plantuml] as P
}
App --> M : runs
App --> P : runs
@enduml
```

## Mind maps

```plantuml
@startmindmap
* DevTote notes
** Markdown
*** headings
*** tables
*** pictures
** Diagrams
*** Mermaid
*** PlantUML
** Search
*** tags
*** titles
*** text
@endmindmap
```

## Work breakdown

```plantuml
@startwbs
* Release
** Design
*** Sketches
*** Review
** Build
*** Notebook
*** Search
*** Pictures
** Ship
@endwbs
```

## Styling

`skinparam` changes colors and type without changing the diagram. The
renderer's theme is chosen for the window's appearance, so set a
background only when the picture goes somewhere else.

```plantuml
@startuml
skinparam backgroundColor transparent
skinparam shadowing false
skinparam defaultFontName "Charter"
skinparam sequenceArrowColor #1f66b3
Alice -> Bob: A styled message
@enduml
```

## Keep reading

- [Mermaid guide](note:mermaid-guide.md)
- [Markdown guide](note:markdown-guide.md)
- [Notebook guide](note:notebook-guide.md)
