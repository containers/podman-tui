package sysdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("system connection connect", func() {
	var ui *dialogtest.UI
	var connectDialog *ConnectDialog

	BeforeEach(func() {
		connectDialog = NewConnectDialog()
		connectDialog.Display()
		ui = dialogtest.New(connectDialog)
	})

	It("display", func() {
		Expect(connectDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(connectDialog)
		Expect(connectDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		connectDialog.SetCancelFunc(cancelFunc)
		ui.Focus(connectDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("hide", func() {
		connectDialog.Hide()
		Expect(connectDialog.IsDisplay()).To(Equal(false))
	})
})
