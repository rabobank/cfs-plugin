package conf

import (
	"code.cloudfoundry.org/cli/plugin"
)

var (
	// Variables to identify the build
	CommitHash, VersionTag, BuildTime string
)

const (
	ADD_SECRET = iota
	DEL_SECRET
	LIST_SECRETS
)

var COMMANDS = []plugin.Command{
	{
		Name:     "add-config-server-credhub-secret",
		Alias:    "add-cs",
		HelpText: "Add a credhub secret for config server",
		UsageDetails: plugin.Usage{
			Usage: "\n" +
				"cf add-config-server-credhub-secret <SERVICE_INSTANCE> [-a <APP>] [-r <ROLES>] [-l <BRANCH>] <JSON_OBJECT>\n" +
				"cf add-config-server-credhub-secret <SERVICE_INSTANCE> [-a <APP>] [-r <ROLES>] [-l <BRANCH>] <NAME> <VALUE>\n" +
				"\n" +
				"  SERVICE_INSTANCE - Config server service instance name the secret is being added to.\n" +
				"\n" +
				"  JSON_OBJECT      - A well formed json object of depth 0 (meaning that it's a simple key/value map where value is not an object.\n" +
				"                     This will only be interpreted as a json object it the NAME/VALUE parameters are not provided.\n" +
				"  NAME             - When a VALUE is provided, instead of JSON_OBJECT, this parameter will be interpreted as the name of a secret.\n" +
				"  VALUE            - Secret value.\n" +
				"\n" +
				"  -a <APP>         - Optionally define the app the secret should apply to.\n" +
				"                     If not present the secret will apply to all apps.\n" +
				"  -r <ROLES>       - Optionally define a comma separated list of roles the secret applies to.\n" +
				"                     If not present the secret will apply to all roles.\n" +
				"  -l <BRANCH>      - Optionally define the branch the secret should apply to.\n" +
				"                     If not present the secret will apply to all branches.\n",
		},
	},
	{
		Name:     "delete-config-server-credhub-secret",
		Alias:    "del-cs",
		HelpText: "Delete a credhub secret for config server",
		UsageDetails: plugin.Usage{
			Usage: "\n" +
				"cf delete-config-server-credhub-secret <SERVICE_INSTANCE> [-a <APP>] [-r <ROLES>] [-l <BRANCH>] <NAMES>...\n" +
				"\n" +
				"  SERVICE_INSTANCE - Config server service instance name the secret is being added to.\n" +
				"\n" +
				"  NAMES            - Secret names (property names) to delete from credhub.\n" +
				"\n" +
				"  -a <APP>         - Optionally define a comma separated list of apps from which the secret should be deleted.\n" +
				"                     If not present the secret will be deleted from all apps.\n" +
				"  -r <ROLES>       - Optionally define a comma separated list of roles from which the secret the secret should be deleted.\n" +
				"                     If not present the secret will be deleted from all roles.\n" +
				"  -l <BRANCH>      - Optionally define a comma separated list of branches the secret should be deleted from.\n" +
				"                     If not present the secret will be deleted from all branches.\n",
		},
	},
	{
		Name:     "list-config-server-credhub-secrets",
		Alias:    "ls-cs",
		HelpText: "List all secrets defined in credhub secret for the config server",
		UsageDetails: plugin.Usage{
			Usage: "\n" +
				"cf list-config-server-credhub-secrets <SERVICE_INSTANCE> [-a <APP>] [-r <ROLES>] [-l <BRANCH>]\n" +
				"\n" +
				"  SERVICE_INSTANCE - Config server service instance name the secret is being added to.\n" +
				"\n" +
				"  -a <APP>         - Optionally define a comma separated list of apps to which the listed secrets apply.\n" +
				"  -r <ROLES>       - Optionally define a comma separated list of roles to which the listed secrets apply.\n" +
				"  -l <BRANCH>      - Optionally define a comma separated list of branches to which the listed secrets apply.\n",
		},
	},
}
