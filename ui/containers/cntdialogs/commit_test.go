package cntdialogs

import (
	"fmt"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.podman.io/buildah/define"
)

var _ = Describe("container commit", func() {
	var ui *dialogtest.UI
	var commitDialog *ContainerCommitDialog

	BeforeEach(func() {
		commitDialog = NewContainerCommitDialog()
		commitDialog.Display()
		ui = dialogtest.New(commitDialog)
	})

	It("display", func() {
		Expect(commitDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(commitDialog)
		Expect(commitDialog.HasFocus()).To(Equal(true))
	})

	It("set container info", func() {
		cntID := "cntID"
		cntName := "cntName"
		cntInfoWants := fmt.Sprintf(" %s (%s)", cntID, cntName)
		commitDialog.SetContainerInfo(cntID, cntName)
		Expect(commitDialog.cntInfo.GetText()).To(Equal(cntInfoWants))
	})

	It("cancel button selected", func() {
		cancelFunc := func() {
			commitDialog.Hide()
		}
		commitDialog.Hide()
		ui.Draw()
		commitDialog.SetCancelFunc(cancelFunc)
		commitDialog.Display()
		ui.Draw()
		ui.Focus(commitDialog.form)
		ui.Press(tcell.KeyEnter)
		Expect(commitDialog.IsDisplay()).To(Equal(false))
	})

	It("commit button selected", func() {
		commitButton := "initial"
		commitButtonWants := "commit selected"
		commitFunc := func() {
			commitButton = commitButtonWants
		}
		commitDialog.Hide()
		ui.Draw()
		commitDialog.SetCommitFunc(commitFunc)
		commitDialog.Display()
		ui.Draw()
		ui.Focus(commitDialog.form)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(commitButton).To(Equal(commitButtonWants))
	})

	It("set commit handler", func() {
		commit := "initial"
		commitWants := "commit"
		commitHandler := func() {
			commit = commitWants
		}
		commitDialog.SetCommitFunc(commitHandler)
		commitDialog.commitHandler()
		Expect(commit).To(Equal(commitWants))
	})

	It("set cancel handler", func() {
		cancel := "initial"
		cancelWants := "cancel"
		cancelHandler := func() {
			cancel = cancelWants
		}
		commitDialog.SetCancelFunc(cancelHandler)
		commitDialog.cancelHandler()
		Expect(cancel).To(Equal(cancelWants))
	})

	It("get commit options", func() {
		opts := struct {
			Image   string
			Author  string
			Change  []string
			Format  string
			Squash  bool
			Pause   bool
			Message string
		}{
			Image:   "a",                // (256,97,0)
			Author:  "b",                // (256,98,0)
			Change:  []string{"c", "d"}, // (256,99,0) (256,100,0)
			Format:  define.Dockerv2ImageManifest,
			Squash:  true,
			Pause:   true,
			Message: "e", // (256,101,0)
		}

		commitDialog.Hide()
		ui.Draw()
		commitDialog.Display()
		ui.Draw()
		ui.Focus(commitDialog)
		// image input field
		ui.Type("a")
		// author input field
		commitDialog.setFocusElement()
		ui.Draw()
		ui.Focus(commitDialog)
		ui.Type("b")
		// change input field
		commitDialog.setFocusElement()
		ui.Draw()
		ui.Focus(commitDialog)
		ui.Type("c d")
		// format dropdown
		commitDialog.setFocusElement()
		ui.Draw()
		ui.Focus(commitDialog)
		ui.Press(tcell.KeyEnter)
		ui.Press(tcell.KeyDown)
		ui.Press(tcell.KeyEnter)
		// squash checkbox
		commitDialog.setFocusElement()
		ui.Draw()
		ui.Focus(commitDialog)
		ui.Press(tcell.KeyEnter)
		// pause checkbox
		commitDialog.setFocusElement()
		ui.Draw()
		ui.Focus(commitDialog)
		ui.Press(tcell.KeyEnter)
		// message input field
		commitDialog.setFocusElement()
		ui.Draw()
		ui.Focus(commitDialog)
		ui.Type("e")

		// get and check commit options
		commitOpts := commitDialog.GetContainerCommitOptions()
		Expect(commitOpts.Image).To(Equal(opts.Image))
		Expect(commitOpts.Author).To(Equal(opts.Author))
		Expect(len(commitOpts.Changes)).To(Equal(len(opts.Change)))
		Expect(commitOpts.Changes[0]).To(Equal(opts.Change[0]))
		Expect(commitOpts.Changes[1]).To(Equal(opts.Change[1]))
		Expect(commitOpts.Format).To(Equal(opts.Format))
		Expect(commitOpts.Squash).To(Equal(opts.Squash))
		Expect(commitOpts.Pause).To(Equal(opts.Squash))
		Expect(commitOpts.Message).To(Equal(opts.Message))

	})
})
