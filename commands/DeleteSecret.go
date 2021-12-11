package commands

import (
	"fmt"

	"code.cloudfoundry.org/cli/plugin"
)

func DeleteSecret(cliConnection plugin.CliConnection, args []string) error {
	fmt.Println("Going to delete a secret")

	parameters := parseArgs(args)

	if parameters.values == nil || len(parameters.values) < 1 {
		return WrongUsageError
	}

	return nil
}
