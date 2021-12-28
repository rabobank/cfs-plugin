package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	plugin_models "code.cloudfoundry.org/cli/plugin/models"
	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/util"
)

func ListSecrets(service *plugin_models.GetService_Model, token string, command *CfsCommand) error {
	fmt.Println("Going to list secrets ")

	url := service.DashboardUrl[:len(service.DashboardUrl)-10] + "/secrets/list"
	if command.Apps != nil {
		url = url + "?apps=" + strings.Join(command.Apps, ",")
		if command.Profiles != nil {
			url = url + "&profiles=" + strings.Join(command.Profiles, ",")
			if command.Labels != nil {
				url = url + "&labels=" + strings.Join(command.Labels, ",")
			}
		}
	}

	body, e := util.Request(url).
		Accepting("application/json").
		WithAuthorization(token).Get()
	if e != nil {
		return e
	}

	secrets := new(bytes.Buffer)
	json.Indent(secrets, body, "", " ")
	fmt.Println(secrets.String())
	return nil
}
