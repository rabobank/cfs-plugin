package commands

import (
	"encoding/json"
	"fmt"

	"code.cloudfoundry.org/cli/plugin"
)

func AddSecret(cliConnection plugin.CliConnection, command *CfsCommand) error {
	fmt.Println("Going to add a secret ")

	values := make(map[string]string)
	switch len(command.Parameters) {
	case 1:
		json.Unmarshal([]byte(command.Parameters[0]), values)
	case 2:
		values[command.Parameters[0]] = command.Parameters[1]
	default:
		return WrongUsageError
	}

	return nil
}
