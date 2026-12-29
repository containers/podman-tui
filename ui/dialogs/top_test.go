package dialogs

import (
	"strings"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("top dialog", func() {
	var topDialog *TopDialog
	var ui *dialogtest.UI

	BeforeEach(func() {
		topDialog = NewTopDialog()
		topDialog.Display()
		ui = dialogtest.New(topDialog)
	})

	It("display", func() {
		Expect(topDialog.IsDisplay()).To(Equal(true))
	})

	It("set title", func() {
		title := "podman"
		topDialog.SetTitle(title)
		Expect(topDialog.layout.GetTitle()).To(Equal(strings.ToUpper(title)))
	})

	It("set focus", func() {
		ui.Focus(topDialog)
		Expect(topDialog.HasFocus()).To(Equal(true))
	})

	It("enter button selected", func() {
		enterButton := "initial"
		enterButtonWants := "enter selected"
		enterFunc := func() {
			enterButton = enterButtonWants
		}
		topDialog.SetCancelFunc(enterFunc)
		ui.Press(tcell.KeyEnter)
		Expect(enterButton).To(Equal(enterButtonWants))
	})

	It("hide", func() {
		topDialog.Hide()
		Expect(topDialog.IsDisplay()).To(Equal(false))
	})

	It("input handler", func() {
		topContent := [][]string{
			{"header", "header", "header", "header", "header", "header", "header", "header"},
			{"row01", "r01_pid", "r01_ppid", "r01_cpu", "r01_elapsed", "r01_tty", "r01_time", "r01_command"},
			{"row02", "r02_pid", "r02_ppid", "r02_cpu", "r02_elapsed", "r02_tty", "r02_time", "r02_command"},
			{"row03", "r03_pid", "r03_ppid", "r03_cpu", "r03_elapsed", "r03_tty", "r03_time", "r03_command"},
		}
		topDialog.UpdateResults(TopPodInfo, "", "", topContent)
		ui.Draw()
		row := 1
		Expect(topDialog.table.GetCell(row, 0).Text).To(Equal(topContent[row][0]))
		ui.Press(tcell.KeyDown)
		currentRow, _ := topDialog.table.GetSelection()
		Expect(currentRow).To(Equal(row + 1))
		ui.Press(tcell.KeyDown)
		currentRow, _ = topDialog.table.GetSelection()
		Expect(currentRow).To(Equal(row + 2))
	})
})
