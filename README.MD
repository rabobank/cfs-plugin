# cfs-plugin

[![Latest release](https://img.shields.io/github/v/release/rabobank/cfs-plugin)](https://github.com/rabobank/cfs-plugin/releases/latest)
[![Build and Release](https://github.com/rabobank/cfs-plugin/actions/workflows/test-build-release.yml/badge.svg?branch=main)](https://github.com/rabobank/cfs-plugin/actions/workflows/test-build-release.yml)
[![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)

`cfs-plugin` extends the Cloud Foundry CLI (`cf`). It lets you add, list, and delete secrets in a Config Server service instance, and look up the Azure managed identity associated with a Cloud Foundry space.

## Build from source

Install Go 1.27.5 or newer and Make, then run one of these targets from the repository root:

| Target | Platform | Output directory |
| --- | --- | --- |
| `make linux` | Linux (amd64) | `target/linux_amd64/` |
| `make darwin` | macOS (Intel) | `target/darwin_amd64/` |
| `make apple` | macOS (Apple Silicon) | `target/darwin_arm64/` |
| `make windows` | Windows (amd64) | `target/windows_amd64/` |

Run `make` to build for all four platforms.

You may also simply insect the Makefile and run the build commands as they are.

## Install

Use the binary you built, or download one for your platform from [GitHub Releases](https://github.com/rabobank/cfs-plugin/releases) when available. With the Cloud Foundry CLI installed, pass the path to the binary to `cf install-plugin`. For example, on Apple Silicon:

```sh
cf install-plugin ./target/darwin_arm64/cfs-plugin
cf plugins
```

On Windows, rename a locally built binary to `cfs-plugin.exe` before installing it. On Apple Silicon, `make local-deploy` builds and installs the plugin in one step.

## Commands

Log in with `cf login` and target the right org and space with `cf target -o ORG -s SPACE`. Replace `my-config-server` in the examples with the name of your Config Server service instance.

The three secret commands accept optional `-a APP`, `-p PROFILE`, and `-l BRANCH` flags to scope the request. Each flag accepts a comma-separated list.

### `add-config-server-secrets` (`add-css`)

Add one secret as a name/value pair, or add several as a JSON object with string values:

```sh
cf add-css my-config-server api-key 'example-value'
cf add-css my-config-server -a my-app -p dev '{"api-key":"example-value","client-id":"example-id"}'
```

Be aware that literal secret values entered on the command line can be saved in shell history.

### `list-config-server-secrets` (`ls-css`)

List secret names, not values, grouped by app, profile, and branch. Omit the filters to list all names for the service instance:

```sh
cf ls-css my-config-server
cf ls-css my-config-server -a my-app -p dev
```

### `delete-config-server-secrets` (`del-css`)

Delete one or more secrets by name. Separate multiple names with spaces:

```sh
cf del-css my-config-server -a my-app -p dev api-key client-id
```

### `space-mi`

Show the Azure managed identity ID, name, and object ID for the current space or a named space in the current org:

```sh
cf space-mi
cf space-mi my-space
```

Use `-s SERVICE_OFFERING` and `-p SERVICE_PLAN` to override the defaults (`cf.config-hub` and `standard`).
