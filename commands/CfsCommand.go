package commands

import (
	"strings"

	"code.cloudfoundry.org/cli/cf/errors"
)

type CfsCommand struct {
	Command     string
	ServiceName string
	Apps        []string
	Profiles    []string
	Labels      []string
	Parameters  []string
}

var (
	MissingServiceInstanceError = errors.New("missing service instance name")
	BadCommandSyntaxError       = errors.New("bad command syntax")
	WrongUsageError             = errors.New("wrong usage")
)

func ParseCommand(args []string) (*CfsCommand, error) {

	if len(args) < 2 {
		return nil, MissingServiceInstanceError
	}

	command := &CfsCommand{
		Command:     args[0],
		ServiceName: args[1],
	}

	// TODO check if using the flag package is appropriate for this parsing
	i := 2
	length := len(args)
	for ; i < length; i++ {
		sw := args[i]
		if len(sw) > 0 && sw[0] == '-' {
			if i == length {
				return nil, BadCommandSyntaxError
			}
		} else {
			break
		}
		i++
		values := strings.Split(args[i], ",")
		for j, app := range values {
			values[j] = strings.TrimSpace(app)
		}
		switch sw {
		case "-a":
			command.Apps = values
		case "-p":
			command.Profiles = values
		case "-l":
			command.Labels = values
		default:
			return nil, BadCommandSyntaxError
		}
	}

	if i < length {
		command.Parameters = args[i:]
	}

	return command, nil
}
