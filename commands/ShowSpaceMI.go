package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/util"
	"github.com/cloudfoundry/go-cfclient/v3/client"
	plugins "github.com/rabobank/cf-plugins"
)

const (
	DefaultServiceOfferingName = "cf.config-hub"
	DefaultServicePlanName     = "standard"
	MiInfoEndpointAttribute    = "mi-info-endpoint"
)

func ShowSpaceMi(connection plugins.CliConnection, command *CfsCommand) (e error) {
	// fmt.Println("calling show space mi")
	c := connection.CfClient()
	token, e := connection.AccessToken()
	if e != nil {
		return e
	}

	// fmt.Println("have cli connection and token")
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
	// fmt.Println("space GUID:", spaceGuid)

	serviceOfferingName := DefaultServiceOfferingName
	if customServiceOfferingName := command.Switches["s"]; customServiceOfferingName != nil {
		serviceOfferingName = customServiceOfferingName.(string)
	}
	servicePlanName := DefaultServicePlanName
	if customServicePlanName := command.Switches["p"]; customServicePlanName != nil {
		servicePlanName = customServicePlanName.(string)
	}

	// fmt.Println("plan and offering:", serviceOfferingName, servicePlanName)
	plan, e := c.ServicePlans.Single(context.Background(), &client.ServicePlanListOptions{
		Names:                client.Filter{Values: []string{servicePlanName}},
		ServiceOfferingNames: client.Filter{Values: []string{serviceOfferingName}},
	})
	if e != nil {
		fmt.Printf("failed to get service plan %s/%s\n", serviceOfferingName, servicePlanName)
		return e
	}
	if plan.BrokerCatalog.Metadata == nil {
		return fmt.Errorf("service plan has no catalog metadata")
	}

	planMetadata := make(map[string]any)
	if e = json.Unmarshal(*plan.BrokerCatalog.Metadata, &planMetadata); e != nil {
		return fmt.Errorf("could not parse service plan metadata: %w", e)
	}

	miInfoEndpoint, isType := planMetadata[MiInfoEndpointAttribute].(string)
	if !isType || miInfoEndpoint == "" {
		return fmt.Errorf("unable to retrieve %s from service plan metadata", MiInfoEndpointAttribute)
	}

	// fmt.Println("mi info endpoint:", miInfoEndpoint)
	body, e := util.Request(miInfoEndpoint, spaceGuid).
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

	id, isType := result["mi-id"].(string)
	if !isType || id == "" {
		return fmt.Errorf("broker response does not contain a managed identity ID")
	}
	objectId, isType := result["mi-object-id"].(string)
	if !isType || objectId == "" {
		return fmt.Errorf("broker response does not contain a managed identity object ID")
	}

	fmt.Println("ID", id)
	fmt.Println("Name", id[strings.LastIndex(id, "/")+1:])
	fmt.Println("Object ID", objectId)

	return nil
}
