package sysdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("system connection add", func() {
	var ui *dialogtest.UI
	var connAddDialog *AddConnectionDialog

	BeforeEach(func() {
		connAddDialog = NewAddConnectionDialog()
		connAddDialog.Display()
		ui = dialogtest.New(connAddDialog)
	})

	It("display", func() {
		Expect(connAddDialog.IsDisplay()).To(Equal(true))
		Expect(connAddDialog.focusElement).To(Equal(connNameFieldFocus))
	})

	It("set focus", func() {
		ui.Focus(connAddDialog)
		Expect(connAddDialog.HasFocus()).To(Equal(true))
	})

	It("has focus", func() {
		connAddDialog.focusElement = connNameFieldFocus
		ui.Focus(connAddDialog)
		Expect(connAddDialog.HasFocus()).To(Equal(true))

		connAddDialog.focusElement = connURIFieldFocus
		ui.Focus(connAddDialog)
		Expect(connAddDialog.HasFocus()).To(Equal(true))

		connAddDialog.focusElement = connIdentityFieldFocus
		ui.Focus(connAddDialog)
		Expect(connAddDialog.HasFocus()).To(Equal(true))
	})

	It("add button selected", func() {
		addWants := "add selected"
		addAction := "add init"

		addFunc := func() {
			addAction = addWants
		}

		connAddDialog.SetAddFunc(addFunc)
		connAddDialog.focusElement = connNameFieldFocus
		ui.Focus(connAddDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(addWants).To(Equal(addAction))
	})

	It("hide", func() {
		connAddDialog.Hide()
		Expect(connAddDialog.IsDisplay()).To(Equal(false))
	})

	It("get items", func() {
		connAddDialog.Hide()
		ui.Draw()
		connAddDialog.Display()
		ui.Focus(connAddDialog)

		connAddDialog.focusElement = connNameFieldFocus
		ui.Focus(connAddDialog)
		ui.Type("a")

		connAddDialog.focusElement = connURIFieldFocus
		ui.Focus(connAddDialog)
		ui.Type("b")

		connAddDialog.focusElement = connIdentityFieldFocus
		ui.Focus(connAddDialog)
		ui.Type("c")

		name, uri, identiry := connAddDialog.GetItems()
		Expect(name).To(Equal("a"))
		Expect(uri).To(Equal("b"))
		Expect(identiry).To(Equal("c"))
	})
})
