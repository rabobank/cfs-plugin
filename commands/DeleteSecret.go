package commands

import (
	"encoding/json"
	"fmt"

	plugins "github.com/rabobank/cf-plugins"
	"github.com/rabobank/cfs-plugin/util"
)

func DeleteSecret(connection plugins.CliConnection, command *CfsCommand) error {
	token, e := connection.AccessToken()
	if e != nil {
		return e
	}

	service, e := validateServiceInstance(connection, command.Target)
	if e != nil {
		return e
	}

	if len(command.Parameters) < 1 {
		return BadCommandSyntaxError
	}

	bytes, e := json.Marshal(command.Parameters)
	if e != nil {
		return e
	}

	url := ConfigServerActionUrl(service, "delete", command)

	_, e = util.Request(url).Sending("application/json").
		Accepting("application/json").
		WithAuthorization(token).DeleteContent(bytes)
	if e != nil {
		return e
	}

	fmt.Println("Existing secrets from given list deleted.")
	return nil
}
