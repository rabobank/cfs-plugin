package commands

import (
	"bytes"
	"encoding/json"
	"fmt"

	"code.cloudfoundry.org/cli/plugin/models"
	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/util"
)

func ListSecrets(service *plugin_models.GetService_Model, token string, command *CfsCommand) error {
	url := ConfigServerActionUrl(service, "list", command)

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
