package dialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("error dialog", func() {
	var errorDialog *ErrorDialog
	var ui *dialogtest.UI

	BeforeEach(func() {
		errorDialog = NewErrorDialog()
		errorDialog.Display()
		ui = dialogtest.New(errorDialog)
	})

	It("display", func() {
		Expect(errorDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(errorDialog)
		Expect(errorDialog.HasFocus()).To(Equal(true))
	})

	It("enter button selected", func() {
		enterButton := "initial"
		enterButtonWants := "enter selected"
		enterFunc := func() {
			enterButton = enterButtonWants
		}
		errorDialog.SetDoneFunc(enterFunc)
		ui.Press(tcell.KeyEnter)
		Expect(enterButton).To(Equal(enterButtonWants))
	})

	It("hide", func() {
		errorDialog.SetText("test error")
		errorDialog.Hide()
		Expect(errorDialog.IsDisplay()).To(Equal(false))
		Expect(errorDialog.message).To(Equal(""))
	})
})
