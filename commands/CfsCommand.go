package commands

import (
	"fmt"
	"strings"

	"code.cloudfoundry.org/cli/cf/errors"
	plugins "github.com/rabobank/cf-plugins"
)

type CfsCommand struct {
	Command    string
	Target     string
	Parameters []string
	Switches   map[string]any
}

var (
	UnknownCommandError   = errors.New("unknown command")
	BadCommandSyntaxError = errors.New("bad command syntax")
)

func parseParameters(commandConfiguration *CommandConfiguration, args []string) (parameters []string, switches map[string]any, e error) {
	switches = make(map[string]any)
	for len(args) > 0 {
		value := args[0]
		args = args[1:]
		if len(value) > 0 && value[0] == '-' {
			swName := value[1:]
			var swValue any
			if equalPosition := strings.Index(swName, "="); equalPosition != -1 {
				swValue = swName[equalPosition+1:]
				swName = swName[:equalPosition]
			}
			swCfg, found := commandConfiguration.Switches[swName]
			if !found {
				return nil, nil, fmt.Errorf("%w: %s", UnknownCommandError, swName)
			}
			if len(swCfg.ValueName) == 0 {
				if swValue != "" {
					return nil, nil, fmt.Errorf("%w: %s", BadCommandSyntaxError, swName)
				} // else it's true
			} else if swValue == nil {
				if len(args) == 0 {
					return nil, nil, fmt.Errorf("%w: %s", BadCommandSyntaxError, swName)
				}
				swValue = args[0]
				args = args[1:]
			}
			if swCfg.Processor != nil {
				swValue = swCfg.Processor(swValue.(string))
			}
			switches[swName] = swValue
		} else {
			parameters = append(parameters, value)
		}
	}
	return parameters, switches, nil
}

func ParseCommand(args []string) (func(plugins.CliConnection) error, error) {

	configuredCommand := Commands[args[0]]
	if configuredCommand == nil {
		return nil, UnknownCommandError
	}

	command := &CfsCommand{
		Command: args[0],
	}

	parameters, switches, e := parseParameters(configuredCommand, args[1:])
	if e != nil {
		return nil, e
	}

	if configuredCommand.TargetMandatory && len(parameters) == 0 {
		return nil, BadCommandSyntaxError
	} else if len(parameters) > 0 {
		command.Target = parameters[0]
		parameters = parameters[1:]
	}
	command.Parameters = parameters
	command.Switches = switches

	return func(connection plugins.CliConnection) error {
		return configuredCommand.Processor(connection, command)
	}, nil
}
