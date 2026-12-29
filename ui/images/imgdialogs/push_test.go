package imgdialogs

import (
	"fmt"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("image push", func() {
	var ui *dialogtest.UI
	var imagePushDialog *ImagePushDialog

	BeforeEach(func() {
		imagePushDialog = NewImagePushDialog()
		imagePushDialog.Display()
		ui = dialogtest.New(imagePushDialog)
	})

	It("display", func() {
		Expect(imagePushDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(imagePushDialog)
		Expect(imagePushDialog.HasFocus()).To(Equal(true))
	})

	It("set image info", func() {
		imageID := "imageID"
		imageName := "imageName"
		imageInfoWants := fmt.Sprintf("    %12s (%s)", imageID, imageName)
		imagePushDialog.SetImageInfo(imageID, imageName)

		Expect(imagePushDialog.imageInfo.GetText()).To(Equal(imageInfoWants))
	})

	It("cancel button selected", func() {
		cancelFunc := func() {
			imagePushDialog.Hide()
		}
		imagePushDialog.Hide()
		ui.Draw()
		imagePushDialog.SetCancelFunc(cancelFunc)
		imagePushDialog.Display()
		ui.Draw()
		ui.Focus(imagePushDialog.form)
		ui.Press(tcell.KeyEnter)
		Expect(imagePushDialog.IsDisplay()).To(Equal(false))
	})

	It("push button selected", func() {
		pushButton := "initial"
		pushButtonWants := "push selected"
		commitFunc := func() {
			pushButton = pushButtonWants
		}
		imagePushDialog.Hide()
		ui.Draw()
		imagePushDialog.SetPushFunc(commitFunc)
		imagePushDialog.Display()
		ui.Draw()
		ui.Focus(imagePushDialog.form)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(pushButton).To(Equal(pushButtonWants))
	})

	It("set push handler", func() {
		push := "initial"
		pushWants := "push"
		pushHandler := func() {
			push = pushWants
		}
		imagePushDialog.SetPushFunc(pushHandler)
		imagePushDialog.pushHandler()
		Expect(push).To(Equal(pushWants))
	})

	It("set push handler", func() {
		cancel := "initial"
		cancelWants := "cancel"
		cancelHandler := func() {
			cancel = cancelWants
		}
		imagePushDialog.SetCancelFunc(cancelHandler)
		imagePushDialog.cancelHandler()
		Expect(cancel).To(Equal(cancelWants))
	})

	It("get push options", func() {
		opts := struct {
			Description   string
			Compress      bool
			Format        string
			SkipTLSVerify bool
			Username      string
			Password      string
			Authfile      string
		}{
			Description:   "a", // (256,97,0)
			Format:        "v2v2",
			Compress:      true,
			SkipTLSVerify: true,
			Username:      "c", // (256,99,0)
			Password:      "d", // (256,100,0)
			Authfile:      "e", // (256,101,0)
		}

		imagePushDialog.Hide()
		ui.Draw()
		imagePushDialog.Display()
		//  description field
		ui.Focus(imagePushDialog)
		ui.Type("a")
		// compress field
		imagePushDialog.setFocusElement()
		ui.Draw()
		ui.Focus(imagePushDialog)
		ui.Type(" ")
		// format dropdown
		imagePushDialog.setFocusElement()
		ui.Draw()
		ui.Focus(imagePushDialog)
		ui.Press(tcell.KeyEnter)
		ui.Press(tcell.KeyDown)
		ui.Press(tcell.KeyEnter)
		// skip TLS verify field
		imagePushDialog.setFocusElement()
		ui.Draw()
		ui.Focus(imagePushDialog)
		ui.Type(" ")
		// username field
		imagePushDialog.setFocusElement()
		ui.Draw()
		ui.Focus(imagePushDialog)
		ui.Type("c")
		// password field
		imagePushDialog.setFocusElement()
		ui.Draw()
		ui.Focus(imagePushDialog)
		ui.Type("d")
		// authfile field
		imagePushDialog.setFocusElement()
		ui.Draw()
		ui.Focus(imagePushDialog)
		ui.Type("e")

		// get and check push options
		pushOptions := imagePushDialog.GetImagePushOptions()
		Expect(pushOptions.Destination).To(Equal(opts.Description))
		Expect(pushOptions.Format).To(Equal(opts.Format))
		Expect(pushOptions.Compress).To(Equal(opts.Compress))
		Expect(pushOptions.SkipTLSVerify).To(Equal(opts.SkipTLSVerify))
		Expect(pushOptions.Username).To(Equal(opts.Username))
		Expect(pushOptions.Password).To(Equal(opts.Password))
		Expect(pushOptions.AuthFile).To(Equal(opts.Authfile))
	})
})
