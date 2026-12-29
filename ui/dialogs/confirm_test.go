package dialogs

import (
	"strings"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("confirm dialog", func() {
	var confirmDialog *ConfirmDialog
	var ui *dialogtest.UI

	BeforeEach(func() {
		confirmDialog = NewConfirmDialog()
		confirmDialog.Display()
		ui = dialogtest.New(confirmDialog)
	})

	It("display", func() {
		Expect(confirmDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(confirmDialog)
		Expect(confirmDialog.HasFocus()).To(Equal(true))
	})

	It("set title", func() {
		title := "podman"
		confirmDialog.SetTitle(title)
		Expect(confirmDialog.layout.GetTitle()).To(Equal(strings.ToUpper(title)))
	})

	It("set confirm text message", func() {
		confirmMsg := "test confirm message line01\ntest confirm message line02"
		confirmMsgWants := "\ntest confirm message line01\ntest confirm message line02"
		confirmDialog.SetText(confirmMsg)
		Expect(confirmDialog.textview.GetText(true)).To(Equal(confirmMsgWants))
	})

	It("keeps long messages within the available height", func() {
		confirmDialog.SetText(strings.Repeat("line\n", 20))
		confirmDialog.SetRect(0, 0, 80, 16)
		_, _, _, height := confirmDialog.Box.GetRect()
		Expect(height).To(Equal(16 - 2*DialogPadding))
	})

	It("enter button selected", func() {
		enterButton := "initial"
		enterButtonWants := "enter selected"
		enterFunc := func() {
			enterButton = enterButtonWants
		}
		confirmDialog.SetSelectedFunc(enterFunc)
		ui.Press(tcell.KeyEnter)
		Expect(enterButton).To(Equal(enterButtonWants))
	})

	It("cancel button selected", func() {
		cancelButton := "initial"
		cancelButtonWants := "cancel selected"
		cancelFunc := func() {
			cancelButton = cancelButtonWants
		}
		confirmDialog.SetCancelFunc(cancelFunc)
		ui.Press(tcell.KeyEsc)
		Expect(cancelButton).To(Equal(cancelButtonWants))
		cancelButton = "initial"
		confirmDialog.Display()
		ui.Draw()
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(cancelButton).To(Equal(cancelButtonWants))
	})

	It("hide", func() {
		confirmDialog.SetText("test message")
		confirmDialog.Hide()
		Expect(confirmDialog.IsDisplay()).To(Equal(false))
		Expect(confirmDialog.message).To(Equal(""))
	})
})
