# dausos-ci

Shared GitHub Actions workflows for the Dausos repositories. Each
repository keeps two short workflow files that call these and set only
what differs: which runners, which release targets.

## Workflows

| File | For | What it does |
|---|---|---|
| `go.yml` | libraries, dausos-cli | One `check` job per OS in its `os` list: `golangci-lint`, `go vet`, `go test -race`, then `scripts/build.sh` if present, else `go build ./...`. Default: Linux, macOS, Windows. |
| `go-release.yml` | dausos-cli | On a tag: builds each target on a runner of its own OS with `scripts/build.sh`, uploads the artifacts, publishes a GitHub release with `SHA256SUMS` and a build-provenance attestation. Default: six targets. |
| `go-server.yml` | dausos-server | `go.yml` on Linux x64 and arm64. |
| `go-server-release.yml` | dausos-server | `go-release.yml` for Linux x64 and arm64. |
| `dco.yml` | every repository | On a pull request, fails if a commit has no `Signed-off-by` line. `go.yml` calls it; dausos and dausos-windows-kernel call it directly. |

Vet, test and build still run when an earlier step fails, so one run shows
every problem. cgo is on everywhere; AEGIS needs it.

## Using them

Each repository keeps two short caller files in `.github/workflows/` that
set `uses: surfshark/dausos-ci/.github/workflows/<file>@v1` and nothing
else they do not need. The live callers are the reference:

| Repository | Files |
|---|---|
| dausos-crypto, dausos-core, dausos-client | `ci.yml` calling `go.yml` |
| dausos-cli | `ci.yml` calling `go.yml`; `release.yml` calling `go-release.yml`; `scripts/build.sh` |
| dausos-server | `ci.yml` calling `go-server.yml`; `release.yml` calling `go-server-release.yml`; `scripts/build.sh` |
| dausos, dausos-windows-kernel | `ci.yml` calling `dco.yml` |

This repository must be public for public repositories to call it.

What a repository provides:

- `go.mod` with a `go` directive; the workflow installs that Go.
- `.golangci.yml` in the v2 format.
- `scripts/build.sh` if it ships binaries: builds into `dist/` for the
  runner's OS, `TARGET_GOARCH` when set, with the version in `$1`; fails
  when `TARGET_GOOS` is not the runner's OS. `smoke/scripts/build.sh` is
  the minimal shape; `dausos-cli` and `dausos-server` have the real ones.

Release callers need `contents: write`, `id-token: write` and
`attestations: write` at the job that calls the workflow; GitHub checks
them before the run starts. Verify a published binary with
`gh attestation verify <file> --repo surfshark/<repo>`.

## Blocking merges

Require one status check per OS and the DCO check in the branch ruleset.
The names are `ci / check (ubuntu-latest)`, `ci / check (macos-latest)`,
`ci / check (windows-latest)` and `ci / dco / dco`; the server has
`ci / ci / check (ubuntu-latest)`, `ci / ci / check (ubuntu-24.04-arm)` and
`ci / ci / dco / dco`; dausos and dausos-windows-kernel have `dco / dco`.

## Versioning this repository

Callers pin `@v1`. After a change is merged and `CI` is green, move the tag:

```bash
git tag -f v1 && git push -f origin v1
```

A caller that wants to be immune to that pins a commit SHA instead. `CI`
here runs `actionlint` and every shared workflow against `smoke/`, a
small module, so a broken workflow fails before the tag moves.

## Contributing and security

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md). This repository is changed
by the Steering Committee, since every other repository's CI depends on it.

## License

dausos-ci is licensed under the Apache License 2.0 (see LICENSE).

## Trademarks

"Dausos" is a trademark of Surfshark Holding B.V. See [TRADEMARKS.md](https://github.com/surfshark/dausos/blob/main/TRADEMARKS.md) in the dausos repository.

## Not covered

dausos-windows-kernel (WDK build, `build.ps1`) and the dausos repository have no Go
module; they use only `dco.yml`.
