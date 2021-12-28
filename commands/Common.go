package commands

import (
	"strings"

	plugin_models "code.cloudfoundry.org/cli/plugin/models"
)

func ConfigServerActionUrl(service *plugin_models.GetService_Model, action string, command *CfsCommand) string {

	url := service.DashboardUrl[:len(service.DashboardUrl)-10] + "/secrets/" + action
	if command.Apps != nil {
		url = url + "?apps=" + strings.Join(command.Apps, ",")
		if command.Profiles != nil {
			url = url + "&profiles=" + strings.Join(command.Profiles, ",")
			if command.Labels != nil {
				url = url + "&labels=" + strings.Join(command.Labels, ",")
			}
		}
	}

	return url
}
