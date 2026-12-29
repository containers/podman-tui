package sysdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("system df", func() {
	var ui *dialogtest.UI
	var dfDialog *DfDialog

	BeforeEach(func() {
		dfDialog = NewDfDialog()
		dfDialog.Display()
		ui = dialogtest.New(dfDialog)
	})

	It("display", func() {
		Expect(dfDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(dfDialog)
		Expect(dfDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		dfDialog.SetCancelFunc(cancelFunc)
		ui.Focus(dfDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("hide", func() {
		dfDialog.Hide()
		Expect(dfDialog.IsDisplay()).To(Equal(false))
	})
})
