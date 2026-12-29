package cntdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.podman.io/podman/v6/pkg/domain/entities"
)

var _ = Describe("container stat", func() {
	var ui *dialogtest.UI
	var statDialog *ContainerStatsDialog

	BeforeEach(func() {
		statDialog = NewContainerStatsDialog()
		statChannel := make(chan entities.ContainerStatsReport)
		statStream := true
		statDialog.SetStatsChannel(&statChannel)
		statDialog.SetStatsStream(&statStream)
		statDialog.Display()
		DeferCleanup(func() {
			if statDialog.IsDisplay() {
				statDialog.Hide()
			}
		})
		ui = dialogtest.New(statDialog)
	})

	It("display", func() {
		Expect(statDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(statDialog)
		Expect(statDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		statDialog.SetDoneFunc(cancelFunc)
		ui.Focus(statDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("hide", func() {
		statDialog.Hide()
		Expect(statDialog.IsDisplay()).To(Equal(false))
	})
})
