package dialogs

import (
	"fmt"
	"strings"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("input dialog", func() {
	var inputDialog *SimpleInputDialog
	var ui *dialogtest.UI

	BeforeEach(func() {
		inputDialog = NewSimpleInputDialog("")
		inputDialog.Display()
		ui = dialogtest.New(inputDialog)
	})

	It("display", func() {
		Expect(inputDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(inputDialog)
		Expect(inputDialog.HasFocus()).To(Equal(true))
	})

	It("set title", func() {
		title := "podman"
		inputDialog.SetTitle(title)
		Expect(inputDialog.layout.GetTitle()).To(Equal(strings.ToUpper(title)))
	})

	It("set label", func() {
		label := "label01"
		inputDialog.SetLabel(label)
		Expect(inputDialog.input.GetLabel()).To(Equal(label + ": "))
	})

	It("set select button label", func() {
		buttonLabel := "Add"
		inputDialog.SetSelectButtonLabel(buttonLabel)
		selectButton := inputDialog.form.GetButton(inputDialog.form.GetButtonCount() - 1)
		Expect(selectButton.GetLabel()).To(Equal(buttonLabel))
	})

	It("set layout height", func() {
		hasDesc := true
		inputDialog.setLayout(hasDesc)
		Expect(inputDialog.height).To(Equal(siDialogHeight))

		hasDesc = false
		inputDialog.setLayout(hasDesc)
		Expect(inputDialog.height).To(Equal(siDialogHeight - 2))
	})

	It("set description", func() {
		description := "test description"
		inputDialog.SetDescription(description)
		wantedDesc := fmt.Sprintf("\n%s", description)
		Expect(inputDialog.textview.GetText(true)).To(Equal(wantedDesc))
		Expect(inputDialog.height).To(Equal(siDialogHeight))

		description = ""
		inputDialog.SetDescription(description)
		wantedDesc = "\n"
		Expect(inputDialog.textview.GetText(true)).To(Equal(wantedDesc))
		Expect(inputDialog.height).To(Equal(siDialogHeight - 2))
	})

	It("set and get input", func() {
		inputText := "podman"
		inputDialog.SetInputText(inputText)
		Expect(inputDialog.GetInputText()).To(Equal(inputText))
	})

	It("enter button selected", func() {
		enterButton := "initial"
		enterButtonWants := "enter selected"
		enterFunc := func() {
			enterButton = enterButtonWants
		}
		inputDialog.SetSelectedFunc(enterFunc)
		ui.Press(tcell.KeyEnter)
		Expect(enterButton).To(Equal(enterButtonWants))
	})

	It("cancel button selected", func() {
		cancelButton := "initial"
		cancelButtonWants := "cancel selected"
		cancelFunc := func() {
			cancelButton = cancelButtonWants
		}
		inputDialog.SetCancelFunc(cancelFunc)
		ui.Press(tcell.KeyEsc)
		Expect(cancelButton).To(Equal(cancelButtonWants))
	})

	It("hide", func() {
		inputDialog.SetInputText("podman")
		inputDialog.Hide()
		Expect(inputDialog.IsDisplay()).To(Equal(false))
		Expect(inputDialog.input.GetText()).To(Equal(""))
	})

	It("input handler", func() {
		selectButton := inputDialog.form.GetButton(inputDialog.form.GetButtonCount() - 1)
		cancelButton := inputDialog.form.GetButton(inputDialog.form.GetButtonCount() - 2)
		Expect(inputDialog.input.HasFocus()).To(Equal(true))
		ui.Press(tcell.KeyTab)
		Expect(cancelButton.HasFocus()).To(Equal(true))
		ui.Press(tcell.KeyTab)
		Expect(selectButton.HasFocus()).To(Equal(true))
		ui.Press(tcell.KeyTab)
		Expect(inputDialog.input.HasFocus()).To(Equal(true))
	})
})
