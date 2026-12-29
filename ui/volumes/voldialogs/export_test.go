package voldialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("volume export", func() {
	var ui *dialogtest.UI
	var volExportDialog *VolumeExportDialog

	BeforeEach(func() {
		volExportDialog = NewVolumeExportDialog()
		volExportDialog.Display()
		ui = dialogtest.New(volExportDialog)
	})

	It("display", func() {
		Expect(volExportDialog.IsDisplay()).To(Equal(true))
		Expect(volExportDialog.focusElement).To(Equal(volumeExportOutputFieldFocus))
	})

	It("initdata", func() {
		volExportDialog.output.SetText("output")
		volExportDialog.initData()
		Expect(volExportDialog.output.GetText()).To(Equal(""))
		Expect(volExportDialog.focusElement).To(Equal(volumeExportOutputFieldFocus))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}

		volExportDialog.SetCancelFunc(cancelFunc)
		volExportDialog.focusElement = volumeExportFormFieldFocus
		ui.Focus(volExportDialog)
		ui.Press(tcell.KeyEnter)

		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("export button selected", func() {
		exportWants := "export selected"
		exportAction := "export init"
		exportFunc := func() {
			exportAction = exportWants
		}

		volExportDialog.SetExportFunc(exportFunc)
		volExportDialog.focusElement = volumeExportFormFieldFocus
		ui.Focus(volExportDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)

		Expect(exportAction).To(Equal(exportWants))
	})

	It("export output", func() {
		output := "output.tar"
		volExportDialog.Hide()
		volExportDialog.Display()
		ui.Focus(volExportDialog)

		ui.Type(output)

		exportOutput := volExportDialog.VolumeExportOutput()

		Expect(exportOutput).To(Equal(output))
	})

	It("hide", func() {
		volExportDialog.Hide()
		Expect(volExportDialog.IsDisplay()).To(Equal(false))
	})
})
