package imgdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("image search", func() {
	var ui *dialogtest.UI
	var searchDialog *ImageSearchDialog

	BeforeEach(func() {
		searchDialog = NewImageSearchDialog()
		searchDialog.Display()
		ui = dialogtest.New(searchDialog)
	})

	It("display", func() {
		Expect(searchDialog.IsDisplay()).To(Equal(true))
		Expect(searchDialog.focusElement).To(Equal(sInputElement))
	})

	It("set focus", func() {
		ui.Focus(searchDialog)
		Expect(searchDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"

		cancelFunc := func() {
			cancelAction = cancelWants
		}

		searchDialog.SetCancelFunc(cancelFunc)
		searchDialog.focusElement = sInputElement
		ui.Draw()
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(cancelWants).To(Equal(cancelAction))
	})

	It("search options", func() {
		searchDialog.focusElement = sInputElement
		ui.Focus(searchDialog)
		ui.Type("c")

		opts := searchDialog.GetSearchText()
		Expect(opts).To(Equal("c"))
	})

	It("hide", func() {
		searchDialog.Hide()
		Expect(searchDialog.IsDisplay()).To(Equal(false))
	})
})
