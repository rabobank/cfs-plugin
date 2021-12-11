package commands

import (
	"strings"

	"code.cloudfoundry.org/cli/cf/errors"
)

var (
	WrongUsageError = errors.New("wrong usage")
)

type Parameters struct {
	command         string
	serviceInstance *string
	apps            []string
	roles           []string
	branches        []string
	values          []string
}

func parseArgs(args []string) *Parameters {
	parameters := &Parameters{command: args[0]}
	i := 1
	for ; i < len(args)-1; i++ {
		switch args[i] {
		case "-a":
			i++
			parameters.apps = strings.Split(args[i], ",")
		case "-r":
			i++
			parameters.roles = strings.Split(args[i], ",")
		case "-l":
			i++
			parameters.branches = strings.Split(args[i], ",")
		default:
			break
		}
	}
	if i < len(args)-1 {
		parameters.values = args[i:]
	}

	return parameters
}
