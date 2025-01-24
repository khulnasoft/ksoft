---
stage: Create
group: Code Review
info: To determine the technical writer assigned to the Stage/Group associated with
this page, see https://about.gitlab.com/handbook/product/ux/technical-writing/#assignments
---

# Other options to install the KhulnaSoft CLI

These installation instructions are either not officially supported by KhulnaSoft, or
are maintained by the community.

## Table of contents

- [macOS](#macos)
- [Windows](#windows)
- [Linux](#linux)
  - [Homebrew](#homebrew)
  - [ASDF](#asdf)
  - [Snapcraft (currently out of date)](#snapcraft)
  - [Arch Linux](#arch-linux)
  - [Alpine Linux](#alpine-linux)
    - [Install a pinned version from edge](#install-a-pinned-version-from-edge)
    - [Alpine Linux Docker-way](#alpine-linux-docker-way)
  - [Fedora](#fedora)
  - [Nix/NixOS](#nixnixos)
  - [WakeMeOps (Debian/Ubuntu)](#wakemeops-debianubuntu)
  - [MPR (Debian/Ubuntu)](#mpr-debianubuntu)
    - [Prebuilt-MPR](#prebuilt-mpr)
  - [Spack](#spack)
- [Docker](#docker)
  - [KhulnaSoft CICD](#gitlab-cicd)

## macOS

- Homebrew (officially supported)
  - Install with: `brew install ksoft`
  - Update with: `brew upgrade ksoft`
- [MacPorts](https://ports.macports.org/port/ksoft/details/):
  - Install with: `sudo port install ksoft`
  - Update with: `sudo port selfupdate && sudo port upgrade ksoft`
- [ASDF tool version manager](https://asdf-vm.com/guide/introduction.html):
  - Install with: `asdf plugin add ksoft; asdf install ksoft latest; asdf global ksoft latest`
- Install into `usr/bin` with a shell script:
  `curl -s "https://gitlab.com/khulnasoft-org/cli/-/raw/main/scripts/install.sh" | sudo sh`

  Before running any install script, review its contents.

## Windows

- Homebrew (through [Windows Subsystem for Linux](https://learn.microsoft.com/en-us/windows/wsl/install)) (officially supported)
  - Install with: `brew install ksoft`
  - Update with: `brew upgrade ksoft`
- [WinGet](https://github.com/microsoft/winget-cli)
  - Install with: `winget install ksoft.ksoft`
  - Update with: `winget install ksoft.ksoft`
- [Chocolatey](https://chocolatey.org)
  - Install with: `choco install ksoft`
  - Update with: `choco upgrade ksoft`
- [scoop](https://scoop.sh)
  - Install with: `scoop install ksoft`
  - Update with: `scoop update ksoft`
- [ASDF tool version manager](https://asdf-vm.com/guide/introduction.html):
  - Requires [Windows Subsystem for Linux (WSL)](https://learn.microsoft.com/en-us/windows/wsl/install).
  - Install with: `asdf plugin add ksoft; asdf install ksoft latest; asdf global ksoft latest`
- Download an EXE installer or the `ksoft.exe` binary from the [releases page](https://gitlab.com/khulnasoft-org/cli/-/releases)

## Linux

- Download prebuilt binaries from the [releases page](https://gitlab.com/khulnasoft-org/cli/-/releases)

### Homebrew

Installing from Homebrew is the officially supported installation method for Linux.

- Install with: `brew install ksoft`
- Update with: `brew upgrade ksoft`

### ASDF

To install with the [ASDF tool version manager](https://asdf-vm.com/guide/introduction.html), run these commands:

```shell
asdf plugin add ksoft; asdf install ksoft latest; asdf global ksoft latest
```

### Snapcraft

This method is out of date. See [issue 1127](https://gitlab.com/khulnasoft-org/cli/-/issues/1127) for more information.

To install `ksoft` from the [Snap Store](https://snapcraft.io/ksoft):

1. Make sure you have [snap installed](https://snapcraft.io/docs/installing-snapd) on your Linux distribution.
1. Install the package: `sudo snap install --edge ksoft`
1. Grant `ksoft` access to SSH keys: `sudo snap connect ksoft:ssh-keys`

[![Download from the Snap Store](https://snapcraft.io/static/images/badges/en/snap-store-black.svg)](https://snapcraft.io/ksoft)

### Arch Linux

For Arch Linux, `ksoft` is available:

- From the [`extra/ksoft`](https://archlinux.org/packages/extra/x86_64/ksoft/) package.
- By downloading and installing an archive from the
  [releases page](https://gitlab.com/khulnasoft-org/cli/-/releases).
- From the [Snap Store](https://snapcraft.io/ksoft), if
  [snap](https://snapcraft.io/docs/installing-snap-on-arch-linux) is installed.
- Installing with the package manager: `pacman -S ksoft`

### Alpine Linux

`ksoft` is available on the [Alpine Community Repository](https://git.alpinelinux.org/aports/tree/community/ksoft?h=master) as `ksoft`.

When installing, use `--no-cache` so no `apk update` is required:

```shell
apk add --no-cache ksoft
```

#### Install a pinned version from edge

To ensure that by default edge is used to get the latest updates. We need the edge repository in `/etc/apk/repositories`.

Afterwards you can install it with `apk add --no-cache ksoft@edge`

We use `--no-cache` so an `apk update` is not required.

```shell
echo "@edge http://dl-cdn.alpinelinux.org/alpine/edge/community" >> /etc/apk/repositories
apk add --no-cache ksoft@edge
```

#### Alpine Linux Docker-way

Use edge directly

```shell
FROM alpine:3.13
RUN apk add --no-cache ksoft
```

Fetching latest ksoft version from edge

```shell
FROM alpine:3.13
RUN echo "@edge http://dl-cdn.alpinelinux.org/alpine/edge/community" >> /etc/apk/repositories
RUN apk add --no-cache ksoft@edge
```

### Fedora

Fedora users can find `ksoft` as `ksoft` in the official repositories.

Install it with the command `dnf install ksoft`.

### Nix/NixOS

Nix (NixOS) users can install from [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=ksoft&from=0&size=30&sort=relevance&query=ksoft) with the command `nix-env -iA nixos.ksoft`.

### WakeMeOps (Debian/Ubuntu)

`ksoft` also exists in the [WakeMeOps repository](https://docs.wakemeops.com/packages/ksoft/):

```shell
# Add WakeMeOps repository
curl -sSL "https://raw.githubusercontent.com/upciti/wakemeops/main/assets/install_repository" | sudo bash

# Install ksoft
sudo apt install ksoft
```

### MPR (Debian/Ubuntu)

`ksoft` is available inside the [makedeb package repository](https://mpr.makedeb.org/packages/ksoft). To install, run the following:

```shell
git clone 'https://mpr.makedeb.org/ksoft'
cd ksoft/
makedeb -si
```

#### Prebuilt-MPR

The above method downloads ksoft from source and builds it before packaging it into a `.deb` package. If you don't want to compile or just want a prebuilt package, you can also install ksoft from the Prebuilt-MPR:

1. Set up [the Prebuilt-MPR on your system](https://docs.makedeb.org/prebuilt-mpr/getting-started/#setting-up-the-repository).
1. Install with the command `sudo apt install ksoft`.

### Spack

- To install: `spack install ksoft`.
- To update: `spack uninstall ksoft && spack install ksoft`

## Docker

A Docker image for `ksoft` is available at
[`gitlab/ksoft`](https://hub.docker.com/r/gitlab/ksoft/):

```shell
docker pull gitlab/ksoft
```

### KhulnaSoft CI/CD

To use `ksoft` in a CI/CD pipeline, you must set the `entrypoint` of the image to
the `ksoft` executable itself. For more information, see the KhulnaSoft documentation
for [Override the entrypoint of an image](https://docs.gitlab.com/ee/ci/docker/using_docker_images.html#override-the-entrypoint-of-an-image). An example `.gitlab-ci.yml`:

Example `.gitlab-ci.yml`:

```yaml
example:
  stage: test
  image:
    name: "gitlab/ksoft"
    entrypoint: [""]
  script:
    - ksoft --version
```
