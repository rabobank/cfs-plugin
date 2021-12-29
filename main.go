package main

import (
	"fmt"
	"os"
	"strings"

	"code.cloudfoundry.org/cli/cf/errors"
	"code.cloudfoundry.org/cli/plugin"
	plugin_models "code.cloudfoundry.org/cli/plugin/models"
	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/commands"
	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/conf"
)

type CfsPlugin struct{}

func (c *CfsPlugin) Run(cliConnection plugin.CliConnection, args []string) {
	if args[0] == "CLI-MESSAGE-UNINSTALL" {
		return
	}

	command, e := commands.ParseCommand(args)
	if e != nil {
		fmt.Println(e)
		os.Exit(1)
	}

	service, e := validateServiceInstance(cliConnection, command.ServiceName)
	if e != nil {
		fmt.Println(e)
		os.Exit(1)
	}
	token, e := cliConnection.AccessToken()
	if e != nil {
		fmt.Println(e)
		os.Exit(1)
	}

	switch args[0] {
	case conf.COMMANDS[conf.ADD_SECRET].Name:
		e = commands.AddSecret(service, token, command)
	case conf.COMMANDS[conf.DEL_SECRET].Name:
		e = commands.DeleteSecret(service, token, command)
	case conf.COMMANDS[conf.LIST_SECRETS].Name:
		e = commands.ListSecrets(service, token, command)
	default:
		fmt.Println("Unknown Command ", args[0])
	}

	if e != nil {
		fmt.Println("Failed!")
		fmt.Println(e)
		os.Exit(1)
	}
}

func validateServiceInstance(cliConnection plugin.CliConnection, ServiceName string) (*plugin_models.GetService_Model, error) {
	serviceInstance, e := cliConnection.GetService(ServiceName)
	if e != nil {
		return nil, e
	}

	if serviceInstance.LastOperation.State == "in progress" {
		return nil, errors.New("operation in progress")
	}

	if !strings.HasSuffix(serviceInstance.DashboardUrl, "/dashboard") {
		fmt.Println(serviceInstance)
		return nil, errors.New("unsupported service")
	}

	return &serviceInstance, nil
}

func (c *CfsPlugin) GetMetadata() plugin.PluginMetadata {
	return plugin.PluginMetadata{
		Name: "cloud-foundry-services",
		Version: plugin.VersionType{
			Major: 1,
			Minor: 0,
			Build: 0,
		},
		MinCliVersion: plugin.VersionType{
			Major: 6,
			Minor: 51,
			Build: 0,
		},
		Commands: conf.COMMANDS,
	}
}

func main() {
	if len(os.Args) == 1 {
		fmt.Fprintf(os.Stderr, "This executable is a cf plugin.\n"+
			"Run `cf install-plugin %s` to install it",
			os.Args[0])
		os.Exit(1)
	}

	plugin.Start(new(CfsPlugin))
}
