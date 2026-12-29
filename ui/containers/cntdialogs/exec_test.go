package cntdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("container exec", func() {
	var ui *dialogtest.UI
	var execDialog *ContainerExecDialog

	BeforeEach(func() {
		execDialog = NewContainerExecDialog()
		execDialog.Display()
		ui = dialogtest.New(execDialog)
	})

	It("display", func() {
		Expect(execDialog.IsDisplay()).To(Equal(true))
		Expect(execDialog.focusElement).To(Equal(execCommandFieldFocus))
	})

	It("set focus", func() {
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))
	})

	It("has focus", func() {
		execDialog.focusElement = execInteractiveFieldFocus
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))

		execDialog.focusElement = execTtyFieldFocus
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))

		execDialog.focusElement = execPrivilegedFieldFocus
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))

		execDialog.focusElement = execWorkingDirFieldFocus
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))

		execDialog.focusElement = execEnvVariablesFieldFocus
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))

		execDialog.focusElement = execEnvFileFieldFocus
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))

		execDialog.focusElement = execUserFieldFocus
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))

		execDialog.focusElement = execDetachFieldFocus
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))

		execDialog.focusElement = execFormFieldFocus
		ui.Focus(execDialog)
		Expect(execDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		execDialog.SetCancelFunc(cancelFunc)
		execDialog.focusElement = execFormFieldFocus
		ui.Focus(execDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("exec options", func() {
		execDialog.focusElement = execCommandFieldFocus
		ui.Focus(execDialog)
		ui.Type("c")

		opts := execDialog.ContainerExecOptions()
		Expect(opts.Cmd[0]).To(Equal("c"))
	})

	It("hide", func() {
		execDialog.Hide()
		Expect(execDialog.IsDisplay()).To(Equal(false))
	})
})
