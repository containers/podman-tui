package dialogs

import (
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("progress bar dialog", func() {
	var progressDialog *ProgressDialog

	BeforeEach(func() {
		progressDialog = NewProgressDialog()
	})

	It("advances once per draw while visible", func() {
		screen := tcell.NewSimulationScreen("UTF-8")
		Expect(screen.Init()).To(Succeed())
		DeferCleanup(screen.Fini)

		progressDialog.SetRect(0, 0, 50, 20)
		progressDialog.Display()
		progressDialog.Draw(screen)
		Expect(progressDialog.counterValue).To(Equal(1))

		progressDialog.Hide()
		progressDialog.Draw(screen)
		Expect(progressDialog.counterValue).To(Equal(1))
	})

	It("display", func() {
		progressDialog.Display()
		Expect(progressDialog.IsDisplay()).To(Equal(true))
		Expect(progressDialog.counterValue).To(Equal(0))
	})

	It("set focus", func() {
		progressDialog.Box.Focus(nil)
		Expect(progressDialog.HasFocus()).To(Equal(true))
	})

	It("set title", func() {
		title := "podman"
		progressDialog.SetTitle(title)
		Expect(progressDialog.Box.GetTitle()).To(Equal(title))
	})

	It("set rect", func() {
		x := 0
		y := 0
		width := 50
		height := 20
		// wants
		wWants := prgMinWidth
		hWants := 3 // progress bar has fixed height 3 rows
		spaceWidth := (width - wWants) / 2
		spaceHeight := (height - hWants) / 2
		xWants := x + spaceWidth
		yWants := y + spaceHeight

		// set rects
		progressDialog.SetRect(x, y, width, height)
		// get rects
		x1, y1, w1, h1 := progressDialog.Box.GetRect()
		Expect(x1).To(Equal(xWants))
		Expect(y1).To(Equal(yWants))
		Expect(w1).To(Equal(wWants))
		Expect(h1).To(Equal(hWants))
	})

	It("progress value", func() {
		maxValue := 10
		progressDialog.Display()
		progressDialog.tickStr(maxValue)
		Expect(progressDialog.counterValue).To(Equal(1))
		progressDialog.tickStr(maxValue)
		Expect(progressDialog.counterValue).To(Equal(2))
		for i := 2; i <= maxValue-4; i++ {
			progressDialog.tickStr(maxValue)
		}
		Expect(progressDialog.counterValue).To(Equal(0))
	})

	It("hide", func() {
		progressDialog.Display()
		progressDialog.Hide()
		Expect(progressDialog.IsDisplay()).To(Equal(false))
	})
})
