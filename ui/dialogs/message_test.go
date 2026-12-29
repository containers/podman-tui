package dialogs

import (
	"strings"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("message dialog", func() {
	var messageDialog *MessageDialog
	const messageText = "this is a test message"
	var ui *dialogtest.UI

	BeforeEach(func() {
		messageDialog = NewMessageDialog(messageText)
		messageDialog.Display()
		ui = dialogtest.New(messageDialog)
	})

	It("display", func() {
		Expect(messageDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(messageDialog)
		Expect(messageDialog.HasFocus()).To(Equal(true))
	})

	It("set title", func() {
		title := "podman"
		messageDialog.SetTitle(title)
		Expect(messageDialog.layout.GetTitle()).To(Equal(strings.ToUpper(title)))
	})

	It("set text", func() {
		messageDialog.SetText(MessageContainerInfo, "ID (NAME)", messageText)
		ui.Draw()
		Expect(messageDialog.textview.GetText(true)).To(Equal(messageText))
	})

	It("set rect", func() {
		x := 0
		y := 0
		width := 50
		height := 20
		// wants
		wWants := 40
		hWants := 10
		xWants := 5
		yWants := 5

		messageDialog.SetRect(x, y, width, height)
		x1, y1, w1, h1 := messageDialog.Box.GetRect()
		Expect(x1).To(Equal(xWants))
		Expect(y1).To(Equal(yWants))
		Expect(w1).To(Equal(wWants))
		Expect(h1).To(Equal(hWants))
	})

	It("cancel button selected", func() {
		cancelButton := "initial"
		cancelButtonWants := "cancel selected"
		cancelFunc := func() {
			cancelButton = cancelButtonWants
		}
		messageDialog.SetCancelFunc(cancelFunc)
		ui.Press(tcell.KeyEsc)
		Expect(cancelButton).To(Equal(cancelButtonWants))
	})

	It("hide", func() {
		messageDialog.SetText(MessageContainerInfo, "ID (NAME)", messageText)
		messageDialog.Hide()
		Expect(messageDialog.IsDisplay()).To(Equal(false))
		Expect(messageDialog.textview.GetText(true)).To(Equal(""))
	})
})
