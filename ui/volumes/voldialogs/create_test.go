package voldialogs

import (
	"fmt"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("volume create", func() {
	var ui *dialogtest.UI
	var volCreateDialog *VolumeCreateDialog

	BeforeEach(func() {
		volCreateDialog = NewVolumeCreateDialog()
		volCreateDialog.Display()
		ui = dialogtest.New(volCreateDialog)
	})

	It("display", func() {
		Expect(volCreateDialog.IsDisplay()).To(Equal(true))
		Expect(volCreateDialog.focusElement).To(Equal(volumeCreateNameFieldFocus))
	})

	It("initdata", func() {
		volCreateDialog.volumeNameField.SetText("sample")
		volCreateDialog.volumeLabelField.SetText("sample")
		volCreateDialog.volumeDriverField.SetText("sample")
		volCreateDialog.volumeDriverOptionsField.SetText("sample")
		volCreateDialog.volumeUIDField.SetText("sample")
		volCreateDialog.volumeGIDField.SetText("sample")

		volCreateDialog.initData()

		Expect(volCreateDialog.volumeNameField.GetText()).To(Equal(""))
		Expect(volCreateDialog.volumeLabelField.GetText()).To(Equal(""))
		Expect(volCreateDialog.volumeDriverField.GetText()).To(Equal(""))
		Expect(volCreateDialog.volumeDriverOptionsField.GetText()).To(Equal(""))
		Expect(volCreateDialog.volumeUIDField.GetText()).To(Equal(""))
		Expect(volCreateDialog.volumeGIDField.GetText()).To(Equal(""))
	})

	It("set focus", func() {
		ui.Focus(volCreateDialog)
		Expect(volCreateDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		volCreateDialog.SetCancelFunc(cancelFunc)
		volCreateDialog.focusElement = volumeCreateFormFocus
		ui.Focus(volCreateDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("create button selected", func() {
		createWants := "create selected"
		createAction := "create init"
		createFunc := func() {
			createAction = createWants
		}

		volCreateDialog.SetCreateFunc(createFunc)
		volCreateDialog.focusElement = volumeCreateFormFocus
		ui.Focus(volCreateDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)

		Expect(createAction).To(Equal(createWants))
	})

	It("hide", func() {
		volCreateDialog.Hide()
		Expect(volCreateDialog.IsDisplay()).To(Equal(false))
	})

	It("next focus element", func() {
		volCreateDialog.Hide()
		ui.Draw()
		volCreateDialog.Display()

		ui.Focus(volCreateDialog)
		Expect(volCreateDialog.volumeNameField.HasFocus()).To(Equal(true))

		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		Expect(volCreateDialog.volumeLabelField.HasFocus()).To(Equal(true))

		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		Expect(volCreateDialog.volumeDriverField.HasFocus()).To(Equal(true))

		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		Expect(volCreateDialog.volumeDriverOptionsField.HasFocus()).To(Equal(true))

		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		Expect(volCreateDialog.volumeUIDField.HasFocus()).To(Equal(true))

		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		Expect(volCreateDialog.volumeGIDField.HasFocus()).To(Equal(true))
	})

	It("create options", func() {
		volName := "testvol"
		volUID := "1000"
		volGID := "1000"

		volLabel := struct {
			key   string
			value string
		}{key: "labelkey", value: "labelvalue"}

		volLabelStr := fmt.Sprintf("%s=%s", volLabel.key, volLabel.value)
		volDriver := "testdriver"
		volOption := struct {
			key   string
			value string
		}{key: "optionkey", value: "optionvalue"}

		volOptionStr := fmt.Sprintf("%s=%s", volOption.key, volOption.value)

		volCreateDialog.Hide()
		ui.Draw()
		volCreateDialog.Display()
		ui.Focus(volCreateDialog)
		// enter volume name
		ui.Type(volName)
		// enter volume label
		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		ui.Type(volLabelStr)

		// enter volume driver
		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		ui.Type(volDriver)

		// enter volume options
		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		ui.Type(volOptionStr)

		// enter volume uid
		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		ui.Type(volUID)

		// enter volume gid
		volCreateDialog.nextFocus()
		ui.Focus(volCreateDialog)
		ui.Type(volGID)

		volCreateOptions, err := volCreateDialog.VolumeCreateOptions()
		Expect(err).To(BeNil())
		Expect(volCreateOptions.Name).To(Equal(volName))
		volLabelValue := volCreateOptions.Labels[volLabel.key]
		Expect(volLabelValue).To(Equal(volLabel.value))
		Expect(volCreateOptions.Driver).To(Equal(volDriver))
		volOptionValue := volCreateOptions.DriverOptions[volOption.key]
		Expect(volOptionValue).To(Equal(volOption.value))

	})
})
