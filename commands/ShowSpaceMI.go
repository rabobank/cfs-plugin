package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/util"
	"github.com/cloudfoundry/go-cfclient/v3/client"
	"github.com/cloudfoundry/go-cfclient/v3/resource"
	plugins "github.com/rabobank/cf-plugins"
)

const (
	DefaultBrokerName = "cfs-broker"
)

func ShowSpaceMi(connection plugins.CliConnection, command *CfsCommand) (e error) {
	c := connection.CfClient()
	token, e := connection.AccessToken()
	if e != nil {
		return e
	}

	var spaceGuid string
	if len(command.Target) == 0 {
		currentSpace, e := connection.GetCurrentSpace()
		if e != nil {
			return e
		}
		spaceGuid = currentSpace.Guid
	} else {
		org, e := connection.GetCurrentOrg()
		if e != nil {
			return e
		}
		space, e := c.Spaces.Single(context.Background(), &client.SpaceListOptions{
			Names:             client.Filter{Values: []string{command.Target}},
			OrganizationGUIDs: client.Filter{Values: []string{org.Guid}},
		})
		if e != nil {
			return e
		}
		spaceGuid = space.GUID
	}

	var broker *resource.ServiceBroker
	brokerName := DefaultBrokerName
	if customBrokerName := command.Switches["b"]; customBrokerName != nil {
		brokerName = customBrokerName.(string)
	}

	broker, e = c.ServiceBrokers.Single(context.Background(), &client.ServiceBrokerListOptions{
		Names: client.Filter{Values: []string{brokerName}},
	})
	if e != nil {
		return
	}

	body, e := util.Request(broker.URL, "mi", "spaces", spaceGuid).
		Accepting("application/json").
		WithAuthorization(token).Get()
	if e != nil {
		return e
	}
	var result map[string]any
	e = json.Unmarshal(body, &result)
	if e != nil {
		return e
	}

	id := result["mi-id"]
	fmt.Println("ID", id)
	fmt.Println("Name", id.(string)[strings.LastIndex(id.(string), "/")+1:])

	return nil
}
