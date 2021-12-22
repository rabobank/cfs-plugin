package commands

import (
	"fmt"

	"code.cloudfoundry.org/cli/plugin"
)

func DeleteSecret(cliConnection plugin.CliConnection, command *CfsCommand) error {
	fmt.Println("Going to delete a secret")

	if command.Parameters == nil || len(command.Parameters) < 1 {
		return WrongUsageError
	}

	return nil
}
