package imgdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("image history", func() {
	var ui *dialogtest.UI
	var historyDialog *ImageHistoryDialog

	BeforeEach(func() {
		historyDialog = NewImageHistoryDialog()
		historyDialog.Display()
		ui = dialogtest.New(historyDialog)
	})

	It("display", func() {
		Expect(historyDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(historyDialog)
		Expect(historyDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"

		cancelFunc := func() {
			cancelAction = cancelWants
		}

		historyDialog.SetCancelFunc(cancelFunc)
		ui.Draw()
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(cancelWants).To(Equal(cancelAction))
	})

	It("hide", func() {
		historyDialog.Hide()
		Expect(historyDialog.IsDisplay()).To(Equal(false))
	})
})
