---
title: "Installation"
description: "Install mathnet-ru from a release, with go install, or from source."
weight: 20
---

## Prebuilt binaries

Every [release](https://github.com/tamnd/mathnet-ru-cli/releases) carries archives for Linux, macOS,
and Windows on amd64 and arm64, plus deb, rpm, and apk packages for Linux.
Download, unpack, put `mathnet-ru` on your `PATH`, done. The `checksums.txt`
on each release is signed with keyless [cosign](https://docs.sigstore.dev/) if
you want to verify before running.

## With Go

```bash
go install github.com/tamnd/mathnet-ru-cli/cmd/mathnet-ru@latest
```

That puts `mathnet-ru` in `$(go env GOPATH)/bin`, which is `~/go/bin` unless
you moved it. Make sure that directory is on your `PATH`.

## From source

```bash
git clone https://github.com/tamnd/mathnet-ru-cli
cd mathnet-ru-cli
make build        # produces ./bin/mathnet-ru
./bin/mathnet-ru version
```

## Container image

```bash
docker run --rm ghcr.io/tamnd/mathnet-ru:latest --help
```

## Checking the install

```bash
mathnet-ru version
```

prints the version and exits.
