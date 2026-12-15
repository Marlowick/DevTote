---
title: Markdown 指南
tags: [指南, markdown, 参考]
---

# Markdown 指南

笔记是普通的 Markdown 文件，任何能读取 Markdown 的工具都可以编辑。
DevTote 在此基础上增加了笔记链接、反向链接和文档主题。

![DevTote 标志，由笔记资源目录中的 SVG 绘制](assets/devtote-mark.svg)

## 标题

使用 `#` 到 `######` 表示层级。front matter 未提供标题时，
第一个一级标题就是笔记标题。

## 强调和代码

*斜体*、**粗体**、***粗斜体***、~~删除线~~和`行内代码`。
段落内的换行会显示为空格；在行尾添加两个空格可保留换行。

## 列表

- 一个项目
- 另一个项目，含嵌套列表
  - 第一层嵌套
  - 第二层嵌套

1. 第一项
2. 第二项
3. 第三项

- [x] 已完成任务
- [x] 含链接的任务
- [ ] 待办任务

## 链接

[网页](https://github.com/Marlowick/DevTote)、[本篇标题](#表格)和
[另一篇笔记](note:notebook-guide.md)。`note:` 链接也可以指定标题：
[流程图](note:mermaid-guide.md#流程图)。

## 表格

| 类型 | 代码块 | 用途 |
| --- | --- | --- |
| Mermaid | `mermaid` | 流程图、时序图、状态图、时间线 |
| PlantUML | `plantuml` | UML、组件图、部署图、思维导图 |

## 引用和提示块

> 引用会在左侧显示一条竖线。

> [!NOTE]
> 提示块有类型、图标和颜色：NOTE、TIP、IMPORTANT、WARNING 和 CAUTION。

> [!WARNING]
> 笔记文件夹之外的文件中，Mermaid 或 PlantUML 代码块只有在允许后才会由本机程序渲染。
> 允许前请先阅读图表源代码。

## 代码

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello from DevTote")
}
```

## 图标和图片

Emoji 是文本，会随笔记显示：:sparkles: 在这里没有特殊效果，
但 ✨ 是一个字形。图片使用普通 Markdown：

![DevTote 标志](assets/devtote-mark.svg)

单独成段的图片会显示图片，行内图片会显示其说明。相对路径从笔记所在目录读取，
因此笔记旁的 `attachments/2025-12-08/pasted-image.png` 可以直接使用。

## 脚注

脚注会集中放在末尾，解析器可以读取它们。[^原因]

[^原因]: 这是一个不占正文空间的脚注。

---

[返回顶部](#markdown-指南) · [笔记指南](note:notebook-guide.md)
· [Mermaid 指南](note:mermaid-guide.md) · [PlantUML 指南](note:plantuml-guide.md)
