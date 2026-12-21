module github.com/rabobank/cfs-plugin

go 1.27.5

replace golang.org/x/net => golang.org/x/net v0.65.0

require (
	code.cloudfoundry.org/cli/v8 v8.19.1
	github.com/cloudfoundry/go-cfclient/v3 v3.1.0
	github.com/rabobank/cf-plugins v1.0.1
)

require golang.org/x/oauth2 v0.38.0 // indirect
