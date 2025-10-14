package commands

import (
	"encoding/json"
	"fmt"

	"dev.azure.com/raboweb/panzer/_git/cfs-plugin/util"
	plugins "github.com/rabobank/cf-plugins"
)

func ListSecrets(connection plugins.CliConnection, command *CfsCommand) error {
	token, e := connection.AccessToken()
	if e != nil {
		return e
	}

	service, e := validateServiceInstance(connection, command.Target)
	if e != nil {
		return e
	}

	url := ConfigServerActionUrl(service, "list", command)

	body, e := util.Request(url).
		Accepting("application/json").
		WithAuthorization(token).Get()
	if e != nil {
		return e
	}

	// let's present it as a tree
	secretsTree := make(map[string]map[string]map[string][]string)
	var secrets []map[string]string
	if e = json.Unmarshal(body, &secrets); e != nil {
		return e
	}

	for _, secret := range secrets {
		appName := secret["app"]
		appSecrets, found := secretsTree[appName]
		if !found {
			appSecrets = make(map[string]map[string][]string)
			secretsTree[appName] = appSecrets
		}

		profileName := secret["profile"]
		appProfileSecrets, found := appSecrets[profileName]
		if !found {
			appProfileSecrets = make(map[string][]string)
			appSecrets[profileName] = appProfileSecrets
		}

		labelName := secret["label"]
		appProfileLabelSecrets, found := appProfileSecrets[labelName]
		if !found {
			appProfileSecrets[labelName] = []string{secret["name"]}
		} else {
			appProfileSecrets[labelName] = append(appProfileLabelSecrets, secret["name"])
		}
	}

	tidySecrets, e := json.MarshalIndent(secretsTree, "", "  ")
	fmt.Println(string(tidySecrets))
	return nil
}
