# DevTote user guide

## Start with a document

Use **File → New Text File** to write, or choose a mode with **File → New File from Mode…**. Open an existing file with **Cmd/Ctrl+O**.

## Edit and save

Use **Cmd/Ctrl+S** to save and **Cmd/Ctrl+Shift+S** for Save As. Unsaved documents show a dot in the tab. Closing a dirty document asks what to do.

## Find a tool

Open the command palette with **Cmd/Ctrl+K**. Type a tool name or a search alias. Tools such as Regex, jq, URL, Base64, Convert, Mermaid, PlantUML, QR, and curl open beside the current editor.

## Tools read a source

A palette command reads the current editor. Right-click and choose **Tools** to read the selected text; without a selection, it reads the whole editor. The panel heading names the source. A selection is captured when the tool opens, and its content is shown in the panel.

## Compare two texts

Open **File → Diff → Open diff**. A starts with the current document and B is empty. Edit either side, then choose **Diff** to compare.

## Notes

Notes are Markdown files. Use **New note** to create one, or **Search notes** to find one. Notes support tags, backlinks, images, and Mermaid/PlantUML diagrams.

## Choose the notes folder

Set `notesDir` in `settings.json`, or use **File → Notes → Choose notes folder…**. The selected folder is used for reading and creating notes. Existing files are not moved automatically. Save any edited notes before changing the folder.

## Shortcuts

- **Cmd/Ctrl+K**: command palette
- **Cmd/Ctrl+N**: new text file
- **Cmd/Ctrl+O**: open file
- **Cmd/Ctrl+S**: save
- **Cmd/Ctrl+W**: close tab
- **Ctrl+Tab**: next tab
