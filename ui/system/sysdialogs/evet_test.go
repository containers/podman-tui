package sysdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("system event", func() {
	var ui *dialogtest.UI
	var eventDialog *EventsDialog

	BeforeEach(func() {
		eventDialog = NewEventDialog()
		eventDialog.Display()
		ui = dialogtest.New(eventDialog)
	})

	It("display", func() {
		Expect(eventDialog.IsDisplay()).To(Equal(true))
		Expect(eventDialog.focusElement).To(Equal(formFieldHasFocus))
	})

	It("set focus", func() {
		ui.Focus(eventDialog)
		Expect(eventDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		eventDialog.SetCancelFunc(cancelFunc)
		ui.Focus(eventDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("hide", func() {
		eventDialog.Hide()
		Expect(eventDialog.IsDisplay()).To(Equal(false))
	})
})
