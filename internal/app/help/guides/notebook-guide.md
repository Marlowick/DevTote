---
title: Notebook guide
tags: [guide, notes, search]
---

# Notebook guide

The **Notes** tab is a notebook rather than a folder view: each note you
choose from the palette is added as a card, in the order you read them.
Choose a card's title in the margin to bring it to the top.

## New note

The **New note** command creates a note and opens its source. Write it,
then choose **Done** or press **Cmd+S**: the file is written, and the
note joins this notebook as a card at the top.

## Search tags, titles and text

Press **Cmd+Shift+N** to search, or choose *Search notes* from **Cmd+K**.
On Windows and Linux, use Ctrl where this guide says Cmd.

Search reads three levels, and ranks what it finds by them:

1. **Tags** from the note's front matter.
2. **Title**, from `title:` or the first `#` heading.
3. **Text**, the prose below the metadata.

Words separated by spaces must all be there: `alpha beta` finds the notes
holding both. Quotes keep a phrase together, a field prefix narrows the
search, a minus leaves a word out, and slashes make a regular expression.

| You type | It finds |
| --- | --- |
| `alpha beta` | notes holding both words |
| `"alpha beta"` | the phrase as one word |
| `tag:guide` | a tag named exactly `guide` |
| `title:setup` | a title holding `setup` |
| `body:install` | prose holding `install` |
| `-draft` | notes without `draft` anywhere |
| `/status:\s*open/` | a case-insensitive regular expression |

An expression that is not closed yet, such as `/status`, is read as the
literal text you typed, so the list does not empty while you are still
writing it. A finished expression that does not compile is read as text
too.

## Tags

Tags live in the front matter. The flow form and the block form are both
read:

```yaml
---
title: Release notes
tags: [release, guide]
---
```

```yaml
---
title: Release notes
tags:
  - release
  - guide
---
```

Tags search whole when you name the field, and as parts otherwise:
`tag:gui` does not find `guide`, while `gui` does.

## Links and backlinks

A link to a heading in this note stays here: [search syntax](#search-tags-titles-and-text).
A note link opens another note, optionally at a heading:
[Markdown guide](note:markdown-guide.md),
[diagram syntax](note:mermaid-guide.md#flowcharts).

Every note's footer lists the notes that link to it. Follow one to bring
that note into the notebook, and use it to see what a change would break.

## Images and attachments

While a note's source is open, **Cmd+V** with an image on the clipboard
writes it to `attachments/YYYY-MM-DD/` and inserts a relative Markdown
image link at the caret. Relative links keep the note and its pictures
together when the notes folder moves.

## Deleting a note

Open the **…** menu on a note's card and choose **Delete**. DevTote asks first,
and names the notes that link to it: deleting a note leaves those links pointing
at nothing.
The file is removed only after you confirm, and the
index is read again.

## Keep reading

- [Markdown guide](note:markdown-guide.md)
- [Mermaid guide](note:mermaid-guide.md)
- [PlantUML guide](note:plantuml-guide.md)
