package main

import (
	"errors"
	"testing"

	plugin_models "code.cloudfoundry.org/cli/plugin/models"
	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/mocks"
	"github.com/golang/mock/gomock"
)

// TestValidateService function to test the service validation that runs when the plugin is invoked for a config-server
func TestValidateService(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	cliConnection := mocks.NewMockCliConnection(controller)

	t.Run("Test calling with an invalid service", func(t *testing.T) {
		cliConnection.EXPECT().GetService(gomock.Eq("invalid")).Return(plugin_models.GetService_Model{}, errors.New("invalid service"))
		_, e := validateServiceInstance(cliConnection, "invalid")
		if e == nil || e.Error() != "invalid service" {
			t.Error("Expected validation of non-existing service to fail")
		}
	})

	t.Run("Test calling with an in progress service", func(t *testing.T) {
		service := plugin_models.GetService_Model{
			LastOperation: plugin_models.GetService_LastOperation{State: "in progress"},
		}
		cliConnection.EXPECT().GetService(gomock.Eq("service-in-progress")).Return(service, nil)
		_, e := validateServiceInstance(cliConnection, "invalid")
		if e == nil || e.Error() != "operation in progress" {
			t.Error("Expected validation of service operation in progress to fail")
		}
	})

	t.Run("Test calling service with no dashboard", func(t *testing.T) {
		service := plugin_models.GetService_Model{
			LastOperation: plugin_models.GetService_LastOperation{State: "finished"},
		}
		cliConnection.EXPECT().GetService(gomock.Eq("service-in-progress")).Return(service, nil)
		_, e := validateServiceInstance(cliConnection, "invalid")
		if e == nil || e.Error() != "invalid service" {
			t.Error("Expected validation of non-existing service to fail")
		}
	})

	t.Run("Test calling with an invalid service", func(t *testing.T) {
		cliConnection.EXPECT().GetService(gomock.Eq("invalid")).Return(plugin_models.GetService_Model{}, errors.New("invalid service"))
		_, e := validateServiceInstance(cliConnection, "invalid")
		if e == nil || e.Error() != "invalid service" {
			t.Error("Expected validation of non-existing service to fail")
		}
	})

	validateServiceInstance(cliConnection, "service-in-progress")
	validateServiceInstance(cliConnection, "incompatible-service")
	validateServiceInstance(cliConnection, "valid")
}
