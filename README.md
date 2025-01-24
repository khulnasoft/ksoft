# KSoft

![KSoft](docs/assets/ksoft-logo.png)

KSoft is an open source KhulnaSoft CLI tool bringing KhulnaSoft to your terminal next to where you are already working with `git` and your code without switching between windows and browser tabs. Work with issues, merge requests, **watch running pipelines directly from your CLI** among other features.

`ksoft` is available for repositories hosted on KhulnaSoft.com and self-managed KhulnaSoft instances. `ksoft` supports multiple authenticated KhulnaSoft instances and automatically detects the authenticated hostname from the remotes available in the working Git directory.

![command example](docs/assets/ksoftgettingstarted.gif)

## Table of contents

- [Table of contents](#table-of-contents)
- [Requirements](#requirements)
- [Usage](#usage)
- [Demo](#demo)
- [Documentation](#documentation)
- [Installation](#installation)
  - [Homebrew](#homebrew)
  - [Other installation methods](#other-installation-methods)
  - [Building from source](#building-from-source)
    - [Prerequisites for building from source](#prerequisites-for-building-from-source)
- [Authentication](#authentication)
- [Configuration](#configuration)
- [Environment variables](#environment-variables)
- [Issues](#issues)
- [Contributing](#contributing)
- [Inspiration](#inspiration)

## Requirements

`ksoft` officially supports KhulnaSoft versions 16.0 and later. Certain commands might require
more recent versions. While many commands might work properly in KhulnaSoft versions
15.x and earlier, no support is provided for these versions.

## Usage

To get started with `ksoft`:

1. Follow the [installation instructions](#installation) appropriate for your operating system.
1. [Authenticate](#authentication) into your instance of KhulnaSoft.
1. Optional. Configure `ksoft` further to meet your needs:
   - 1Password users can configure it to [authenticate to `ksoft`](https://developer.1password.com/docs/cli/shell-plugins/gitlab/).
   - Set any needed global, per-project, or per-host [configuration](#configuration).
   - Set any needed [environment variables](#environment-variables).

You're ready!

### Core commands

Run `ksoft --help` to view a list of core commands in your terminal.

- [`ksoft alias`](docs/source/alias)
- [`ksoft api`](docs/source/api)
- [`ksoft auth`](docs/source/auth)
- [`ksoft changelog`](docs/source/changelog)
- [`ksoft check-update`](docs/source/check-update)
- [`ksoft ci`](docs/source/ci)
- [`ksoft cluster`](docs/source/cluster)
- [`ksoft completion`](docs/source/completion)
- [`ksoft config`](docs/source/config)
- [`ksoft duo`](docs/source/duo)
- [`ksoft incident`](docs/source/incident)
- [`ksoft issue`](docs/source/issue)
- [`ksoft label`](docs/source/label)
- [`ksoft mr`](docs/source/mr)
- [`ksoft release`](docs/source/release)
- [`ksoft repo`](docs/source/repo)
- [`ksoft schedule`](docs/source/schedule)
- [`ksoft snippet`](docs/source/snippet)
- [`ksoft ssh-key`](docs/source/ssh-key)
- [`ksoft stack`](docs/source/stack)
- [`ksoft user`](docs/source/user)
- [`ksoft variable`](docs/source/variable)

Commands follow this pattern:

```shell
ksoft <command> <subcommand> [flags]
```

Many core commands also have sub-commands. Some examples:

- List merge requests assigned to you: `ksoft mr list --assignee=@me`
- List review requests for you: `ksoft mr list --reviewer=@me`
- Approve a merge request: `ksoft mr approve 235`
- Create an issue, and add milestone, title, and label: `ksoft issue create -m release-2.0.0 -t "My title here" --label important`

### KhulnaSoft Duo for the CLI

The KhulnaSoft CLI also provides support for KhulnaSoft Duo AI/ML powered features. These include:

- [`ksoft duo ask`](docs/source/duo/ask.md)

Use `ksoft duo ask` to ask questions about `git` commands. It can help you remember a
command you forgot, or provide suggestions on how to run commands to perform other tasks.

## Demo

[![asciicast](https://asciinema.org/a/368622.svg)](https://asciinema.org/a/368622)

## Documentation

Read the [documentation](docs/source/index.md) for usage instructions or check out `ksoft help`.

## Installation

Download a binary suitable for your OS at the [releases page](https://gitlab.com/khulnasoft-org/cli/-/releases).
Other installation methods depend on your operating system.

### Homebrew

Homebrew is the officially supported package manager for macOS, Linux, and Windows (through [Windows Subsystem for Linux](https://learn.microsoft.com/en-us/windows/wsl/install))

- Homebrew
  - Install with: `brew install ksoft`
  - Update with: `brew upgrade ksoft`

### Other installation methods

Other options to install the KhulnaSoft CLI that may not be officially supported or are maintained by the community are [also available](docs/installation_options.md).

### Building from source

If a supported binary for your OS is not found at the [releases page](https://gitlab.com/khulnasoft-org/cli/-/releases), you can build from source:

#### Prerequisites for building from source

- `make`
- Go 1.22+

To build from source:

1. Run the command `go version` to verify that Go version 1.22 or later is installed.
   If `go` is not installed, follow instructions on [the Go website](https://go.dev/doc/install).
1. Run the `go install gitlab.com/khulnasoft-org/cli/cmd/ksoft@main` to install `ksoft` cmd in `$GOPATH/bin`.
1. The sources of `ksoft` will be in `$GOPATH/src/gitlab.com/khulnasoft-org/cli`.
1. If you do not have `$GOPATH/bin` or `$GOBIN` in your `$PATH`, run `export PATH=$PWD/bin:$PATH`
   to update your PATH with the newly compiled project.
1. Run `ksoft version` to confirm that it worked.

## Authentication

### OAuth (KhulnaSoft.com)

To authenticate your installation of `ksoft` with an OAuth application connected to KhulnaSoft.com:

1. Start interactive setup with `ksoft auth login`.
1. For the KhulnaSoft instance you want to sign in to, select **KhulnaSoft.com**.
1. For the login method, select **Web**. This selection launches your web browser
   to request authorization for the KhulnaSoft CLI to use your KhulnaSoft.com account.
1. Select **Authorize**.
1. Complete the authentication process in your terminal, selecting the appropriate options for your needs.

### OAuth (self-managed)

Prerequisites:

- You've created an OAuth application at the user, group, or instance level, and you
  have its application ID. For instructions, see how to configure KhulnaSoft
  [as an OAuth 2.0 authentication identity provider](https://docs.gitlab.com/ee/integration/oauth_provider.html)
  in the KhulnaSoft documentation.
- Your OAuth application is configured with these parameters:
  - **Redirect URI** is `http://localhost:7171/auth/redirect`.
  - **Confidential** is not selected.
  - **Scopes** are `openid`, `profile`, `read_user`, `write_repository`, and `api`.

To authenticate your installation of `ksoft` with an OAuth application connected
to your self-managed instance:

1. Store the application ID with `ksoft config set client_id <CLIENT_ID> --host <HOSTNAME>`.
   For `<CLIENT_ID>`, provide your application ID.
1. Start interactive setup with `ksoft auth login --hostname <HOSTNAME>`.
1. For the login method, select **Web**. This selection launches your web browser
   to request authorization for the KhulnaSoft CLI to use your self-managed account.
1. Select **Authorize**.
1. Complete the authentication process in your terminal, selecting the appropriate options for your needs.

### Personal access token

To authenticate your installation of `ksoft` with a personal access token:

1. Get a KhulnaSoft personal access token with at least the `api`
   and `write_repository` scopes. Use the method appropriate for your instance:
   - For KhulnaSoft.com, create one at the [personal access tokens](https://gitlab.com/-/user_settings/personal_access_tokens?scopes=api%2Cwrite_repository) page.
   - For self-managed instances, visit `https://gitlab.example.com/-/user_settings/personal_access_tokens?scopes=api,write_repository`,
     modifying `gitlab.example.com` to match the domain name of your instance.
1. Start interactive setup: `ksoft auth login`
1. Authenticate with the method appropriate for your KhulnaSoft instance:
   - For KhulnaSoft SaaS, authenticate against `gitlab.com` by reading the token
     from a file: `ksoft auth login --stdin < myaccesstoken.txt`
   - For self-managed instances, authenticate by reading from a file:
     `ksoft auth login --hostname gitlab.example.com --stdin < myaccesstoken.txt`. This will allow you to perform
     authenticated `ksoft` commands against a self-managed instance when you are in a Git repository with a remote
     matching your self-managed instance's host. Alternatively set `KHULNASOFT_HOST` to direct your command to your self-managed instance.
   - Authenticate with token and hostname: `ksoft auth login --hostname gitlab.example.org --token xxxxx`
     Not recommended for shared environments.
   - Credentials are stored in the global configuration file.

### CI Job Token

To authenticate your installation of `ksoft` with a CI job token, the `ksoft` command must be run in a KhulnaSoft CI job.
The token is automatically provided by the KhulnaSoft Runner via the `CI_JOB_TOKEN` environment variable.

Example:

```shell
ksoft auth login --job-token $CI_JOB_TOKEN --hostname $CI_SERVER_HOST --api-protocol $CI_SERVER_PROTOCOL
KHULNASOFT_HOST=$CI_SERVER_URL ksoft release list -R $CI_PROJECT_PATH
```

Endpoints allowing the use of the CI job token are listed in the
[KhulnaSoft documentation](https://docs.gitlab.com/ee/ci/jobs/ci_job_token.html#job-token-feature-access).

## Configuration

By default, `ksoft` follows the
[XDG Base Directory Spec](https://specifications.freedesktop.org/basedir-spec/basedir-spec-latest.html).
Configure it globally, locally, or per host:

- **Globally**: run `ksoft config set --global editor vim`.
  - The global configuration file is available at `~/.config/ksoft-cli/config.yml`.
  - To override this location, set the `KSOFT_CONFIG_DIR` environment variable.
- **The current repository**: run `ksoft config set editor vim` in any folder in a Git repository.
  - The local configuration file is available at `.git/ksoft-cli/config.yml` in the current working Git directory.
- **Per host**: run `ksoft config set editor vim --host gitlab.example.org`, changing
  the `--host` parameter to meet your needs.
  - Per-host configuration info is always stored in the global configuration file, with or without the `global` flag.

### Configure `ksoft` to use your self-managed instance

When outside a Git repository, `ksoft` uses `gitlab.com` by default. For `ksoft` to default
to your self-managed instance when you are not in a Git repository, change the host
configuration settings. Use this command, changing `gitlab.example.com` to the domain name
of your instance:

```shell
ksoft config set -g host gitlab.example.com
```

Setting this configuration enables you to perform commands outside a Git repository while
using your self-managed instance. For example:

- `ksoft repo clone group/project`
- `ksoft issue list -R group/project`

If you don't set a default domain name, you can declare one for the current command with
the `KHULNASOFT_HOST` environment variable, like this:

- `KHULNASOFT_HOST=gitlab.example.com ksoft repo clone group/project`
- `KHULNASOFT_HOST=gitlab.example.com ksoft issue list -R group/project`

When inside a Git repository `ksoft` will use that repository's KhulnaSoft host by default. For example `ksoft issue list`
will list all issues of the current directory's Git repository.

### Configure `ksoft` to use self-signed certificates for self-managed instances

The KhulnaSoft CLI can be configured to support self-managed instances using self-signed certificate authorities by making either of the following changes:

You can disable TLS verification with:

```shell
ksoft config set skip_tls_verify true --host gitlab.example.com
```

Or add the path to the self signed CA:

```shell
ksoft config set ca_cert /path/to/server.pem --host gitlab.example.com
```

## Environment variables

- `KHULNASOFT_TOKEN`: an authentication token for API requests. Setting this avoids being
  prompted to authenticate and overrides any previously stored credentials.
  Can be set in the config with `ksoft config set token xxxxxx`
- `KHULNASOFT_URI` or `KHULNASOFT_HOST`: specify the URL of the KhulnaSoft server if self-managed (eg: `https://gitlab.example.com`). Default is `https://gitlab.com`.
- `KHULNASOFT_API_HOST`: specify the host where the API endpoint is found. Useful when there are separate (sub)domains or hosts for Git and the API endpoint: defaults to the hostname found in the Git URL
- `KHULNASOFT_CLIENT_ID`: a custom Client-ID generated by the KhulnaSoft OAuth 2.0 application. Defaults to the Client-ID for KhulnaSoft.com.
- `KHULNASOFT_REPO`: Default KhulnaSoft repository used for commands accepting the `--repo` option. Only used if no `--repo` option is given.
- `KHULNASOFT_GROUP`: Default KhulnaSoft group used for listing merge requests, issues and variables. Only used if no `--group` option is given.
- `REMOTE_ALIAS` or `GIT_REMOTE_URL_VAR`: `git remote` variable or alias that contains the KhulnaSoft URL.
- `KSOFT_CONFIG_DIR`: Directory where ksoft's global configuration file is located. Defaults to `~/.config/ksoft-cli/` if not set.
  Can be set in the config with `ksoft config set remote_alias origin`
- `VISUAL`, `EDITOR` (in order of precedence): the editor tool to use for authoring text.
  Can be set in the config with `ksoft config set editor vim`
- `BROWSER`: the web browser to use for opening links.
   Can be set in the configuration with `ksoft config set browser mybrowser`
- `GLAMOUR_STYLE`: environment variable to set your desired Markdown renderer style
  Available options are (`dark`|`light`|`notty`) or set a [custom style](https://github.com/charmbracelet/glamour#styles)
- `NO_COLOR`: set to any value to avoid printing ANSI escape sequences for color output.
- `FORCE_HYPERLINKS`: set to `1` to force hyperlinks to be output, even when not outputting to a TTY
- `DEBUG`: set to `1` or `true` to output additional information for each command

### Token and environment variable precedence

KSoft uses tokens in this order:

1. Environment variable (`KHULNASOFT_TOKEN`).
1. Configuration file (`$HOME/.config/ksoft-cli/config.yml`).

### Debugging

When the `DEBUG` environment variable is set to `1` or `true`, `ksoft` outputs more logging information, including:

- Underlying Git commands.
- Expanded aliases.
- DNS error details.

## Issues

If you have an issue: report it on the [issue tracker](https://gitlab.com/khulnasoft-org/cli/-/issues)

## Contributing

Feel like contributing? That's awesome! We have a [contributing guide](https://gitlab.com/khulnasoft-org/cli/-/blob/main/CONTRIBUTING.md) and [Code of conduct](https://gitlab.com/khulnasoft-org/cli/-/blob/main/CODE_OF_CONDUCT.md) to help guide you.

### Versioning

This project follows the [SemVer](https://github.com/semver/semver) specification.

### Classify version changes

- If deleting a command, changing how it behaves, or adding a new **required** flag, the release must use a new `MAJOR` revision.
- If adding a new command or **optional** flag, the release must use a new `MINOR` revision.
- If fixing a bug, the release must use a new `PATCH` revision.

### Compatibility

We do our best to introduce breaking changes only when releasing a new `MAJOR` version.
Unfortunately, there are situations where this is not possible, and we may introduce
a breaking change in a `MINOR` or `PATCH` version. Some of situations where we may do so:

- If a security issue is discovered, and the solution requires a breaking change,
  we may introduce such a change to resolve the issue and protect our users.
- If a feature was not working as intended, and the bug fix requires a breaking change,
  the bug fix may be introduced to ensure the functionality works as intended.
- When feature behavior is overwhelmingly confusing due to a vague specification
  on how it should work. In such cases, we may refine the specification
  to remove the ambiguity, and introduce a breaking change that aligns with the
  refined specification. For an example of this, see
  [merge request 1382](https://gitlab.com/khulnasoft-org/cli/-/merge_requests/1382#note_1686888887).
- Experimental features are not guaranteed to be stable, and can be modified or
  removed without a breaking change.

Breaking changes are a last resort, and we try our best to only introduce them when absolutely necessary.

## Inspiration

The KhulnaSoft CLI was adopted from [Clement Sam](https://gitlab.com/profclems) in 2022 to serve as the official CLI of KhulnaSoft. Over the years the project has been inspired by both the [GitHub CLI](https://github.com/cli/cli) and [Zaq? Wiedmann's](https://gitlab.com/zaquestion) [lab](https://github.com/zaquestion/lab).

Lab has served as the foundation for many of the KhulnaSoft CI/CD commands including `ci view` and `ci trace`.
