package commands

import (
	"fmt"
	"strings"

	"code.cloudfoundry.org/cli/cf/errors"
	"code.cloudfoundry.org/cli/plugin"
)

type CfsCommand struct {
	Command    string
	Target     string
	Apps       []string
	Profiles   []string
	Labels     []string
	Parameters []string
	Switches   map[string]any
}

var (
	UnknownCommandError = errors.New("unknown command")
	// MissingServiceInstanceError = errors.New("missing service instance name")
	BadCommandSyntaxError = errors.New("bad command syntax")
	// WrongUsageError             = errors.New("wrong usage")
)

func parseParameters(commandConfiguration *CommandConfiguration, args []string) (parameters []string, switches map[string]any, e error) {
	switches = make(map[string]any)
	for len(args) > 0 {
		value := args[0]
		args = args[1:]
		if len(value) > 0 && value[0] == '-' {
			fmt.Println("processing", value)
			swName := value[1:]
			fmt.Println("switch is", swName)
			var swValue any
			if equalPosition := strings.Index(swName, "="); equalPosition != -1 {
				fmt.Println("switch has equal at", equalPosition)
				swValue = swName[equalPosition+1:]
				fmt.Println("switch has value", swValue)
				swName = swName[:equalPosition]
				fmt.Println("switch name is", swName)
			}
			swCfg, found := commandConfiguration.Switches[swName]
			fmt.Println("switch configuration found:", swCfg, found)
			if !found {
				return nil, nil, fmt.Errorf("%w: %s", UnknownCommandError, swName)
			}
			if len(swCfg.ValueName) == 0 {
				fmt.Println("switch does not expect a value")
				if swValue != "" {
					fmt.Println("but it was already provided", swValue)
					return nil, nil, fmt.Errorf("%w: %s", BadCommandSyntaxError, swName)
				} // else it's true
			} else if swValue == nil {
				fmt.Println("switch expects value and it's still not read")
				if len(args) == 0 {
					fmt.Println("but it was not provided")
					return nil, nil, fmt.Errorf("%w: %s", BadCommandSyntaxError, swName)
				}
				swValue = args[0]
				args = args[1:]
				fmt.Println("switch has value", swValue)
			}
			if swCfg.Processor != nil {
				fmt.Println("switch has processor", swValue)
				swValue = swCfg.Processor(swValue.(string))
				fmt.Println("switch value is", swValue)
			}
			switches[swName] = swValue
		} else {
			parameters = append(parameters, value)
		}
	}
	return parameters, switches, nil
}

func ParseCommand(args []string) (func(plugin.CliConnection) error, error) {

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

	return func(connection plugin.CliConnection) error {
		return configuredCommand.Processor(connection, command)
	}, nil
}
