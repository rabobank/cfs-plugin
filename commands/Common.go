package commands

import (
	"fmt"
	"strings"

	"code.cloudfoundry.org/cli/cf/errors"
	"code.cloudfoundry.org/cli/plugin"
	plugin_models "code.cloudfoundry.org/cli/plugin/models"
)

func ConfigServerActionUrl(service *plugin_models.GetService_Model, action string, command *CfsCommand) string {

	url := service.DashboardUrl[:len(service.DashboardUrl)-10] + "/secrets/" + action
	var qry string
	for k, v := range command.Switches {
		switch k {
		case "a":
			qry = qry + "&apps=" + v.(string)
		case "p":
			qry = qry + "&profiles=" + v.(string)
		case "l":
			qry = qry + "&labels=" + v.(string)
		}
	}
	if len(qry) > 0 {
		url += "?" + qry[1:]
	}

	fmt.Println(url)
	return url
}

func validateServiceInstance(cliConnection plugin.CliConnection, ServiceName string) (*plugin_models.GetService_Model, error) {
	serviceInstance, e := cliConnection.GetService(ServiceName)
	if e != nil {
		return nil, e
	}

	if serviceInstance.LastOperation.State == "in progress" {
		return nil, errors.New("operation in progress")
	}

	if !strings.HasSuffix(serviceInstance.DashboardUrl, "/dashboard") {
		fmt.Println(serviceInstance)
		return nil, errors.New("unsupported service")
	}

	return &serviceInstance, nil
}
