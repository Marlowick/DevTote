package app

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	editorTool "github.com/Marlowick/DevTote/internal/tools/editor"
	"github.com/Marlowick/DevTote/internal/workspace"
)

type closeTestTab struct {
	id       workspace.TabID
	title    string
	dirty    atomic.Bool
	canClose atomic.Bool
	saveErr  error
	closeErr error
	saves    atomic.Int32
	closes   atomic.Int32
}

func newCloseTestTab(id workspace.TabID, dirty bool) *closeTestTab {
	t := &closeTestTab{id: id, title: "Unsaved.txt"}
	t.dirty.Store(dirty)
	t.canClose.Store(true)
	return t
}

func (t *closeTestTab) ID() workspace.TabID  { return t.id }
func (t *closeTestTab) Title() string        { return t.title }
func (t *closeTestTab) Kind() workspace.Kind { return workspace.KindEditor }
func (t *closeTestTab) View(*ui.Context)     {}
func (t *closeTestTab) Dirty() bool          { return t.dirty.Load() }
func (t *closeTestTab) Location() string     { return "/tmp/Unsaved.txt" }
func (t *closeTestTab) CanClose() bool       { return t.canClose.Load() }
func (t *closeTestTab) Save() error {
	t.saves.Add(1)
	if t.saveErr == nil {
		t.dirty.Store(false)
	}
	return t.saveErr
}
func (t *closeTestTab) Close() error {
	t.closes.Add(1)
	return t.closeErr
}

func closeTestApp(tabs ...workspace.Tab) *App {
	ws := workspace.New(workspace.NewRegistry())
	for _, tab := range tabs {
		if err := ws.Add(tab); err != nil {
			panic(err)
		}
	}
	return &App{ws: ws}
}

func closeCompletion(a *App) <-chan struct{} {
	done := make(chan struct{})
	a.closeDone = func() { close(done) }
	return done
}

func waitClose(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("close flow did not finish")
	}
}

func messageButton(button int) func(mygo.MessageOptions) (mygo.MessageResult, error) {
	return func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: button}, nil
	}
}

func TestCloseDialogChoices(t *testing.T) {
	tests := []struct {
		name       string
		button     int
		dialogErr  error
		wantSaves  int32
		wantCloses int32
		wantOpen   int
	}{
		{name: "save", button: 0, wantSaves: 1, wantCloses: 1},
		{name: "cancel", button: 1, wantOpen: 1},
		{name: "dismiss", button: -1, wantOpen: 1},
		{name: "do-not-save", button: 2, wantCloses: 1},
		{name: "dialog-error", button: 0, dialogErr: errors.New("dialog unavailable"), wantOpen: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tab := newCloseTestTab(1, true)
			a := closeTestApp(tab)
			a.messageDialog = func(opts mygo.MessageOptions) (mygo.MessageResult, error) {
				if len(opts.Buttons) != 3 || opts.DefaultButton != 0 || opts.CancelButton != 1 {
					t.Errorf("unsafe dialog buttons: %+v", opts)
				}
				if len(opts.DestructiveButtons) != 1 || opts.DestructiveButtons[0] != 2 {
					t.Errorf("Don't Save is not marked destructive: %+v", opts.DestructiveButtons)
				}
				return mygo.MessageResult{Button: tt.button}, tt.dialogErr
			}
			done := closeCompletion(a)
			a.requestClose([]workspace.Tab{tab}, false)
			waitClose(t, done)
			if got := tab.saves.Load(); got != tt.wantSaves {
				t.Fatalf("saves = %d, want %d", got, tt.wantSaves)
			}
			if got := tab.closes.Load(); got != tt.wantCloses {
				t.Fatalf("closes = %d, want %d", got, tt.wantCloses)
			}
			if got := a.ws.Len(); got != tt.wantOpen {
				t.Fatalf("open tabs = %d, want %d", got, tt.wantOpen)
			}
			if a.closeBusy || a.quitRequested || a.sessionEnding || a.allowWindowClose {
				t.Fatalf("close state was not reset: %+v", a)
			}
		})
	}
}

func TestCloseFailuresAbortWithoutDiscardingOtherWork(t *testing.T) {
	t.Run("save", func(t *testing.T) {
		tab := newCloseTestTab(1, true)
		tab.saveErr = errors.New("disk full")
		a := closeTestApp(tab)
		a.messageDialog = messageButton(0)
		done := closeCompletion(a)
		a.closeAt(0)
		waitClose(t, done)
		if a.ws.Len() != 1 || tab.closes.Load() != 0 || !tab.Dirty() {
			t.Fatal("a failed save discarded or cleaned the document")
		}
	})
	t.Run("close", func(t *testing.T) {
		first := newCloseTestTab(1, false)
		first.closeErr = errors.New("flush failed")
		second := newCloseTestTab(2, false)
		a := closeTestApp(first, second)
		done := closeCompletion(a)
		a.closeAll()
		waitClose(t, done)
		// Workspace.Close forgets a tab even when its cleanup reports an error;
		// the rest of the close-all flow must nevertheless stop.
		if first.closes.Load() != 1 || second.closes.Load() != 0 || a.ws.Len() != 1 {
			t.Fatalf("closes = %d/%d, remaining = %d", first.closes.Load(), second.closes.Load(), a.ws.Len())
		}
	})
	t.Run("can-close", func(t *testing.T) {
		tab := newCloseTestTab(1, false)
		tab.canClose.Store(false)
		a := closeTestApp(tab)
		done := closeCompletion(a)
		a.closeAt(0)
		waitClose(t, done)
		if tab.closes.Load() != 0 || a.ws.Len() != 1 {
			t.Fatal("CanClose was ignored")
		}
	})
}

func TestCloseAllUsesOneSerializedFlow(t *testing.T) {
	first := newCloseTestTab(1, true)
	second := newCloseTestTab(2, true)
	third := newCloseTestTab(3, true)
	a := closeTestApp(first, second, third)
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var prompts atomic.Int32
	a.messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		if prompts.Add(1) == 1 {
			started <- struct{}{}
			<-release
			return mygo.MessageResult{Button: 0}, nil
		}
		return mygo.MessageResult{Button: 2}, nil
	}
	done := closeCompletion(a)
	a.closeAll()
	<-started
	a.closeAll() // A second Cmd+W/menu action must not start another prompt.
	close(release)
	waitClose(t, done)
	if got := prompts.Load(); got != 3 {
		t.Fatalf("prompts = %d, want one per original tab", got)
	}
	if first.saves.Load() != 1 || second.saves.Load() != 0 || third.saves.Load() != 0 {
		t.Fatalf("unexpected saves: %d/%d/%d", first.saves.Load(), second.saves.Load(), third.saves.Load())
	}
	if a.ws.Len() != 0 || first.closes.Load() != 1 || second.closes.Load() != 1 || third.closes.Load() != 1 {
		t.Fatal("Close All did not close the confirmed tabs")
	}
}

func closeEditor(t *testing.T) (*App, *editorTool.Tab) {
	t.Helper()
	reg := workspace.NewRegistry()
	ws := workspace.New(reg)
	reg.Register("plain", editorTool.New(editorTool.Plain, ws))
	tab, err := ws.Open("plain")
	if err != nil {
		t.Fatal(err)
	}
	editor := tab.(*editorTool.Tab)
	editor.SetText("unsaved text")
	return &App{ws: ws}, editor
}

func TestCloseSaveAsOutcomes(t *testing.T) {
	tests := []struct {
		name      string
		path      func(*testing.T) string
		dialogErr error
		wantSaved bool
	}{
		{name: "save", path: func(t *testing.T) string { return filepath.Join(t.TempDir(), "saved.txt") }, wantSaved: true},
		{name: "cancel", path: func(*testing.T) string { return "" }},
		{name: "dialog-error", dialogErr: errors.New("no dialog")},
		{name: "write-error", path: func(t *testing.T) string { return filepath.Join(t.TempDir(), "missing", "saved.txt") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, editor := closeEditor(t)
			a.messageDialog = messageButton(0)
			a.saveDialog = func(opts mygo.SaveDialogOptions) (string, error) {
				if opts.DefaultPath == "" || len(opts.Filters) == 0 {
					t.Errorf("Save As lost the suggested name or filters: %+v", opts)
				}
				if tt.dialogErr != nil || tt.path == nil {
					return "", tt.dialogErr
				}
				return tt.path(t), nil
			}
			done := closeCompletion(a)
			a.closeAt(0)
			waitClose(t, done)
			if tt.wantSaved {
				data, err := os.ReadFile(editor.Location())
				if err != nil || string(data) != "unsaved text" {
					t.Fatalf("saved data = %q, err = %v", data, err)
				}
				if a.ws.Len() != 0 || editor.Dirty() {
					t.Fatal("successful Save As did not close a clean editor")
				}
				return
			}
			if a.ws.Len() != 1 || !editor.Dirty() {
				t.Fatal("canceled/failed Save As discarded the editor or its dirty state")
			}
		})
	}
}

func TestWindowQuitCancellationAndConfirmedRetry(t *testing.T) {
	tab := newCloseTestTab(1, true)
	a := closeTestApp(tab)
	started := make(chan struct{})
	release := make(chan mygo.MessageResult)
	a.messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		close(started)
		return <-release, nil
	}
	done := closeCompletion(a)
	a.beforeQuit(&mygo.QuitEvent{})
	var first mygo.CloseEvent
	a.windowClose(&first)
	if !first.DefaultPrevented() {
		t.Fatal("dirty native Quit was not guarded")
	}
	<-started
	a.quitCanceled() // The native cancellation arrives while our prompt is up.
	if !a.quitRequested {
		t.Fatal("Quit cancellation cleared a close flow still awaiting a decision")
	}
	release <- mygo.MessageResult{Button: 1}
	waitClose(t, done)
	if a.quitRequested || a.closeBusy || a.ws.Len() != 1 {
		t.Fatal("canceling Quit did not preserve the tab and reset its state")
	}

	// A later explicit Quit starts a fresh flow. Don't Save admits exactly the
	// framework's subsequent Quit, whose second window close is not blocked.
	done = closeCompletion(a)
	a.messageDialog = messageButton(2)
	var quits atomic.Int32
	a.quitApp = func() { quits.Add(1) }
	a.beforeQuit(&mygo.QuitEvent{})
	var retry mygo.CloseEvent
	a.windowClose(&retry)
	waitClose(t, done)
	if quits.Load() != 1 || !a.allowWindowClose || a.ws.Len() != 0 {
		t.Fatalf("confirmed Quit: calls=%d allowed=%v tabs=%d", quits.Load(), a.allowWindowClose, a.ws.Len())
	}
	var confirmed mygo.CloseEvent
	a.windowClose(&confirmed)
	if confirmed.DefaultPrevented() {
		t.Fatal("the explicitly confirmed second close was blocked")
	}
	a.windowClosed()
	a.windowClosed()
	if tab.closes.Load() != 1 || a.allowWindowClose || a.quitRequested || a.sessionEnding {
		t.Fatal("OnClosed cleanup was not idempotent or left stale state")
	}
}

func TestSessionEndingAndCleanCloseDoNotPrompt(t *testing.T) {
	t.Run("session-ending", func(t *testing.T) {
		tab := newCloseTestTab(1, true)
		a := closeTestApp(tab)
		a.messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
			t.Fatal("session termination attempted an asynchronous prompt")
			return mygo.MessageResult{}, nil
		}
		a.beforeQuit(&mygo.QuitEvent{SessionEnding: true})
		var event mygo.CloseEvent
		a.windowClose(&event)
		if event.DefaultPrevented() {
			t.Fatal("an uncancelable OS session termination was prevented")
		}
		a.windowClosed()
		if tab.closes.Load() != 1 || tab.saves.Load() != 0 || a.sessionEnding {
			t.Fatal("session cleanup did not close synchronously and reset state")
		}
	})
	t.Run("clean", func(t *testing.T) {
		tab := newCloseTestTab(1, false)
		a := closeTestApp(tab)
		var event mygo.CloseEvent
		a.windowClose(&event)
		if event.DefaultPrevented() || a.closeBusy {
			t.Fatal("a clean window was made to prompt")
		}
		a.windowClosed()
		if tab.closes.Load() != 1 || a.ws.Len() != 0 {
			t.Fatal("a clean native close did not clean up remaining tabs")
		}
	})
}
