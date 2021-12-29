package commands

import (
	"encoding/json"
	"fmt"

	"code.cloudfoundry.org/cli/plugin/models"
	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/util"
)

func AddSecret(service *plugin_models.GetService_Model, token string, command *CfsCommand) error {

	var secrets map[string]string
	switch len(command.Parameters) {
	case 1:
		// let's validate the json
		secrets = make(map[string]string)
		if e := json.Unmarshal([]byte(command.Parameters[0]), &secrets); e != nil {
			return e
		}
	case 2:
		secrets = map[string]string{command.Parameters[0]: command.Parameters[1]}
	default:
		return BadCommandSyntaxError
	}

	bytes, e := json.Marshal(secrets)
	if e != nil {
		return e
	}

	url := ConfigServerActionUrl(service, "add", command)

	_, e = util.Request(url).Sending("application/json").
		Accepting("application/json").
		WithAuthorization(token).PostContent(bytes)
	if e != nil {
		return e
	}

	fmt.Println("OK")
	return nil
}
