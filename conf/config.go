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
		Name:     "add-config-server-secrets",
		Alias:    "add-css",
		HelpText: "Add secrets to config server",
		UsageDetails: plugin.Usage{
			Usage: "\n" +
				"cf add-config-server-secrets <SERVICE_INSTANCE> [-a <APP> [-p <PROFILE> [-l <BRANCH>]]] <JSON_OBJECT>\n" +
				"cf add-config-server-secrets <SERVICE_INSTANCE> [-a <APP> [-p <PROFILE> [-l <BRANCH>]]] <NAME> <VALUE>\n" +
				"\n" +
				"  SERVICE_INSTANCE - Config server service instance name the secret is being added to.\n" +
				"\n" +
				"  JSON_OBJECT      - A well formed json object of depth 0 (meaning that it's a simple key/value map where value is not an object.\n" +
				"                     This will only be interpreted as a json object it the NAME/VALUE parameters are not provided.\n" +
				"  NAME             - When a VALUE is provided, instead of JSON_OBJECT, the first parameter will be interpreted as the name of a secret.\n" +
				"  VALUE            - Secret value.\n" +
				"\n" +
				"  -a <APP>         - Optionally define the app the secret should apply to.\n" +
				"                     If not present the secret will apply to all apps (default application).\n" +
				"  -p <PROFILE>     - Optionally define a comma separated list of profiles the secret applies to.\n" +
				"                     If not present the secret will apply to all profiles (default profile).\n" +
				"  -l <BRANCH>      - Optionally define the branch the secret should apply to.\n" +
				"                     If not present the secret will apply to master.\n" +
				"\n" +
				"Note: if no app, profile and branch are given, the secrets will be added to the default context which applies to all configurations.\n",
		},
	},
	{
		Name:     "delete-config-server-secrets",
		Alias:    "del-css",
		HelpText: "Delete a secret from config server",
		UsageDetails: plugin.Usage{
			Usage: "\n" +
				"cf delete-config-server-secrets <SERVICE_INSTANCE> [-a <APP> [-p <PROFILE> [-l <BRANCH>]]] <NAMES>...\n" +
				"\n" +
				"  SERVICE_INSTANCE - Config server service instance name the secret is being deleted from.\n" +
				"\n" +
				"  NAMES            - Secret names (property names) to delete. Multiple name can be provided separated by spaces.\n" +
				"\n" +
				"  -a <APP>         - Optionally define a comma separated list of apps from which the secret should be deleted.\n" +
				"                     If not present the secret will be deleted from the default app configuration.\n" +
				"  -p <PROFILE>     - Optionally define a comma separated list of profiles the secret applies to.\n" +
				"                     If not present the secret will apply to all profiles (default profile).\n" +
				"  -l <BRANCH>      - Optionally define a comma separated list of branches the secret should be deleted from.\n" +
				"                     If not present the secret will be deleted from the master branch.\n" +
				"\n" +
				"Note: if no app, profile and branch are given, the secrets will be deleted from the default configurations.\n",
		},
	},
	{
		Name:     "list-config-server-secrets",
		Alias:    "ls-css",
		HelpText: "List all secrets defined for the config server",
		UsageDetails: plugin.Usage{
			Usage: "\n" +
				"cf list-config-server-secrets <SERVICE_INSTANCE> [-a <APP> [-p <PROFILE> [-l <BRANCH>]]]\n" +
				"\n" +
				"  SERVICE_INSTANCE - Config server service instance name.\n" +
				"\n" +
				"  -a <APP>         - Optionally define a comma separated list of apps to which the listed secrets apply.\n" +
				"  -p <PROFILE>     - Optionally define a comma separated list of profiles to which the listed secrets apply.\n" +
				"  -l <BRANCH>      - Optionally define a comma separated list of branches to which the listed secrets apply.\n" +
				"\n" +
				"Note: if no app, profile and branch are given, all secrets will be listed.\n",
		},
	},
}
