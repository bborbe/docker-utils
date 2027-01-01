# Changelog

All notable changes to this project will be documented in this file.

Please choose versions by [Semantic Versioning](http://semver.org/).

* MAJOR version when you make incompatible API changes,
* MINOR version when you add functionality in a backwards-compatible manner, and
* PATCH version when you make backwards-compatible bug fixes.

## Unreleased

- chore: update github.com/bborbe/argument/v2 to v2.13.16, github.com/onsi/gomega to v1.45.0

## v1.8.2

- fix: exit non-zero when SIGINT or SIGTERM cancels `dockerhub-cleaner` instead of `os.Exit(0)`

## v1.8.1

- chore: update Go to 1.27.5 and github.com/bborbe/argument/v2 to v2.13.14

## v1.8.0

- feat: publish the eight CLIs as a Homebrew cask from a GoReleaser release

## v1.7.28

- chore: update github.com/bborbe/argument/v2 to v2.13.13

## v1.7.27

- chore: remove 13 stale vulnerability ignore IDs

## v1.7.26

- chore: update Go to 1.27.4 and github.com/bborbe/argument/v2 to v2.13.10

## v1.7.25

- chore: update go module dependencies

## v1.7.24

- chore: update github.com/bborbe/argument/v2 to v2.13.9

## v1.7.23

- chore: update go module dependencies

## v1.7.22

- chore: update Go to 1.27.3

## v1.7.21

- chore: update Go to 1.27.2 and github.com/bborbe/argument/v2 to v2.13.6, github.com/onsi/gomega to v1.44.0

## v1.7.20

- fix: bump `osv-scanner` to v2.6.0 and `golang.org/x/net` to v0.60.0 so the Linux vulnerability gates stop failing. v2.3.1 pins `golang.org/x/tools` v0.38.0, whose SSA builder aborts with `unexpected expr: *ast.KeyValueExpr` on the promoted-field composite-literal key Go 1.27 permits in the Linux stdlib, so a repo on the old pin passes locally on darwin and fails only in Linux CI. `x/net` v0.58.0 carries `GO-2026-6603/6610/6611/6612/6617`, which fail both `vulncheck` and `trivy`.

## v1.7.19

- chore: update github.com/bborbe/argument/v2 to v2.13.3

## v1.7.18

- chore: update Go to 1.27.1 and github.com/bborbe/argument/v2 to v2.13.2, github.com/onsi/gomega to v1.43.0

## v1.7.17

- chore: update go module dependencies

## v1.7.16

- chore: update go module dependencies

## v1.7.15

- chore: update github.com/bborbe/argument/v2 to v2.12.37

## v1.7.14

- chore: update Go to 1.27.0 and dependencies (github.com/bborbe/argument/v2 to v2.12.36, github.com/bborbe/collection to v1.20.23, github.com/bborbe/errors to v1.5.20, github.com/bborbe/math to v1.3.21, github.com/bborbe/parse to v1.10.21, github.com/bborbe/run to v1.9.37, github.com/bborbe/time to v1.27.10, github.com/bborbe/validation to v1.4.21, github.com/prometheus/client_golang to v1.24.1, go.yaml.in/yaml/v3 to v3.0.5, golang.org/x/net to v0.58.0)

## v1.7.13
- chore: bump errcheck to v1.20.0 for Go 1.27 support

## v1.7.12

- update Go to 1.26.6 and update dependencies
- security: bump golang.org/x/text to v0.39.0 (GO-2026-5970)

## v1.7.11

- Bump bborbe/argument, collection, errors, math, parse, run, time, validation dependencies
- Bump golang.org/x/net, x/sys, x/text
- Bump gomega, sentry-go, prometheus/common, prometheus/procfs

## v1.7.10

- security: bump golang.org/x/net to v0.55.0 (CVE-2026-25680)
- security: bump Go 1.26.3 to 1.26.4 (stdlib GO-2026-5039 net/textproto, GO-2026-5037 crypto/x509)

## v1.7.9

- Migrate to tools.env + Makefile @version pattern; remove tools.go
- Switch dockerhub-cleaner from bborbe/argument v1 to v2
- Update go.mod: bump Go 1.26.0→1.26.3, gomega 1.39.1→1.41.0, clean up excludes/replace directives

## v1.7.8

- Update Go version from 1.24.2 to 1.26.0
- Update direct dependencies (glog, addlicense, goimports-reviser, counterfeiter, gomega)
- Update indirect dependencies (golang.org/x/*, google.golang.org/protobuf)
- Add CI workflow for automated testing on pull requests and pushes
- Add dependency exclusions for problematic k8s.io and go-logr versions

## v1.7.7

- go mod update

## v1.7.6

- go mod update

## v1.7.5

- go mod update

## v1.7.4

- go mod update

## v1.7.3

- go mod update

## v1.7.2

- go mod update

## v1.7.1

- go mod upgrade

## v1.7.0

- add dockerhub-cleaner

## v1.6.0

- make username and password optional
- remove subpackages
- use go modules

## v1.5.0

- Rename docker-remote-size to docker-remote-size-repositories
- Add docker-remote-size-tags command

## v1.4.0

- Add docker-remote-size command

## v1.3.1

- Improve logging and error handling

## v1.3.0

- Add docker-remote-sha-for-tag command

## v1.2.1

- Add Jenkinsfile
- Use deps instead glide

## v1.2.0

- Add flag to read Docker credentials from ~/.docker/config.json

## v1.1.0

- Add delete tag command

## v1.0.2

- Allow read password from file
