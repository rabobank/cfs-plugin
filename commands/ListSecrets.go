package commands

import (
	"fmt"

	"code.cloudfoundry.org/cli/plugin"
)

func ListSecrets(cliConnection plugin.CliConnection, command *CfsCommand) error {
	fmt.Println("Going to list secrets ")

	service, e := cliConnection.GetService(command.ServiceName)
	if e != nil {
		return e
	}

	fmt.Println(service)

	return nil
}
