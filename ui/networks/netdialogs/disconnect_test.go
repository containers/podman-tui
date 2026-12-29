package netdialogs

import (
	"fmt"

	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.podman.io/podman/v6/pkg/domain/entities"
)

var _ = Describe("network disconnect", func() {
	var ui *dialogtest.UI
	var netDisconnectDialog *NetworkDisconnectDialog

	BeforeEach(func() {
		netDisconnectDialog = NewNetworkDisconnectDialog()
		netDisconnectDialog.Display()
		ui = dialogtest.New(netDisconnectDialog)
	})

	It("display", func() {
		Expect(netDisconnectDialog.IsDisplay()).To(Equal(true))
		Expect(netDisconnectDialog.focusElement).To(Equal(netDisconnectContainerFocus))
	})

	It("set focus", func() {
		ui.Focus(netDisconnectDialog)
		Expect(netDisconnectDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		netDisconnectDialog.SetCancelFunc(cancelFunc)
		netDisconnectDialog.focusElement = netConnectFormFocus
		ui.Focus(netDisconnectDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("disconnect button selected", func() {
		disconnectWants := "disconnect selected"
		disconnectAction := "disconnect init"
		cancelFunc := func() {
			disconnectAction = disconnectWants
		}
		netDisconnectDialog.SetDisconnectFunc(cancelFunc)
		netDisconnectDialog.focusElement = netConnectFormFocus
		ui.Focus(netDisconnectDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(disconnectWants).To(Equal(disconnectAction))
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

		netDisconnectDialog.SetContainers(containerList)
		_, cnt := netDisconnectDialog.container.GetCurrentOption()

		expectedContainer := fmt.Sprintf("%s (%s)", containerList[0].ID[0:12], containerList[0].Names[0])
		Expect(expectedContainer).To(Equal(cnt))
	})

	It("get disconnect options", func() {

		var (
			netName = "network01"
			netID   = "001122334455"
		)

		containerList := make([]entities.ListContainer, 0)
		containerList = append(containerList, entities.ListContainer{
			ID:    "f7db5ff00f23f7db5ff00f23",
			Names: []string{"container01"},
		})
		containerList = append(containerList, entities.ListContainer{
			ID:    "a92c29b48f32a92c29b48f32",
			Names: []string{"container02"},
		})

		netDisconnectDialog.Hide()
		ui.Draw()
		netDisconnectDialog.SetContainers(containerList)
		ui.Draw()
		netDisconnectDialog.SetNetworkInfo(netID, netName)
		netDisconnectDialog.Display()
		ui.Draw()
		ui.Focus(netDisconnectDialog)

		// container
		ui.Press(tcell.KeyEnter)
		ui.Press(tcell.KeyDown)
		ui.Press(tcell.KeyEnter)

		networkName, containerID := netDisconnectDialog.GetDisconnectOptions()
		Expect(containerID).To(Equal(containerList[1].ID[0:12]))
		Expect(networkName).To(Equal(netName))
	})

	It("hide", func() {
		netDisconnectDialog.Hide()
		Expect(netDisconnectDialog.IsDisplay()).To(Equal(false))
	})
})
