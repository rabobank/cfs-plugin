package main

import (
	"fmt"
	"os"
	"strconv"

	"code.cloudfoundry.org/cli/v8/plugin"
	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/commands"
	"github.com/rabobank/cf-plugins"
)

// Release builds override these defaults with linker flags.
var (
	versionMajor = "0"
	versionMinor = "0"
	versionPatch = "0"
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
		Name: "cloud-foundry-services",
		Version: plugin.VersionType{
			Major: parseVersionPart(versionMajor),
			Minor: parseVersionPart(versionMinor),
			Build: parseVersionPart(versionPatch),
		},
		MinCliVersion: plugin.VersionType{Major: 8, Minor: 0, Build: 0},
		Commands:      commands.Commands.Commands(),
	}
}

func parseVersionPart(part string) int {
	value, err := strconv.Atoi(part)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid plugin version component %q: %v\n", part, err)
		return 0
	}
	return value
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
