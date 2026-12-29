package cntdialogs

import (
	"github.com/containers/podman-tui/ui/internal/dialogtest"
	"github.com/gdamore/tcell/v2"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("container create", func() {
	var ui *dialogtest.UI
	var createDialog *ContainerCreateDialog

	BeforeEach(func() {
		createDialog = NewContainerCreateDialog(ContainerCreateOnlyDialogMode)
		createDialog.Display()
		ui = dialogtest.New(createDialog)
	})

	It("display", func() {
		Expect(createDialog.IsDisplay()).To(Equal(true))
		Expect(createDialog.focusElement).To(Equal(createCategoryPagesFocus))
	})

	It("set focus", func() {
		ui.Focus(createDialog)
		Expect(createDialog.HasFocus()).To(Equal(true))
	})

	It("dropdown has focus", func() {
		createDialog.focusElement = createContainerImageFieldFocus
		ui.Focus(createDialog)
		Expect(createDialog.dropdownHasFocus()).To(Equal(true))

		createDialog.focusElement = createcontainerPodFieldFocus
		ui.Focus(createDialog)
		Expect(createDialog.dropdownHasFocus()).To(Equal(true))

		createDialog.focusElement = createContainerNetworkFieldFocus
		ui.Focus(createDialog)
		Expect(createDialog.dropdownHasFocus()).To(Equal(true))

		createDialog.focusElement = createContainerImageVolumeFieldFocus
		ui.Focus(createDialog)
		Expect(createDialog.dropdownHasFocus()).To(Equal(true))
	})

	It("cancel button selected", func() {
		cancelWants := "cancel selected"
		cancelAction := "cancel init"
		cancelFunc := func() {
			cancelAction = cancelWants
		}
		createDialog.SetCancelFunc(cancelFunc)
		createDialog.focusElement = createContainerFormFocus
		ui.Focus(createDialog)
		ui.Press(tcell.KeyEnter)
		Expect(cancelAction).To(Equal(cancelWants))
	})

	It("create button selected", func() {
		createWants := "create selected"
		createAction := "create init"
		createFunc := func() {
			createAction = createWants
		}
		createDialog.SetHandlerFunc(createFunc)
		createDialog.Hide()
		createDialog.Display()
		createDialog.focusElement = createContainerFormFocus
		ui.Focus(createDialog)
		ui.Press(tcell.KeyTab)
		ui.Press(tcell.KeyEnter)
		Expect(createAction).To(Equal(createWants))
	})

	It("create options", func() {
		createDialog.focusElement = createContainerNameFieldFocus
		ui.Focus(createDialog)
		ui.Type("c")

		opts := createDialog.ContainerCreateOptions()
		Expect(opts.Name).To(Equal("c"))
	})

	It("setPortPageNextFocus", func() {
		createDialog.focusElement = createContainerPortPublishFieldFocus
		ui.Focus(createDialog)
		createDialog.setPortPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerPortPublishAllFieldFocus))

		ui.Focus(createDialog)
		createDialog.setPortPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerPortExposeFieldFocus))

		ui.Focus(createDialog)
		createDialog.setPortPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerFormFocus))
	})

	It("setNetworkSettingsPageNextFocus", func() {
		createDialog.focusElement = createContainerHostnameFieldFocus
		ui.Focus(createDialog)
		createDialog.setNetworkSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerIPAddrFieldFocus))

		ui.Focus(createDialog)
		createDialog.setNetworkSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerMacAddrFieldFocus))

		ui.Focus(createDialog)
		createDialog.setNetworkSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerNetworkFieldFocus))

		ui.Focus(createDialog)
		createDialog.setNetworkSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerFormFocus))
	})

	It("setSecurityOptionsPageNextFocus", func() {
		createDialog.focusElement = createcontainerSecLabelFieldFocus
		ui.Focus(createDialog)
		createDialog.setSecurityOptionsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerApprarmorFieldFocus))

		ui.Focus(createDialog)
		createDialog.setSecurityOptionsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerSeccompFeildFocus))

		ui.Focus(createDialog)
		createDialog.setSecurityOptionsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createcontainerSecMaskFieldFocus))

		ui.Focus(createDialog)
		createDialog.setSecurityOptionsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createcontainerSecUnmaskFieldFocus))

		ui.Focus(createDialog)
		createDialog.setSecurityOptionsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createcontainerSecNoNewPrivFieldFocus))

		ui.Focus(createDialog)
		createDialog.setSecurityOptionsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerFormFocus))
	})

	It("setUserGroupsPageNextFocus", func() {
		createDialog.focusElement = createContainerUserFieldFocus
		ui.Focus(createDialog)
		createDialog.setUserGroupsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerHostUsersFieldFocus))

		ui.Focus(createDialog)
		createDialog.setUserGroupsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerPasswdEntryFieldFocus))

		ui.Focus(createDialog)
		createDialog.setUserGroupsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerGroupEntryFieldFocus))

		ui.Focus(createDialog)
		createDialog.setUserGroupsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerFormFocus))
	})

	It("setContainerInfoPageNextFocus", func() {
		createDialog.focusElement = createContainerNameFieldFocus
		ui.Focus(createDialog)
		createDialog.setContainerInfoPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerCommandFieldFocus))

		ui.Focus(createDialog)
		createDialog.setContainerInfoPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerImageFieldFocus))

		ui.Focus(createDialog)
		createDialog.setContainerInfoPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createcontainerPodFieldFocus))

		ui.Focus(createDialog)
		createDialog.setContainerInfoPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerLabelsFieldFocus))

		ui.Focus(createDialog)
		createDialog.setContainerInfoPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerPrivilegedFieldFocus))

		ui.Focus(createDialog)
		createDialog.setContainerInfoPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerRemoveFieldFocus))

		ui.Focus(createDialog)
		createDialog.setContainerInfoPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerTimeoutFieldFocus))

		ui.Focus(createDialog)
		createDialog.setContainerInfoPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerSecretFieldFocus))

		ui.Focus(createDialog)
		createDialog.setContainerInfoPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerFormFocus))
	})

	It("setEnvironmentPageNextFocus", func() {
		createDialog.focusElement = createContainerWorkDirFieldFocus
		ui.Focus(createDialog)
		createDialog.setEnvironmentPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerEnvVarsFieldFocus))

		ui.Focus(createDialog)
		createDialog.setEnvironmentPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerEnvFileFieldFocus))

		ui.Focus(createDialog)
		createDialog.setEnvironmentPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerEnvMergeFieldFocus))

		ui.Focus(createDialog)
		createDialog.setEnvironmentPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerUnsetEnvFieldFocus))

		ui.Focus(createDialog)
		createDialog.setEnvironmentPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerEnvHostFieldFocus))

		ui.Focus(createDialog)
		createDialog.setEnvironmentPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerUnsetEnvAllFieldFocus))

		ui.Focus(createDialog)
		createDialog.setEnvironmentPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerUmaskFieldFocus))

		ui.Focus(createDialog)
		createDialog.setEnvironmentPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerFormFocus))
	})

	It("setResourceSettingsPageNextFocus", func() {
		createDialog.focusElement = createContainerMemoryFieldFocus
		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerMemoryReservatoinFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerMemorySwapFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createcontainerMemorySwappinessFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerCPUsFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerCPUSharesFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerCPUPeriodFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerCPURtPeriodFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerCPUQuotaFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerCPURtRuntimeFeildFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerCPUSetCPUsFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerCPUSetMemsFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerShmSizeFieldFocus))

		ui.Focus(createDialog)
		createDialog.setResourceSettingsPageNextFocus()
		Expect(createDialog.focusElement).To(Equal(createContainerShmSizeSystemdFieldFocus))
	})

	It("hide", func() {
		createDialog.Hide()
		Expect(createDialog.IsDisplay()).To(Equal(false))
	})
})
