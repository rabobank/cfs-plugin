package commands

import (
	"encoding/json"
	"fmt"

	"code.cloudfoundry.org/cli/plugin"
)

func AddSecret(cliConnection plugin.CliConnection, args []string) error {
	fmt.Println("Going to add a secret ")

	parameters := parseArgs(args)

	values := make(map[string]string)
	switch len(parameters.values) {
	case 1:
		json.Unmarshal([]byte(parameters.values[0]), values)
	case 2:
		values[parameters.values[0]] = parameters.values[1]
	default:
		return WrongUsageError
	}

	return nil
}
