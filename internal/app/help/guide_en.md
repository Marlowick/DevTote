# DevTote user guide

## Start with a document

Use **File → New Text File** to write, or choose a mode with **File → New File from Mode…**. Open an existing file with **Cmd/Ctrl+O**.

## Edit and save

Use **Cmd/Ctrl+S** to save and **Cmd/Ctrl+Shift+S** for Save As. Unsaved documents show a dot in the tab. Closing a dirty document asks what to do.

## Find a tool

Open **Tools** in the menu bar to browse the panels available for the current editor, including Regex, jq, URL, Base64, Convert, Mermaid, PlantUML, QR, and curl. You can also press **Cmd/Ctrl+K** and type a tool name or search alias in the command palette.

## Tools read a source

A palette command reads the current editor. Right-click and choose **Tools** to read the selected text; without a selection, it reads the whole editor. The panel heading names the source. A selection is captured when the tool opens, and its content is shown in the panel.

## Compare two texts

Open **View → Open comparison page**. A starts with the current document and B is empty. Edit either side, then choose **Diff** to compare.

## Notes

Notes are Markdown files. Use **Notes → New note** to create one, or **Notes → Search notes** to find one. Notes support tags, backlinks, images, and Mermaid/PlantUML diagrams.

## Choose the notes folder

Open **Settings** with **Cmd/Ctrl+,**, or use **Notes → Choose notes folder…**. The folder is stored as `notesDir` in `settings.json` and is used for reading and creating notes. Existing files are not moved automatically. Save any edited notes before changing the folder.

## Settings

Open **Settings** from the application menu or with **Cmd/Ctrl+,**. The page collects appearance, language, interface font, the notes folder, JQ and regex presets, optional programs, and the settings file, including opening or reloading `settings.json`. Help is kept for the user guide, tutorials, and keyboard shortcuts.

## Shortcuts

- **Cmd/Ctrl+K**: command palette
- **Cmd/Ctrl+N**: new text file
- **Cmd/Ctrl+O**: open file
- **Cmd/Ctrl+S**: save
- **Cmd/Ctrl+W**: close tab
- **Ctrl+Tab**: next tab
