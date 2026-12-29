// Package dialogtest drives dialog tests synchronously on a simulated screen.
package dialogtest

import (
	"github.com/gdamore/tcell/v2"
	"github.com/onsi/ginkgo/v2"
	"github.com/rivo/tview"
)

// UI keeps focus, key handling and rendering on the spec's goroutine.
// tview's QueueEvent and Draw use separate queues with no ordering guarantee.
type UI struct {
	app    *tview.Application
	dialog tview.Primitive
}

// New focuses and draws the dialog, then releases its screen after the spec.
func New(dialog tview.Primitive) *UI {
	screen := tcell.NewSimulationScreen("UTF-8")
	app := tview.NewApplication().SetScreen(screen)
	ginkgo.DeferCleanup(screen.Fini)
	app.SetRoot(dialog, true).ForceDraw()

	return &UI{app: app, dialog: dialog}
}

// Draw redraws the dialog immediately.
func (u *UI) Draw() {
	u.app.ForceDraw()
}

// Focus moves focus and redraws the dialog.
func (u *UI) Focus(p tview.Primitive) {
	u.app.SetFocus(p)
	u.Draw()
}

// Press sends one special key.
func (u *UI) Press(key tcell.Key) {
	u.send(tcell.NewEventKey(key, 0, tcell.ModNone))
}

// Type enters text one character at a time.
func (u *UI) Type(text string) {
	for _, r := range text {
		u.send(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}
}

func (u *UI) send(event *tcell.EventKey) {
	// Match tview's dispatch rules and fail at the first missed key.
	if !u.dialog.HasFocus() {
		ginkgo.Fail("cannot send " + event.Name() + " to an unfocused dialog")
	}

	handler := u.dialog.InputHandler()
	if handler == nil {
		ginkgo.Fail("dialog has no input handler")
	}

	handler(event, func(p tview.Primitive) {
		u.app.SetFocus(p)
	})
	u.Draw()
}
