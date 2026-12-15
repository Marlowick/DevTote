---
title: PlantUML 指南
tags: [指南, 图表, plantuml]
---

# PlantUML 指南

PlantUML 用文字编写 UML。在文档旁按 `Cmd+K` 打开 **PlantUML** 工具，
粘贴下面的代码块并选择**渲染图表**。渲染器是本地 `plantuml` 程序；它不在 PATH 中时，
可在“设置 → 可选程序”中指定路径，或在 `settings.json` 的 `commands` 中填写路径。
允许渲染后，笔记中的代码块滚动到可见区域时会由本地渲染器渲染；同一代码块也可在 PlantUML 面板中打开。

## 时序图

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

## 用例图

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

## 类图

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

## 活动图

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

## 状态图

```plantuml
@startuml
[*] --> Rendered
Rendered --> Source : Edit
Source --> Rendered : Done
Rendered --> [*] : Close
@enduml
```

## 组件图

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

## 部署图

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

## 思维导图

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

## 工作分解图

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

## 样式

`skinparam` 可修改图表的颜色和字体，无需改变图表内容。
渲染器会根据窗口外观选择主题；只有图片要用于其他地方时，才需要指定背景。

```plantuml
@startuml
skinparam backgroundColor transparent
skinparam shadowing false
skinparam defaultFontName "Charter"
skinparam sequenceArrowColor #1f66b3
Alice -> Bob: A styled message
@enduml
```

## 继续阅读

- [Mermaid 指南](note:mermaid-guide.md)
- [Markdown 指南](note:markdown-guide.md)
- [笔记指南](note:notebook-guide.md)
