---
stage: Create
group: Code Review
info: To determine the technical writer assigned to the Stage/Group associated with this page, see https://about.gitlab.com/handbook/product/ux/technical-writing/#assignments
---

# KhulnaSoft CLI - `ksoft`

KSoft is an open source KhulnaSoft CLI tool. It brings KhulnaSoft to your terminal:
next to where you are already working with Git and your code, without
switching between windows and browser tabs.

- Work with issues.
- Work with merge requests.
- Watch running pipelines directly from your CLI.

![command example](../assets/command-example.png)

The KhulnaSoft CLI uses commands structured like `ksoft <command> <subcommand> [flags]`
to perform many of the actions you normally do from the KhulnaSoft user interface:

```shell
# Sign in
ksoft auth login --stdin < token.txt

# View a list of issues
ksoft issue list

# Create merge request for issue 123
ksoft mr for 123

# Check out the branch for merge request 243
ksoft mr checkout 243

# Watch the pipeline in progress
ksoft pipeline ci view

# View, approve, and merge the merge request
ksoft mr view
ksoft mr approve
ksoft mr merge
```

## Core commands

- [`ksoft alias`](alias)
- [`ksoft api`](api)
- [`ksoft auth`](auth)
- [`ksoft check-update`](check-update)
- [`ksoft ci`](ci)
- [`ksoft completion`](completion)
- [`ksoft config`](config)
- [`ksoft incident`](incident)
- [`ksoft issue`](issue)
- [`ksoft label`](label)
- [`ksoft mr`](mr)
- [`ksoft release`](release)
- [`ksoft repo`](repo)
- [`ksoft schedule`](schedule)
- [`ksoft snippet`](snippet)
- [`ksoft ssh-key`](ssh-key)
- [`ksoft user`](user)
- [`ksoft variable`](variable)

## Install the CLI

Installation instructions are available in the KSoft
[`README`](https://gitlab.com/khulnasoft-org/cli/#installation).

## Authenticate with KhulnaSoft

To authenticate with your KhulnaSoft account, run `ksoft auth login`.
`ksoft` respects tokens set using `KHULNASOFT_TOKEN`.

## Report issues

Open an issue in the [`khulnasoft-org/cli` repository](https://gitlab.com/khulnasoft-org/cli/issues/new)
to send us feedback.

## Related topics

- [Install the CLI](https://gitlab.com/khulnasoft-org/cli/-/blob/main/README.md#installation)
- The extension source code is available in the
  [`cli`](https://gitlab.com/khulnasoft-org/cli/) project.
