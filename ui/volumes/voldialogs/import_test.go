package voldialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("volume import", func() {
	var ui *dialogtest.UI
	var volImportDialog *VolumeImportDialog

	BeforeEach(func() {
		volImportDialog = NewVolumeImportDialog()
		volImportDialog.Display()
		ui = dialogtest.New(volImportDialog)
	})

	It("display", func() {
		Expect(volImportDialog.IsDisplay()).To(Equal(true))
		Expect(volImportDialog.focusElement).To(Equal(volumeImportSourceFieldFocus))
	})

	It("initdata", func() {
		volImportDialog.source.SetText("source")
		volImportDialog.volume.SetText("volume")

		volImportDialog.initData()

		Expect(volImportDialog.source.GetText()).To(Equal(""))
		Expect(volImportDialog.volume.GetText()).To(Equal(""))
		Expect(volImportDialog.focusElement).To(Equal(volumeImportSourceFieldFocus))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}

		volImportDialog.SetCancelFunc(cancelFunc)
		volImportDialog.focusElement = volumeImportFormFieldFocus
		ui.Focus(volImportDialog)
		ui.Press(tcell.KeyEnter)

		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("import button selected", func() {
		importWants := "import selected"
		importAction := "import init"
		importFunc := func() {
			importAction = importWants
		}

		volImportDialog.SetImportFunc(importFunc)
		volImportDialog.focusElement = volumeImportFormFieldFocus
		ui.Focus(volImportDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)

		Expect(importAction).To(Equal(importWants))
	})

	It("import source", func() {
		source := "source.tar"
		volImportDialog.Hide()
		volImportDialog.Display()
		ui.Focus(volImportDialog)

		ui.Type(source)

		importSource := volImportDialog.VolumeImportSource()

		Expect(importSource).To(Equal(source))
	})

	It("hide", func() {
		volImportDialog.Hide()
		Expect(volImportDialog.IsDisplay()).To(Equal(false))
	})
})
