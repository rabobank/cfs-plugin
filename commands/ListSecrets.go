package commands

import (
	"fmt"

	"code.cloudfoundry.org/cli/plugin"
)

func ListSecrets(cliConnection plugin.CliConnection, args []string) error {
	fmt.Println("Going to list secrets ")

	parameters := parseArgs(args)

	if parameters.values != nil && len(parameters.values) > 0 {
		return WrongUsageError
	}

	return nil
}
