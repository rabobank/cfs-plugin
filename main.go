package main

import (
	"fmt"
	"os"

	"code.cloudfoundry.org/cli/v8/plugin"
	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/commands"
	"github.com/rabobank/cf-plugins"
)

type CfsPlugin struct{}

func (c *CfsPlugin) Execute(cliConnection plugins.CliConnection, args []string) {
	if args[0] == "CLI-MESSAGE-UNINSTALL" {
		return
	}

	command, e := commands.ParseCommand(args)
	if e != nil {
		fmt.Println(e)
		os.Exit(1)
	}

	if e = command(cliConnection); e != nil {
		fmt.Println("FAILED!")
		fmt.Println(e)
		os.Exit(1)
	}
}

func (c *CfsPlugin) GetMetadata() plugin.PluginMetadata {
	return plugin.PluginMetadata{
		Name:          "cloud-foundry-services",
		Version:       plugin.VersionType{Major: 1, Minor: 1, Build: 3},
		MinCliVersion: plugin.VersionType{Major: 6, Minor: 51, Build: 0},
		Commands:      commands.Commands.Commands(),
	}
}

func main() {
	if len(os.Args) == 1 {
		_, _ = fmt.Fprintf(os.Stderr, "This executable is a cf plugin.\n"+
			"Run `cf install-plugin %s` to install it",
			os.Args[0])
		os.Exit(1)
	}

	plugins.Execute(new(CfsPlugin))
}
