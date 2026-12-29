package cntdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("container restore", func() {
	var ui *dialogtest.UI
	var restoreDialog *ContainerRestoreDialog

	BeforeEach(func() {
		restoreDialog = NewContainerRestoreDialog()
		restoreDialog.Display()
		ui = dialogtest.New(restoreDialog)
	})

	It("display", func() {
		Expect(restoreDialog.IsDisplay()).To(Equal(true))
		Expect(restoreDialog.focusElement).To(Equal(cntRestoreContainersFocus))
	})

	It("set focus", func() {
		ui.Focus(restoreDialog)
		Expect(restoreDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		restoreDialog.SetCancelFunc(cancelFunc)
		restoreDialog.focusElement = cntRestoreFormFocus
		ui.Focus(restoreDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("restore button selected", func() {
		restoreWants := "restore selected"
		restoreAction := "restore init"
		cancelFunc := func() {
			restoreAction = restoreWants
		}
		restoreDialog.SetRestoreFunc(cancelFunc)
		restoreDialog.focusElement = cntRestoreFormFocus
		ui.Focus(restoreDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(restoreAction).To(Equal(restoreWants))
	})

	It("restore set containers", func() {
		cntList := [][]string{
			{"aaaaaaaaaaaa", "cnt01"},
			{"bbbbbbbbbbbb", "cnt02"},
		}

		restoreDialog.SetContainers(cntList)
		restoreDialog.Display()
		ui.Draw()

		optionCount := restoreDialog.containers.GetOptionCount()
		Expect(optionCount).To(Equal(len(cntList) + 1))
	})

	It("restore set pods", func() {
		podList := [][]string{
			{"aaaaaaaaaaaa", "pod01"},
			{"bbbbbbbbbbbb", "pod02"},
		}

		restoreDialog.SetPods(podList)
		restoreDialog.Display()
		ui.Draw()

		optionCount := restoreDialog.pods.GetOptionCount()
		Expect(optionCount).To(Equal(len(podList) + 1))
	})

	It("restore get options", func() {
		cntList := [][]string{
			{"aaaaaaaaaaaa", "cnt01"},
			{"bbbbbbbbbbbb", "cnt02"},
		}
		podList := [][]string{
			{"aaaaaaaaaaaa", "pod01"},
			{"bbbbbbbbbbbb", "pod02"},
		}
		restoreDialog.SetContainers(cntList)
		restoreDialog.SetPods(podList)
		restoreDialog.Display()
		ui.Draw()
		ui.Focus(restoreDialog)
		// container
		ui.Press(tcell.KeyEnter)
		ui.Press(tcell.KeyDown)
		ui.Press(tcell.KeyEnter)

		// pod
		restoreDialog.setFocusElement()
		ui.Draw()
		ui.Focus(restoreDialog)
		ui.Press(tcell.KeyEnter)
		ui.Press(tcell.KeyDown)
		ui.Press(tcell.KeyEnter)

		// name
		restoreDialog.setFocusElement()
		ui.Draw()
		ui.Focus(restoreDialog)
		// publish
		restoreDialog.setFocusElement()
		ui.Draw()
		ui.Focus(restoreDialog)
		// Import
		restoreDialog.setFocusElement()
		ui.Draw()
		ui.Focus(restoreDialog)

		for i := 0; i < 8; i++ {
			restoreDialog.setFocusElement()
			ui.Draw()
			ui.Focus(restoreDialog)
			ui.Press(tcell.KeyEnter)
		}

		restoreOpts := restoreDialog.GetRestoreOptions()

		Expect(restoreOpts.ContainerID).To(Equal(cntList[0][0]))
		Expect(restoreOpts.PodID).To(Equal(podList[0][0]))
		Expect(restoreOpts.Keep).To(Equal(true))
		Expect(restoreOpts.IgnoreStaticIP).To(Equal(true))
		Expect(restoreOpts.IgnoreStaticMAC).To(Equal(true))
		Expect(restoreOpts.FileLocks).To(Equal(true))
		Expect(restoreOpts.PrintStats).To(Equal(true))
		Expect(restoreOpts.TCPEstablished).To(Equal(true))
		Expect(restoreOpts.IgnoreVolumes).To(Equal(true))
		Expect(restoreOpts.IgnoreRootfs).To(Equal(true))

	})

	It("hide", func() {
		restoreDialog.Hide()
		Expect(restoreDialog.IsDisplay()).To(Equal(false))
	})
})
