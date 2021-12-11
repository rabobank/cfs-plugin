package main

import (
	"fmt"
	"os"

	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/conf"
	"github.com/cloudfoundry/cli/plugin"
)

type CfsPlugin struct{}

func (c *CfsPlugin) Run(cliConnection plugin.CliConnection, args []string) {
	switch args[0] {
	case conf.COMMANDS[conf.SET_SECRET].Name:
		fmt.Println("Going to add a secret ")
	case conf.COMMANDS[conf.DEL_SECRET].Name:
		fmt.Println("Going to delete a secret")
	case conf.COMMANDS[conf.LIST_SECRET].Name:
		fmt.Println("Going to list secrets ")
	default:
		fmt.Println("Unknown Command ", args[0])
	}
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
