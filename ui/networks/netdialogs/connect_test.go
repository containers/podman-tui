package netdialogs

import (
	"fmt"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.podman.io/podman/v6/pkg/domain/entities"
)

var _ = Describe("network connect", func() {
	var ui *dialogtest.UI
	var netConnectDialog *NetworkConnectDialog

	BeforeEach(func() {
		netConnectDialog = NewNetworkConnectDialog()
		netConnectDialog.Display()
		ui = dialogtest.New(netConnectDialog)
	})

	It("display", func() {
		Expect(netConnectDialog.IsDisplay()).To(Equal(true))
		Expect(netConnectDialog.focusElement).To(Equal(netConnectContainerFocus))
	})

	It("set focus", func() {
		ui.Focus(netConnectDialog)
		Expect(netConnectDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		netConnectDialog.SetCancelFunc(cancelFunc)
		netConnectDialog.focusElement = netConnectFormFocus
		ui.Focus(netConnectDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("connect button selected", func() {
		connectWants := "connect selected"
		connectAction := "connect init"
		cancelFunc := func() {
			connectAction = connectWants
		}
		netConnectDialog.SetConnectFunc(cancelFunc)
		netConnectDialog.focusElement = netConnectFormFocus
		ui.Focus(netConnectDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(connectAction).To(Equal(connectWants))
	})

	It("set containers", func() {
		containerList := make([]entities.ListContainer, 0)
		containerList = append(containerList, entities.ListContainer{
			ID:    "f7db5ff00f23f7db5ff00f23",
			Names: []string{"container01"},
		})
		containerList = append(containerList, entities.ListContainer{
			ID:    "a92c29b48f32a92c29b48f32",
			Names: []string{"container02"},
		})

		netConnectDialog.SetContainers(containerList)
		_, cnt := netConnectDialog.container.GetCurrentOption()

		expectedContainer := fmt.Sprintf("%s (%s)", containerList[0].ID[0:12], containerList[0].Names[0])
		Expect(expectedContainer).To(Equal(cnt))
	})

	It("get connect options", func() {
		opts := struct {
			alias string
			ipv4  string
			ipv6  string
			mac   string
		}{
			alias: "a", // (256,97,0)
			ipv4:  "c", // (256,99,0)
			ipv6:  "d", // (256,100,0)
			mac:   "e", // (256,101,0)
		}
		containerList := make([]entities.ListContainer, 0)
		containerList = append(containerList, entities.ListContainer{
			ID:    "f7db5ff00f23f7db5ff00f23",
			Names: []string{"container01"},
		})
		containerList = append(containerList, entities.ListContainer{
			ID:    "a92c29b48f32a92c29b48f32",
			Names: []string{"container02"},
		})

		netConnectDialog.Hide()
		ui.Draw()
		netConnectDialog.SetContainers(containerList)
		netConnectDialog.Display()
		ui.Focus(netConnectDialog)

		// container
		ui.Press(tcell.KeyEnter)
		ui.Press(tcell.KeyDown)
		ui.Press(tcell.KeyEnter)

		// alias
		netConnectDialog.setFocusElement()
		ui.Draw()
		ui.Focus(netConnectDialog)
		ui.Type("a")

		// ipv4
		netConnectDialog.setFocusElement()
		ui.Draw()
		ui.Focus(netConnectDialog)
		ui.Type("c")

		// ipv6
		netConnectDialog.setFocusElement()
		ui.Draw()
		ui.Focus(netConnectDialog)
		ui.Type("d")

		// mac address
		netConnectDialog.setFocusElement()
		ui.Draw()
		ui.Focus(netConnectDialog)
		ui.Type("e")

		connectOptions := netConnectDialog.GetConnectOptions()
		Expect(connectOptions.Container).To(Equal(containerList[1].ID[0:12]))
		Expect(connectOptions.Aliases[0]).To(Equal(opts.alias))
		Expect(connectOptions.IPv4).To(Equal(opts.ipv4))
		Expect(connectOptions.IPv6).To(Equal(opts.ipv6))
		Expect(connectOptions.MacAddress).To(Equal(opts.mac))
	})

	It("hide", func() {
		netConnectDialog.Hide()
		Expect(netConnectDialog.IsDisplay()).To(Equal(false))
		Expect(netConnectDialog.aliases.GetText()).To(Equal(""))
		Expect(netConnectDialog.ipv4.GetText()).To(Equal(""))
		Expect(netConnectDialog.ipv6.GetText()).To(Equal(""))
		Expect(netConnectDialog.macAddr.GetText()).To(Equal(""))
	})
})
