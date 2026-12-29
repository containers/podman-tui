package cntdialogs

import (
	"fmt"
	"strings"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("container checkpoint", func() {
	var ui *dialogtest.UI
	var checkpointDialog *ContainerCheckpointDialog

	BeforeEach(func() {
		checkpointDialog = NewContainerCheckpointDialog()
		checkpointDialog.Display()
		ui = dialogtest.New(checkpointDialog)
	})

	It("display", func() {
		Expect(checkpointDialog.IsDisplay()).To(Equal(true))
		Expect(checkpointDialog.focusElement).To(Equal(cntCheckpointImageFocus))
	})

	It("set focus", func() {
		ui.Focus(checkpointDialog)
		Expect(checkpointDialog.HasFocus()).To(Equal(true))
	})

	It("set container info", func() {
		cntID := "cntID"
		cntName := "cntName"
		cntInfoWants := fmt.Sprintf("%s (%s)", cntID, cntName)
		checkpointDialog.SetContainerInfo(cntID, cntName)
		Expect(strings.TrimSpace(checkpointDialog.containerInfo.GetText())).To(Equal(cntInfoWants))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		checkpointDialog.SetCancelFunc(cancelFunc)
		checkpointDialog.focusElement = cntCheckpointFormFocus
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("checkpoint button selected", func() {
		checkpointWants := "checkpoint selected"
		checkpointAction := "checkpoint init"
		cancelFunc := func() {
			checkpointAction = checkpointWants
		}
		checkpointDialog.SetCheckpointFunc(cancelFunc)
		checkpointDialog.focusElement = cntCheckpointFormFocus
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(checkpointAction).To(Equal(checkpointWants))
	})

	It("get checkpoint options", func() {
		opts := struct {
			createImage    string
			export         string
			filelock       bool
			ignoreRootsFS  bool
			tcpEstablished bool
			keep           bool
			printStats     bool
			preCheckpoint  bool
			leaveRunning   bool
			withPrevious   bool
		}{
			createImage:    "a", // (256,97,0)
			export:         "c", // (256,99,0)
			filelock:       true,
			ignoreRootsFS:  true,
			tcpEstablished: true,
			keep:           true,
			printStats:     true,
			leaveRunning:   true,
			withPrevious:   true,
			preCheckpoint:  true,
		}

		checkpointDialog.Hide()
		ui.Draw()
		checkpointDialog.Display()
		ui.Draw()
		ui.Focus(checkpointDialog)

		// image
		ui.Type("a")

		// export
		checkpointDialog.setFocusElement()
		ui.Draw()
		ui.Focus(checkpointDialog)
		ui.Type("c")

		// create file lock
		checkpointDialog.setFocusElement()
		ui.Draw()
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyEnter)

		// ignore rootfs
		checkpointDialog.setFocusElement()
		ui.Draw()
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyEnter)

		// tcp established
		checkpointDialog.setFocusElement()
		ui.Draw()
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyEnter)

		// pre checkpoint
		checkpointDialog.setFocusElement()
		ui.Draw()
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyEnter)

		// print stats
		checkpointDialog.setFocusElement()
		ui.Draw()
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyEnter)

		// keep
		checkpointDialog.setFocusElement()
		ui.Draw()
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyEnter)

		// leave running
		checkpointDialog.setFocusElement()
		ui.Draw()
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyEnter)

		// withPrevious
		checkpointDialog.setFocusElement()
		ui.Draw()
		ui.Focus(checkpointDialog)
		ui.Press(tcell.KeyEnter)

		checkpointOptions := checkpointDialog.GetCheckpointOptions()
		Expect(checkpointOptions.CreateImage).To(Equal(opts.createImage))
		Expect(checkpointOptions.Export).To(Equal(opts.export))
		Expect(checkpointOptions.FileLocks).To(Equal(opts.filelock))
		Expect(checkpointOptions.IgnoreRootFs).To(Equal(opts.ignoreRootsFS))
		Expect(checkpointOptions.TCPEstablished).To(Equal(opts.tcpEstablished))
		Expect(checkpointOptions.Keep).To(Equal(opts.keep))
		Expect(checkpointOptions.PrintStats).To(Equal(opts.printStats))
		Expect(checkpointOptions.PreCheckpoint).To(Equal(opts.preCheckpoint))
		Expect(checkpointOptions.LeaveRunning).To(Equal(opts.leaveRunning))
		Expect(checkpointOptions.WithPrevious).To(Equal(opts.withPrevious))

	})

	It("hide", func() {
		checkpointDialog.Hide()
		Expect(checkpointDialog.IsDisplay()).To(Equal(false))
	})
})
