package imgdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("image import", func() {
	var ui *dialogtest.UI
	var importDialog *ImageImportDialog

	BeforeEach(func() {
		importDialog = NewImageImportDialog()
		importDialog.Display()
		ui = dialogtest.New(importDialog)
	})

	It("display", func() {
		Expect(importDialog.IsDisplay()).To(Equal(true))
		Expect(importDialog.focusElement).To(Equal(imageImportPathFocus))
	})

	It("set focus", func() {
		ui.Focus(importDialog)
		Expect(importDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		importDialog.SetCancelFunc(cancelFunc)
		importDialog.focusElement = imageImportFormFocus
		ui.Focus(importDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("import button selected", func() {
		importWants := "import selected"
		importAction := "import init"
		importFunc := func() {
			importAction = importWants
		}
		importDialog.SetImportFunc(importFunc)
		importDialog.focusElement = imageImportFormFocus
		ui.Focus(importDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(importAction).To(Equal(importWants))
	})

	It("import options", func() {
		importDialog.focusElement = imageImportPathFocus
		ui.Focus(importDialog)
		ui.Type("c")

		opts, err := importDialog.ImageImportOptions()
		Expect(err).To(BeNil())
		Expect(opts.Source).To(Equal("c"))
	})

	It("hide", func() {
		importDialog.Hide()
		Expect(importDialog.IsDisplay()).To(Equal(false))
	})
})
