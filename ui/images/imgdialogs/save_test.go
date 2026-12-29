package imgdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("image save", func() {
	var ui *dialogtest.UI
	var saveDialog *ImageSaveDialog

	BeforeEach(func() {
		saveDialog = NewImageSaveDialog()
		saveDialog.Display()
		ui = dialogtest.New(saveDialog)
	})

	It("display", func() {
		Expect(saveDialog.IsDisplay()).To(Equal(true))
		Expect(saveDialog.focusElement).To(Equal(imageSaveOutputFocus))
	})

	It("set focus", func() {
		ui.Focus(saveDialog)
		Expect(saveDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		saveDialog.SetCancelFunc(cancelFunc)
		saveDialog.focusElement = imageSaveFormFocus
		ui.Focus(saveDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("save options", func() {
		saveDialog.focusElement = imageSaveOutputFocus
		ui.Focus(saveDialog)
		ui.Type("c")

		opts, err := saveDialog.ImageSaveOptions()
		Expect(err).To(BeNil())
		Expect(opts.Output).To(Equal("c"))
	})

	It("hide", func() {
		saveDialog.Hide()
		Expect(saveDialog.IsDisplay()).To(Equal(false))
	})
})
