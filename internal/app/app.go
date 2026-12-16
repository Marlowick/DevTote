// Package app is the application shell: the window, the workspace it shows,
// the tab bar above the tools, and the command palette that reaches every
// action. It mounts the core plugin set and owns the behavior around the
// tabs the plugins make.
package app

import (
	"context"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	uieditor "github.com/egoist/mygo/ui/editor"

	"github.com/Marlowick/DevTote/internal/core/cli"
	"github.com/Marlowick/DevTote/internal/core/diagram"
	"github.com/Marlowick/DevTote/internal/core/regexmatch"
	"github.com/Marlowick/DevTote/internal/core/settings"
	"github.com/Marlowick/DevTote/internal/core/shell"
	"github.com/Marlowick/DevTote/internal/l10n"
	"github.com/Marlowick/DevTote/internal/plugin"
	"github.com/Marlowick/DevTote/internal/plugins"
	"github.com/Marlowick/DevTote/internal/tool"
	"github.com/Marlowick/DevTote/internal/tools/diff"
	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/tools/editor/jq"
	"github.com/Marlowick/DevTote/internal/tools/editor/merMarkdown"
	"github.com/Marlowick/DevTote/internal/tools/editor/plantuml"
	"github.com/Marlowick/DevTote/internal/tools/editor/qr"
	"github.com/Marlowick/DevTote/internal/tools/editor/regexpanel"
	"github.com/Marlowick/DevTote/internal/tools/notes"
	"github.com/Marlowick/DevTote/internal/ui/icons"
	"github.com/Marlowick/DevTote/internal/ui/theme"
	"github.com/Marlowick/DevTote/internal/workspace"
)

// Options configure the shell, all optional.
type Options struct {
	// Title is the window's title.
	Title string
	// Width and Height are the window's size in DIPs.
	Width, Height int
	// BarStyles are the parts of the tab bar's look the app chooses.
	BarStyles workspace.BarStyles
	// NotesDir is where the notes are kept, "Notes" in the user's
	// documents when empty.
	NotesDir string
	// Startup is what the program was asked to show, read from its
	// arguments and input before the window exists.
	Startup cli.Command
	// Settings is where what the app remembers is kept. It is opened by
	// the app when empty, in the user data directory.
	SettingsPath string
	// Dark draws the app in the dark appearance: the window follows it,
	// and every control, editor and panel with it.
	Dark bool
	// FollowSystemTheme starts in the desktop's appearance and follows it
	// as it changes, rather than keeping Dark. The View menu's System
	// theme choice sets it while the app runs.
	FollowSystemTheme bool
	// AppName is the name the menus, the About window and the window title
	// show. Empty uses DevTote.
	AppName string
	// NoticesPath is the third-party notices file the About window opens,
	// when the build has one beside it.
	NoticesPath string
	// Plugins replaces the core plugin set. Nil mounts plugins.Core(): the
	// editor's language modes, the comparison tools, time, and notes. A
	// non-nil empty list mounts nothing and is a configuration error.
	Plugins []plugin.Plugin
	// DefaultTool is the stable name of the tab a fresh window opens and
	// the + button repeats. Empty names the Plain Editor; a custom plugin
	// set without Plain must set it. A name that is not mounted is a
	// configuration error.
	DefaultTool string
}

// App is the running application: its state outlives every frame, and
// every field but those the tools' goroutines change is owned by the UI
// thread.
type App struct {
	opts  Options
	win   *mygo.Window
	ws    *workspace.Workspace
	bar   *workspace.BarState
	tools *tool.Set
	// modes are the language modes the mounted plugins offer, in mount
	// order. The mode picker and New File read them rather than a list the
	// shell keeps.
	modes []plugin.Mode

	palette  commandMenu
	toasts   []ui.Toast
	commands []command.Item
	// commandCategories remembers each palette item's tool category, which
	// command.Item no longer carries: it orders the palette and labels the
	// item's second line.
	commandCategories map[string]tool.Category

	// closeBusy serializes native unsaved-change prompts. quitRequested
	// remembers whether the window close came from application quit, and
	// allowWindowClose admits only the close confirmed by that flow.
	closeBusy        bool
	quitRequested    bool
	sessionEnding    bool
	allowWindowClose bool

	// Native operations are replaceable in lifecycle tests. Nil selects the
	// real mygo operation; closeDone observes one completed close flow.
	messageDialog func(mygo.MessageOptions) (mygo.MessageResult, error)
	openDialog    func(mygo.OpenDialogOptions) ([]string, error)
	saveDialog    func(mygo.SaveDialogOptions) (string, error)
	quitApp       func()
	closeWindow   func()
	closeDone     func()
	// deleteDone observes a completed note-delete flow in tests.
	deleteDone func()
	// saveAsDone observes a completed Save As flow in tests, after its
	// write and redraw have finished.
	saveAsDone func()
	// removeFile replaces the note file's removal in tests; nil uses
	// os.Remove.
	removeFile func(string) error

	// defaultTool is what the + button and Cmd+T open: the tool opened
	// last, so that a run of tabs is of one kind.
	defaultTool string
	// appName is the product name the menus and the About window show.
	appName string

	// notes is the index of the notes, searched by the palette; nil until
	// the window is ready and the directory is known.
	notes *notes.Index
	// notebook is the tab the notes are collected in, nil until one is
	// opened.
	notebook *notes.Notebook

	// zoomLevel is how large the window's content is drawn, 1 for its own
	// size. It is the frame's zoom (c.SetZoom), kept here so that the status
	// line can offer − and + against it.
	zoomLevel float32
	// lifetime ends with the window: what reads on a goroutine of its own
	// stops when the app does.
	lifetime context.Context
	// noteReads counts the reads of the notes folder, so that the answer of
	// an older one is not used over a newer one; noteCancel stops the read
	// that is running, when another begins.
	noteReads  int
	noteCancel context.CancelFunc
	// noteReadDir names the folder a read is loading, empty when none. It
	// keeps a second search or new-note from starting the same read twice.
	noteReadDir string
	// noteReading counts the answers still to be applied: nothing reads the
	// notes when it is zero.
	noteReading int
	// notesMu guards the index the app holds: a read of the folder lands
	// on the goroutine that answers it, and a frame reads it meanwhile.
	notesMu sync.RWMutex
	// trustAsk is the question an editor put up about drawing its note's
	// diagrams, answered by diagramTrustView; trustTab is the editor that
	// asked.
	trustAsk       func(bool)
	trustTab       *editorTool.Tab
	trustLanguages []string
	// readsMu guards the queue of what waits for a read, which a test's
	// goroutine may see land while the test is still queueing.
	readsMu sync.Mutex
	// pendingReads holds what waited for the notes folder to be read, to run
	// as the answer lands: opening the notebook, making the first note.
	pendingReads []func()
	// noteReadingMu guards noteReading alone, which a test reads and the
	// UI thread's answers write, beside uiMu rather than under it.
	noteReadingMu sync.Mutex
	// tabMenuTab is the tab whose context menu the bar last opened, so that
	// its press is acted on once.
	tabMenuTab int
	// reloadInline runs what a background answer asks for where it lands,
	// without a window to queue it on. It is set by tests, whose answers
	// come back on another goroutine while the test waits.
	reloadInline bool
	// askingNotesFolder says a directory chooser for the notes folder is
	// open, so that a second request does not open another, and
	// afterNotesFolder is what needed the folder, run once one is chosen.
	askingNotesFolder bool
	afterNotesFolder  func()
	// noteSearch is the palette that searches the notes, opened over the
	// command palette.
	noteSearch noteSearchState
	// noteItems is what it lists: the matches, one item each.
	noteItems []command.Item
	// notePaths maps an item ID to the note it opens.
	notePaths map[string]notes.Note

	// store keeps what is remembered between runs: the jq filters run and
	// the files opened.
	store *settings.Store
	// tabPick is the palette that chooses a tab to compare with, opened
	// over the command palette.
	tabPick commandMenu
	// tabItems is what it lists, and tabIDs maps an item to the stable
	// ID of the tab it compares with.
	tabItems []command.Item
	tabIDs   map[string]workspace.TabID

	// modePick is the palette that chooses an editor's language mode,
	// opened by the editor's one mode command; modeTab is the editor it
	// changes, and modeItems what it lists.
	modePick  commandMenu
	modeTab   *editorTool.Tab
	modeItems []command.Item

	// fontPick is the palette that chooses an installed interface font.
	fontPick  commandMenu
	fontItems []command.Item
	fontNames map[string]string

	// helpOpen shows the Help window, on the page helpPage names: the
	// embedded guide, or the keyboard list built from the commands.
	helpOpen bool
	helpPage helpPage
	// aboutOpen shows the About window.
	aboutOpen bool
	// openFiles is the listener that opens the documents the desktop hands
	// the app, and droppedFiles the one that opens the files dropped on the
	// window; Close forgets both.
	openFiles    func()
	droppedFiles func()
	// helperProbes is what the optional programs answered when last asked,
	// helperDone says which answers have landed, and helpersProbed /
	// helpersProbing track the whole check.
	helpersMu      sync.Mutex
	helperGen      int
	helperProbes   []shell.Probe
	helperDone     []bool
	helpersProbed  bool
	helpersProbing bool
	// watchedAt is when the open files were last compared with the disk,
	// and askingAbout names the files a question is open for.
	watchedAt   time.Time
	askingAbout map[string]bool
	// newFilePick is the top command menu that chooses the mode of a new
	// file; newFileItems is what it lists.
	newFilePick  commandMenu
	newFileItems []command.Item
	// lastNoteQuery is the query the note items were searched with.
	lastNoteQuery string
}

// built mounts the core plugins and returns the host that collected them.
// The app reads the tools, language modes and factories from it; another
// list of plugins makes another set of tools.
func built(o editorTool.Opener, bindings []uieditor.Binding, set []plugin.Plugin) *plugin.Host {
	if set == nil {
		set = plugins.Core()
	}
	return plugin.Mount(o, bindings, set...)
}

// The stable names of the tools the shell refers to, from the plugin set.
const (
	timeTool        = tool.Time
	previewDiffTool = tool.DiffPreview
	notebookTool    = tool.Notebook
)

// resolveDefaultTool names the tool a fresh window opens. Plain is the
// stable default, so reordering the core plugin list cannot change it. A
// custom plugin set names its own default, or must include Plain; a name
// that was not mounted is a configuration error.
func resolveDefaultTool(set *tool.Set, wanted string) string {
	if wanted == "" {
		wanted = tool.Plain
	}
	if _, ok := set.Get(wanted); ok {
		return wanted
	}
	if wanted == tool.Plain {
		panic("app: the default Plain Editor is not mounted; set Options.DefaultTool")
	}
	panic("app: the default tool " + wanted + " is not mounted")
}

// New returns the app, ready to have a window opened for it.
func New(opts Options) *App {
	mygo.App.SetLanguages(l10n.Languages()...)
	a := &App{
		opts:      opts,
		bar:       workspace.NewBarState(),
		notePaths: make(map[string]notes.Note),
		appName:   opts.AppName,
	}
	if a.appName == "" {
		a.appName = "DevTote"
	}
	// The factories name their tabs after the ones already open, so the
	// workspace exists before them: its registry is filled in after, and
	// the placeholders look at the workspace it serves.
	reg := workspace.NewRegistry()
	a.ws = workspace.New(reg)
	host := built(a.ws, editorBindings(), a.opts.Plugins)
	a.tools = host.Tools()
	a.modes = host.Modes()
	a.tools.Bind(reg, host.Factories())
	// The settings page is the shell's own: it shows what the shell
	// remembers, so it is registered here rather than by a tool plugin.
	reg.Register(settingsTool, a.settingsPageFactory)

	a.defaultTool = resolveDefaultTool(a.tools, a.opts.DefaultTool)
	a.commands = a.buildCommands()
	mygo.App.OnLocaleChanged(func(string) {
		host := built(a.ws, editorBindings(), a.opts.Plugins)
		a.tools = host.Tools()
		a.modes = host.Modes()
		a.commands = a.buildCommands()
		if a.win != nil {
			a.installMenu()
			a.draw()
		}
	})
	return a
}

// Run opens the window and runs the application until it quits.
func (a *App) Run() error {
	if a.opts.Width == 0 {
		a.opts.Width = 1080
	}
	if a.opts.Height == 0 {
		a.opts.Height = 720
	}
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:  a.opts.Title,
			Width:  a.opts.Width,
			Height: a.opts.Height,
			// The title bar is drawn by the view, so that the palette's
			// entry sits in the middle of it, where a person looks for a
			// window's search.
			TitleBarStyle: mygo.TitleBarHiddenInset,
			// The window controls are placed in the bar the view draws,
			// rather than in the taller one the system reserves for them:
			// left where the system put them, they would sit lower than
			// the bar's middle, beside an entry that reads as raised.
			TrafficLightPosition: &mygo.Point{
				X: 20,
				Y: int((titleBarHeight - trafficLightSize) / 2),
			},
			// The page shows before the first frame does: filled with the
			// theme's own, the window opens in its look rather than in a
			// white flash a dark desktop would see.
			BackgroundColor: theme.Background(a.opts.Dark),
			Content:         ui.View(a.view),
		})
		mygo.App.OnBeforeQuit(a.beforeQuit)
		mygo.App.OnQuitCanceled(a.quitCanceled)
		a.win.OnClose(a.windowClose)
		a.win.OnClosed(a.windowClosed)
		a.installMenu()
		// The settings are read once the app can say where its data
		// lives, which is after it is ready.
		a.loadSettings()
		// The desktop's appearance is read now, and followed as it changes:
		// a person switching their system to the dark expects the window to
		// follow, as every app of the desktop does.
		a.followAppearance()
		// The first tab opens once there is a window to draw it.
		a.lifetime = context.Background()
		a.installAppIcon()
		a.watchOpenFiles()
		a.watchDroppedFiles()
		a.open(a.defaultTool)
		// The files open, and what was left unsaved laid over them, in one
		// pass: a draft names a file, and restoring the two apart opened
		// the file twice.
		a.restoreSession()
		a.openStartup()
		// The notes folder is read when the notebook is first opened or
		// searched, not as the window starts: a session of JSON editing
		// should not touch the person's documents at all.
	})
	return mygo.App.Run()
}

// followAppearance reads the desktop's appearance while the System theme
// is chosen, and reads it again whenever it changes. The callback is kept
// even when a manual theme is chosen, so that returning to System starts
// following again without a restart.
func (a *App) followAppearance() {
	if a.opts.FollowSystemTheme {
		a.setDark(mygo.Theme.IsDark())
	}
	mygo.Theme.OnUpdated(func() {
		if a.opts.FollowSystemTheme {
			a.setDark(mygo.Theme.IsDark())
		}
	})
}

// setDark draws the app in an appearance, and asks the window for a frame:
// the look is set in the view, which every frame builds with it.
func (a *App) setDark(dark bool) {
	if a.opts.Dark == dark {
		return
	}
	a.opts.Dark = dark
	a.draw()
}

// loadSettings opens what the app remembers, in its user data directory
// unless a path was given, and installs the menu again so that the files
// remembered show in it.
func (a *App) loadSettings() {
	path := a.opts.SettingsPath
	if path == "" {
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
			path = filepath.Join(dir, "settings.json")
		}
	}
	a.store = settings.Open(path)
	a.applySettings()
	a.installMenu()
	if err := a.store.Err(); err != nil {
		a.showSettingsError(err)
	}
}

// recipesOf converts the settings' recipes to the panel's, which is the
// same thing under another name: settings knows the file's JSON, the panel
// knows the menu.
func recipesOf(in []settings.Recipe) []jq.Recipe {
	if len(in) == 0 {
		return nil
	}
	out := make([]jq.Recipe, 0, len(in))
	for _, r := range in {
		out = append(out, jq.Recipe{Filter: r.Filter, Says: r.Says})
	}
	return out
}

// reloadSettings reads the settings file again, and gives every tab what it
// holds: a person editing the file while the window is open sees their
// presets without a restart.
func (a *App) reloadSettings() {
	if a.store == nil {
		return
	}
	if _, err := a.store.Reload(); err != nil {
		a.showSettingsError(err)
		a.draw()
		return
	}
	a.applySettings()
	a.invalidateSettingsPresets()
	a.installMenu()
	a.toast(l10n.T("app.settingsReloaded"))
	a.draw()
}

// invalidateSettingsPresets makes open settings pages read their preset
// drafts from the store again after the file is reloaded or defaults change
// language.
func (a *App) invalidateSettingsPresets() {
	if a.ws == nil {
		return
	}
	for _, tab := range a.ws.Tabs() {
		if page, ok := tab.(*settingsTab); ok {
			page.presetsLoaded = false
		}
	}
}

// applyPresets gives the open editors the presets just edited on the
// settings page, so a change takes effect in the jq and regex menus without
// reopening the panel or reloading the file.
func (a *App) applyPresets() {
	if a.store == nil || a.ws == nil {
		return
	}
	data := a.store.Data()
	for _, tab := range a.ws.Tabs() {
		e, ok := tab.(*editorTool.Tab)
		if !ok {
			continue
		}
		e.SetJQRecipes(recipesOf(data.JQRecipes))
		e.SetRegexRecipes(regexRecipesOf(data.RegexRecipes))
	}
}

func (a *App) showSettingsError(err error) {
	a.toastError(l10n.Tf("app.settingsReadFailed", map[string]any{"error": err.Error()}))
}

// applySettings gives every open editor the histories and presets the
// settings hold, including the first tab opened before the settings file
// was read.
func (a *App) applySettings() {
	if a.store == nil {
		return
	}
	data := a.store.Data()
	theme.SetUIFont(data.Font)
	if data.Theme != "" {
		a.applyTheme(data.Theme)
	}
	// The notes folder named by the settings is remembered, not read at
	// startup: opening it waits for the notebook. When the settings are
	// read again while the app runs, an unchanged folder keeps the open
	// notebook as it is, and a real switch waits until no note is dirty.
	a.applyNotesDirSetting(a.notesDirSetting(data))
	applyCommands(data.Commands)
	for _, tab := range a.ws.Tabs() {
		e, ok := tab.(*editorTool.Tab)
		if !ok {
			continue
		}
		e.SetJQRecipes(recipesOf(data.JQRecipes))
		e.SetJQHistory(data.JQFilters)
		e.SetJQOnRun(func(filter string) { a.keepSettings(func() error { return a.store.RememberFilter(filter) }) })
		e.SetRegexRecipes(regexRecipesOf(data.RegexRecipes))
		e.SetRegexHistory(regexHistoryOf(data.RegexFilters))
		e.SetRegexOnRun(func(entry regexpanel.Entry) {
			a.keepSettings(func() error {
				return a.store.RememberRegexFilter(settings.RegexFilter{Expr: entry.Expr, Flags: entry.Flags.String()})
			})
		})
	}
}

// regexRecipesOf converts the settings' regular expressions to the panel's.
func regexRecipesOf(in []settings.RegexRecipe) []regexpanel.Recipe {
	if len(in) == 0 {
		return nil
	}
	out := make([]regexpanel.Recipe, 0, len(in))
	for _, r := range in {
		out = append(out, regexpanel.Recipe{
			Expr: r.Expr, Flags: regexmatch.ParseFlags(r.Flags), Says: r.Says,
		})
	}
	return out
}

// regexHistoryOf converts the settings' regular expression history.
func regexHistoryOf(in []settings.RegexFilter) []regexpanel.Entry {
	if len(in) == 0 {
		return nil
	}
	out := make([]regexpanel.Entry, 0, len(in))
	for _, f := range in {
		out = append(out, regexpanel.Entry{Expr: f.Expr, Flags: regexmatch.ParseFlags(f.Flags)})
	}
	return out
}

// applyCommands gives the panels the programs their settings name, so that
// a computer that keeps qrencode or plantuml off the path says where.
func applyCommands(commands map[string]string) {
	qr.Command = commandOr(commands, "qr", "qrencode")
	merMarkdown.Command = commandOr(commands, "mermaid", "mmdc")
	diagram.Commands[diagram.Mermaid] = merMarkdown.Command
	plantuml.Command = commandOr(commands, "plantuml", "plantuml")
	diagram.Commands[diagram.PlantUML] = plantuml.Command
}

// commandOr returns the configured program, or the default on PATH when
// none is configured: clearing a path restores the default program.
func commandOr(commands map[string]string, key, fallback string) string {
	if v := strings.TrimSpace(commands[key]); v != "" {
		return v
	}
	return fallback
}

// Store returns what the app remembers, nil before the app is ready.
func (a *App) Store() *settings.Store { return a.store }

// titleBarHeight is the height of the title bar the view draws, and
// trafficLightSize the height of a window control: the two place the
// controls in the middle of the bar.
// The bar and the controls in it: the bar leaves room above and below a
// button of the controls' size, as the system's own bar does, so that the
// entry in the middle reads as a field rather than a line of text.
const (
	titleBarHeight   = 48
	trafficLightSize = 16
	searchBarHeight  = 28
)

// Workspace returns the app's workspace, for tests and for the tools that
// need to open a tab.
func (a *App) Workspace() *workspace.Workspace { return a.ws }

// view builds the window: the tab bar, the active tab, the status line and
// the command palette.
func (a *App) view(c *ui.Context) {
	a.bindShortcuts(c)
	// The commands that act on the tab shown follow it and its state, so
	// they are refreshed before the palette reads them.
	a.refreshCommands()
	// The look is set before anything is built: the window, its controls,
	// the editors, Markdown and every panel read the theme as they draw,
	// and a theme set after them would show for a frame in the one before.
	c.SetTheme(theme.For(a.opts.Dark))
	// The zoom is set before anything is built: it sizes the whole window.
	c.SetZoom(a.zoomLevel)
	theme := c.Theme()

	ui.Column(c.Key("app")).Fill().Background(theme.Background).Children(func() {
		a.titleBar(c, theme)
		a.barInput(c)
		if tab := a.ws.Current(); tab != nil {
			tab.View(c)
		} else {
			a.emptyView(c)
		}
		a.statusBar(c)
	})
	a.paletteView(c)
	a.helpView(c)
	a.aboutView(c)
	a.trustNotice(c)
	a.toastView(c)
	// The open files are compared with the disk from the view, which is
	// where a clock lives; a change made elsewhere asks what to do.
	a.watchFiles(c)

}

// notesDirValue returns the notes folder the app remembers, without holding
// the index's lock: an editor asks for it as it is given its trust.
func (a *App) notesDirValue() string {
	if a.opts.NotesDir != "" {
		return a.opts.NotesDir
	}
	if a.store == nil {
		return ""
	}
	return a.notesDirSetting(a.store.Data())
}

// barStyles returns how the tab bar is drawn: the look the options set, with
// the app's own parts — the icons, the tab's shortcuts, and the menu a right
// click on a tab opens — filled in.
func (a *App) barStyles() workspace.BarStyles {
	styles := a.opts.BarStyles
	styles.Icon = a.tabIcon
	styles.Action = a.statusAction
	styles.More = a.tabActionsMore
	// A right click on a tab opens what is done to it there: the bar draws
	// the menu, the page fills it and chooses the tab it belongs to.
	styles.ContextMenu = func(c *ui.Context, m *ui.Menu, index int) {
		if items := a.tabMenuItems(index); items != nil {
			items(c, m)
		}
	}
	// The tab bar carries the tab's shortcuts, not its faults: a message
	// belongs in the status line, where it has room for a whole sentence.
	for _, it := range a.statusItems() {
		if it.Kind == workspace.StatusAction && it.ID != statusIDDanger {
			styles.Actions = append(styles.Actions, it)
		}
	}
	return styles
}

// barInput builds the tab bar and applies what the user asked of it. The tab
// shown's own shortcuts close it at the right, as an editor keeps its views
// there, rather than in the status line at the foot of the window.
func (a *App) barInput(c *ui.Context) {
	in := workspace.Bar(c, a.ws, a.bar, a.barStyles())
	switch {
	case in.Close:
		a.closeAt(in.CloseAt)
	case in.Moved:
		a.ws.Move(in.From, in.To)
	case in.NewTab:
		// The + beside the tabs opens a place to write, as an editor's
		// New does, rather than another tab of whatever was opened last.
		a.newEditor()
	}
	if in.MenuAt >= 0 && in.MenuAt != a.tabMenuTab {
		// The bar drew the menu of the tab it was pressed on; choosing that
		// tab is the page's part, and happens once rather than every frame.
		a.tabMenu(in.MenuAt)
	}
}

// emptyView fills the window when no tab is open.
func (a *App) emptyView(c *ui.Context) {
	t := c.Theme()
	ui.Column(c.Key("empty")).Fill().Center().Gap(12).Children(func() {
		mark := ui.Box(c.Key("empty-mark")).Size(56, 56).Center().
			Radius(theme.RadiusExtraLarge).Background(theme.SurfaceLow(t)).
			Border(1, theme.OutlineVariant(t))
		mark.Children(func() {
			ui.Icon(c, icons.Format).Size(24, 24).TextColor(t.Accent)
		})
		ui.Text(c, l10n.T("app.empty.title")).FontSize(theme.TextDisplay).
			FontWeight(600).TextColor(t.Text)
		ui.Text(c, l10n.Tf("app.empty.body", map[string]any{"mod": modifierName()})).
			FontSize(theme.TextBody).TextColor(t.TextMuted).TextAlign(ui.Center).
			MaxWidth(440).Wrap()
		ui.Row(c.Key("empty-actions")).Gap(8).AlignItems(ui.Center).Children(func() {
			create := ui.PrimaryButton(c.Key("empty-new"), l10n.T("command.newTab.title")).Height(32)
			if create.Clicked() {
				// The empty state opens the same plain editor as the + button
				// and Cmd/Ctrl+T, not whichever tool was used last.
				a.newEditor()
			}
			open := ui.Button(c.Key("empty-open"), l10n.T("command.openFile.title")).Height(32)
			if open.Clicked() {
				a.openFile()
			}
			browse := ui.Button(c.Key("empty-browse"), l10n.T("command.palette.title")).Height(32)
			if browse.Clicked() {
				a.openPalette()
			}
		})
	})
}

// paletteView builds the command palette over the window, and runs the
// command it reports. The notes' palette sits over it, and takes the keys
// while it is open.
func (a *App) paletteView(c *ui.Context) {
	if a.newFilePick.Open {
		a.newFilePickView(c)
		return
	}
	if a.fontPick.Open {
		a.fontPickView(c)
		return
	}
	if a.modePick.Open {
		a.modePickView(c)
		return
	}
	if a.tabPick.Open {
		a.tabPickView(c)
		return
	}
	if a.noteSearch.Open {
		a.notesSearchView(c)
		return
	}
	a.commandMenuView(c)
}

// open opens a tab of the tool named name and remembers it as the default.
func (a *App) open(name string) {
	d, ok := a.tools.Get(name)
	if !ok {
		return
	}
	// A new comparison starts from the tab it was opened over, before the
	// comparison takes the window. B is left for the person to fill.
	seed := ""
	if name == diffTool {
		seed = a.diffSeedText()
	}
	tab, err := a.ws.Open(name)
	if err != nil {
		log.Printf("app: open %s: %v", name, err)
		return
	}
	a.defaultTool = name
	if nb, ok := tab.(*notes.Notebook); ok {
		a.prepareNotebook(nb)
		a.notebook = nb
	}
	a.attach(tab, d)
	a.bindDiff(tab)
	if d, ok := tab.(*diff.Tab); ok && name == diffTool {
		d.SeedOld(seed)
	}
	a.draw()
}

// attach gives a fresh tab what it needs from the app: for now, the way to
// ask its window for a frame when a goroutine finishes its work, and the way
// to say something about a write-back it could not place.
func (a *App) attach(tab workspace.Tab, d tool.Descriptor) {
	if r, ok := tab.(interface{ SetReload(func(func())) }); ok {
		r.SetReload(a.reload)
	}
	if n, ok := tab.(interface{ SetNotice(func(string)) }); ok {
		n.SetNotice(a.toast)
	}
	// A note draws a fenced diagram only once its reader allowed it: the
	// question is the document's, and the answer holds for the tab. A file
	// read from the notes folder is the person's own note, and is drawn
	// without asking.
	if e, ok := tab.(*editorTool.Tab); ok {
		if dir := a.notesDirValue(); dir != "" {
			e.SetNotesFolder(dir)
		}
		a.attachTrust(e)
	}
	if s, ok := tab.(interface{ SetAfter(func(func())) }); ok {
		s.SetAfter(a.reload)
	}
	if s, ok := tab.(interface {
		SetSaveDialog(func(string, string) (string, error))
	}); ok {
		s.SetSaveDialog(a.askSavePath)
	}
	// The jq panel starts with the filters run before, and tells each one
	// it runs, which the app keeps for the next time.
	if e, ok := tab.(*editorTool.Tab); ok && a.store != nil {
		data := a.store.Data()
		applyCommands(data.Commands)
		e.SetJQRecipes(recipesOf(data.JQRecipes))
		e.SetJQHistory(data.JQFilters)
		e.SetJQOnRun(func(filter string) {
			a.keepSettings(func() error { return a.store.RememberFilter(filter) })
		})
		e.SetRegexRecipes(regexRecipesOf(data.RegexRecipes))
		e.SetRegexHistory(regexHistoryOf(data.RegexFilters))
		e.SetRegexOnRun(func(entry regexpanel.Entry) {
			a.keepSettings(func() error {
				return a.store.RememberRegexFilter(settings.RegexFilter{Expr: entry.Expr, Flags: entry.Flags.String()})
			})
		})
	}
}

// reload runs fn on the UI thread and draws the window again. The tools'
// goroutines call it when their work ends.
// keepSettings writes a change to the settings and reports when the file
// could not take it. Every write goes through here: a change that is only in
// memory looks saved until the next run, which is the worst way to lose a
// preference.
func (a *App) keepSettings(apply func() error) {
	if a.store == nil {
		return
	}
	if err := apply(); err != nil {
		a.toastError(l10n.Tf("settings.saveFailed", map[string]any{"error": err.Error()}))
	}
}

// reloadSettle is how long work done for a window-less caller is left to
// finish before the read that caused it is counted as done. It is zero in
// the app, where a window queues the work on its own thread.
const reloadSettle = 50 * time.Millisecond

func (a *App) reload(fn func()) {
	if a.win == nil || a.reloadInline {
		fn()
		return
	}
	a.win.Update(fn)
}

// readingNotes returns how many answers from the notes folder are still to
// be applied.
func (a *App) readingNotes() int {
	a.noteReadingMu.Lock()
	defer a.noteReadingMu.Unlock()
	return a.noteReading
}

// beginNoteRead records a read of the notes folder, and endNoteRead takes it
// off again as its answer arrives.
func (a *App) beginNoteRead() {
	a.noteReadingMu.Lock()
	a.noteReading++
	a.noteReadingMu.Unlock()
}

func (a *App) endNoteRead() {
	a.noteReadingMu.Lock()
	a.noteReading--
	a.noteReadingMu.Unlock()
}

// closeAt closes the tab at index i, asking first when it has unsaved
// changes.
func (a *App) closeAt(i int) {
	if i < 0 || i >= a.ws.Len() {
		return
	}
	a.requestClose([]workspace.Tab{a.ws.Tabs()[i]}, false)
}

// draw asks for a frame and keeps context-sensitive native menu items in
// step with the current tab.
func (a *App) draw() {
	a.installMenu()
	if a.win != nil {
		a.win.Update(func() {})
	}
}
