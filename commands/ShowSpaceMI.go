package commands

import (
	"fmt"

	"code.cloudfoundry.org/cli/plugin"
)

func ShowSpaceMi(connection plugin.CliConnection, command *CfsCommand) error {
	fmt.Println(" printing the space-mi")
	return nil
}
