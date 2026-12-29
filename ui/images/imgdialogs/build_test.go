package imgdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("image build", func() {
	var ui *dialogtest.UI
	var buildDialog *ImageBuildDialog

	BeforeEach(func() {
		buildDialog = NewImageBuildDialog()
		buildDialog.Display()
		ui = dialogtest.New(buildDialog)
	})

	It("display", func() {
		Expect(buildDialog.IsDisplay()).To(Equal(true))
		Expect(buildDialog.focusElement).To(Equal(buildDialogContextDirectoryPathFieldFocus))
	})

	It("set focus", func() {
		ui.Focus(buildDialog)
		Expect(buildDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		buildDialog.SetCancelFunc(cancelFunc)
		buildDialog.focusElement = buildDialogFormFocus
		ui.Focus(buildDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("build button selected", func() {
		buildWants := "build selected"
		buildAction := "build init"
		buildFunc := func() {
			buildAction = buildWants
		}
		buildDialog.SetBuildFunc(buildFunc)
		buildDialog.focusElement = buildDialogFormFocus
		ui.Focus(buildDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(buildAction).To(Equal(buildWants))
	})

	It("build options", func() {
		buildDialog.focusElement = buildDialogContextDirectoryPathFieldFocus
		ui.Focus(buildDialog)
		ui.Type("c")

		opts, err := buildDialog.ImageBuildOptions()
		Expect(err).To(BeNil())
		Expect(opts.BuildOptions.ContextDirectory).To(Equal("c"))
	})

	It("hide", func() {
		buildDialog.Hide()
		Expect(buildDialog.IsDisplay()).To(Equal(false))
	})
})
