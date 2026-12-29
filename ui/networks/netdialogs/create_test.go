package netdialogs

import (
	"fmt"
	"strings"

	"github.com/containers/podman-tui/pdcs/networks"
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("network create", func() {
	var ui *dialogtest.UI
	var netCreateDialog *NetworkCreateDialog

	BeforeEach(func() {
		netCreateDialog = NewNetworkCreateDialog()
		netCreateDialog.Display()
		ui = dialogtest.New(netCreateDialog)
	})

	It("display", func() {
		Expect(netCreateDialog.IsDisplay()).To(Equal(true))
		Expect(netCreateDialog.focusElement).To(Equal(categoryPagesFocus))
	})

	It("init data", func() {
		netCreateDialog.networkNameField.SetText("sample")
		netCreateDialog.networkLabelsField.SetText("sample")
		netCreateDialog.networkInternalCheckBox.SetChecked(true)
		netCreateDialog.networkDriverField.SetText("sample")
		netCreateDialog.networkDriverOptionsField.SetText("sample")
		netCreateDialog.networkIpv6CheckBox.SetChecked(true)
		netCreateDialog.networkGatewayField.SetText("sample")
		netCreateDialog.networkIPRangeField.SetText("sample")
		netCreateDialog.networkSubnetField.SetText("sample")
		netCreateDialog.networkDisableDNSCheckBox.SetChecked(true)

		netCreateDialog.initData()

		Expect(netCreateDialog.networkNameField.GetText()).To(Equal(""))
		Expect(netCreateDialog.networkLabelsField.GetText()).To(Equal(""))
		Expect(netCreateDialog.networkInternalCheckBox.IsChecked()).To(Equal(false))
		Expect(netCreateDialog.networkDriverField.GetText()).To(Equal(networks.DefaultNetworkDriver()))
		Expect(netCreateDialog.networkDriverOptionsField.GetText()).To(Equal(""))
		Expect(netCreateDialog.networkIpv6CheckBox.IsChecked()).To(Equal(false))
		Expect(netCreateDialog.networkGatewayField.GetText()).To(Equal(""))
		Expect(netCreateDialog.networkIPRangeField.GetText()).To(Equal(""))
		Expect(netCreateDialog.networkSubnetField.GetText()).To(Equal(""))
		Expect(netCreateDialog.networkDisableDNSCheckBox.IsChecked()).To(Equal(false))
	})

	It("set focus", func() {
		ui.Focus(netCreateDialog)
		Expect(netCreateDialog.HasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		netCreateDialog.SetCancelFunc(cancelFunc)
		netCreateDialog.focusElement = formFocus
		ui.Focus(netCreateDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("create button selected", func() {
		createWants := "create selected"
		createAction := "create init"
		cancelFunc := func() {
			createAction = createWants
		}
		netCreateDialog.SetCreateFunc(cancelFunc)
		netCreateDialog.focusElement = formFocus
		ui.Focus(netCreateDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(createAction).To(Equal(createWants))
	})

	It("hide", func() {
		netCreateDialog.Hide()
		ui.Draw()
		Expect(netCreateDialog.IsDisplay()).To(Equal(false))
	})

	It("basic info page next focus", func() {
		netCreateDialog.focusElement = networkNameFieldFocus
		ui.Focus(netCreateDialog)
		netCreateDialog.setBasicInfoPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(networkLabelFieldFocus))

		ui.Focus(netCreateDialog)
		netCreateDialog.setBasicInfoPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(networkInternalCheckBoxFocus))

		ui.Focus(netCreateDialog)
		netCreateDialog.setBasicInfoPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(networkDriverFieldFocus))

		ui.Focus(netCreateDialog)
		netCreateDialog.setBasicInfoPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(networkDriverOptionsFieldFocus))

		ui.Focus(netCreateDialog)
		netCreateDialog.setBasicInfoPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(formFocus))

	})

	It("ip settings page next focus", func() {
		netCreateDialog.setActiveCategory(ipSettingsPageIndex)
		netCreateDialog.focusElement = networkIPv6CheckBoxFocus
		ui.Draw()
		ui.Focus(netCreateDialog)
		netCreateDialog.setIPSettingsPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(networkGatewatFieldFocus))

		ui.Focus(netCreateDialog)
		netCreateDialog.setIPSettingsPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(networkIPRangeFieldFocus))

		ui.Focus(netCreateDialog)
		netCreateDialog.setIPSettingsPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(networkSubnetFieldFocus))

		ui.Focus(netCreateDialog)
		netCreateDialog.setIPSettingsPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(networkDisableDNSCheckBoxFocus))

		ui.Focus(netCreateDialog)
		netCreateDialog.setIPSettingsPageNextFocus()
		Expect(netCreateDialog.focusElement).To(Equal(formFocus))

	})

	It("next category", func() {
		netCreateDialog.Hide()
		netCreateDialog.Display()
		ui.Draw()
		ui.Focus(netCreateDialog)
		netCreateDialog.nextCategory()
		Expect(netCreateDialog.activePageIndex).To(Equal(ipSettingsPageIndex))
		netCreateDialog.nextCategory()
		Expect(netCreateDialog.activePageIndex).To(Equal(basicInfoPageIndex))
	})

	It("previous category", func() {
		netCreateDialog.Hide()
		netCreateDialog.Display()
		ui.Draw()
		ui.Focus(netCreateDialog)
		netCreateDialog.previousCategory()
		Expect(netCreateDialog.activePageIndex).To(Equal(ipSettingsPageIndex))
		netCreateDialog.previousCategory()
		Expect(netCreateDialog.activePageIndex).To(Equal(basicInfoPageIndex))
	})

	It("create options", func() {
		netName := "testnet"
		netLabel := struct {
			key   string
			value string
		}{key: "labelkey", value: "labelvalue"}
		netLabelStr := fmt.Sprintf("%s=%s", netLabel.key, netLabel.value)

		netInternal := true
		netDriver := networks.DefaultNetworkDriver()
		netOption := struct {
			key   string
			value string
		}{key: "optionkey", value: "optionvalue"}
		netOptionStr := fmt.Sprintf("%s=%s", netOption.key, netOption.value)

		ipv6 := true
		gateway := "192.168.1.254"
		iprange := "192.168.1.10 192.168.1.20"
		subnet := "255.255.255.0"
		disableDNS := true

		// set network name
		netCreateDialog.Hide()
		netCreateDialog.Display()
		ui.Focus(netCreateDialog)
		ui.Type(netName)

		// set network labels
		netCreateDialog.setBasicInfoPageNextFocus()
		ui.Focus(netCreateDialog)
		ui.Type(netLabelStr)

		// set internal
		netCreateDialog.setBasicInfoPageNextFocus()
		ui.Focus(netCreateDialog)
		if netInternal {
			ui.Press(tcell.KeyEnter)
			ui.Focus(netCreateDialog)
		}

		// set network options
		netCreateDialog.setBasicInfoPageNextFocus()
		ui.Draw()
		ui.Focus(netCreateDialog)
		netCreateDialog.setBasicInfoPageNextFocus()
		ui.Draw()
		ui.Focus(netCreateDialog)
		ui.Type(netOptionStr)

		// switch to ip settings page
		netCreateDialog.nextCategory()
		netCreateDialog.focusElement = networkIPv6CheckBoxFocus
		ui.Focus(netCreateDialog)

		// set IPv6
		if ipv6 {
			ui.Press(tcell.KeyEnter)
			ui.Focus(netCreateDialog)
		}

		// set gateway
		netCreateDialog.setIPSettingsPageNextFocus()
		ui.Draw()
		ui.Focus(netCreateDialog)
		ui.Type(gateway)

		// set ip range
		netCreateDialog.setIPSettingsPageNextFocus()
		ui.Draw()
		ui.Focus(netCreateDialog)
		ui.Type(iprange)

		// set sebnet
		netCreateDialog.setIPSettingsPageNextFocus()
		ui.Draw()
		ui.Focus(netCreateDialog)
		ui.Type(subnet)

		// set disable DNS
		netCreateDialog.setIPSettingsPageNextFocus()
		ui.Draw()
		ui.Focus(netCreateDialog)
		if disableDNS {
			ui.Press(tcell.KeyEnter)
			ui.Focus(netCreateDialog)
		}

		networkCreateOptions := netCreateDialog.NetworkCreateOptions()
		Expect(networkCreateOptions.Name).To(Equal(netName))
		netLabelValue := networkCreateOptions.Labels[netLabel.key]
		Expect(netLabelValue).To(Equal(netLabel.value))
		Expect(networkCreateOptions.Internal).To(Equal(netInternal))
		Expect(networkCreateOptions.Drivers).To(Equal(netDriver))
		netOptionValue := networkCreateOptions.DriversOptions[netOption.key]
		Expect(netOptionValue).To(Equal(netOption.value))
		Expect(networkCreateOptions.IPv6).To(Equal(ipv6))
		Expect(networkCreateOptions.Gateways[0]).To(Equal(gateway))
		iprangeSplited := strings.Split(iprange, " ")
		for i := 0; i < len(networkCreateOptions.IPRanges); i++ {
			Expect(networkCreateOptions.IPRanges[i]).To(Equal(iprangeSplited[i]))
		}
		Expect(networkCreateOptions.Subnets[0]).To(Equal(subnet))
		Expect(networkCreateOptions.DisableDNS).To(Equal(disableDNS))
	})
})
