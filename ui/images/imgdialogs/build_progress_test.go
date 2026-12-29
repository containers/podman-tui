package imgdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("image build progress", func() {
	var ui *dialogtest.UI
	var buildProgressDialog *ImageBuildProgressDialog

	BeforeEach(func() {
		buildProgressDialog = NewImageBuildProgressDialog()
		buildProgressDialog.Display()
		DeferCleanup(func() {
			if buildProgressDialog.IsDisplay() {
				buildProgressDialog.Hide()
			}
		})
		ui = dialogtest.New(buildProgressDialog)
	})

	It("display", func() {
		Expect(buildProgressDialog.IsDisplay()).To(Equal(true))
	})

	It("set focus", func() {
		ui.Focus(buildProgressDialog)
		Expect(buildProgressDialog.HasFocus()).To(Equal(true))
	})

	It("hide", func() {
		buildProgressDialog.Hide()
		Expect(buildProgressDialog.IsDisplay()).To(Equal(false))
	})
})
