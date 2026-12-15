---
title: Mermaid 指南
tags: [指南, 图表, mermaid]
---

# Mermaid 指南

Mermaid 用文字编写图表。在文档旁按 `Cmd+K` 打开 **Mermaid** 工具，
粘贴下面的代码块并选择**渲染图表**。渲染器是本地 `mmdc` 程序；它不在 PATH 中时，
可在“设置 → 可选程序”中指定路径，或在 `settings.json` 的 `commands` 中填写路径。
允许渲染后，笔记中的代码块滚动到可见区域时会由本地渲染器渲染；同一代码块也可在 Mermaid 面板中打开。

## 流程图

```mermaid
flowchart LR
  A[Write the source] --> B{Does it parse?}
  B -->|Yes| C[Run the renderer]
  B -->|No| A
  C --> D[Read the picture]
  D --> A
```

## 时序图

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

## 类图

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

## 状态图

```mermaid
stateDiagram-v2
  [*] --> Rendered
  Rendered --> Source: Edit
  Source --> Rendered: Done
  Rendered --> [*]: Close
```

## 实体关系图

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

## 甘特图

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

## 饼图

```mermaid
pie showData
  title Where the notes go
  "Reading" : 45
  "Writing" : 30
  "Linking" : 25
```

## Git 图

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

## 思维导图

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

## 时间线

```mermaid
timeline
  title A note over a week
  Monday : Outline
  Tuesday : Draft
  Wednesday : Links
  Thursday : Pictures
  Friday : Review
```

## 如何选择图表

| 需求 | 图表 |
| --- | --- |
| 带分支的流程 | 流程图 |
| 各方之间的消息 | 时序图 |
| 类型及其成员 | 类图 |
| 事物状态的变化 | 状态图 |
| 记录及其关系 | 实体关系图 |
| 按日期安排工作 | 甘特图 |
| 整体中的占比 | 饼图 |
| 提交历史 | Git 图 |
| 主题及其组成 | 思维导图 |
| 按顺序发生的事件 | 时间线 |

## 继续阅读

- [PlantUML 指南](note:plantuml-guide.md)
- [Markdown 指南](note:markdown-guide.md)
- [笔记指南](note:notebook-guide.md)
