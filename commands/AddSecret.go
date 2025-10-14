package commands

import (
	"encoding/json"
	"fmt"

	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/util"
	plugins "github.com/rabobank/cf-plugins"
)

func AddSecret(connection plugins.CliConnection, command *CfsCommand) error {
	token, e := connection.AccessToken()
	if e != nil {
		return e
	}

	service, e := validateServiceInstance(connection, command.Target)
	if e != nil {
		return e
	}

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
