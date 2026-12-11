# Build and release

## Prerequisites

- Go `1.27.3` or newer toolchain selected by `go.mod`.
- Windows 10/11 amd64 for native interaction.
- Go module access for MyGo, `x/sys`, and the pinned `goversioninfo` build tool.

## Development

```sh
go test ./...
go vet ./...
go run ./cmd/ahko
```

`go run` starts the app without a generated Windows version resource. Do not enable a real startup task while developing.

## Release binary

Windows PowerShell:

```powershell
./scripts/build.ps1
```

Linux/macOS cross-build:

```sh
bash scripts/build.sh
```

Both scripts were verified on Windows. Linux cross-building passed GitHub CI with Go 1.27.3; macOS cross-building remains unverified.

Override build metadata with `VERSION` and `GITHUB_SHA`, or pass `-Version` and `-Commit` to the PowerShell script. Use SemVer tags such as `v1.2.3`; the app stores the version without the leading `v`.

## CI

`.github/workflows/ci.yml` checks `gofmt`, runs `go vet ./...` and `go test ./...` on Linux and Windows, cross-compiles Windows amd64 on Linux, and builds the resource-embedded release EXE on Windows.

## Tagged Release

`.github/workflows/release.yml` runs on tags matching `v*`. It builds the Windows EXE, creates `ahko-windows-amd64.zip` with `ahko.exe` at archive root, writes `SHA256SUMS` and `update.json`, then attaches all three files to a GitHub Release.

Before enabling updates, the repository owner must:

1. Create and verify a Go-only release; never point the app at the original `Nigh/ahko` AHK feed.
2. Set `internal/meta.UpdateManifestURL` to `https://github.com/Nigh/ahko-go/releases/latest/download/update.json` in a reviewed commit.
3. Review the checksum-only trust model. The manifest and ZIP use HTTPS and SHA-256, but no release signature is currently configured.
4. Publish the update-feed change only after release assets and rollback behavior pass on Windows.

The release workflow does not create signing keys or store private keys. Do not commit signing secrets.

## Branch and PR flow

Develop on `feature/<scope>` branches from `dev`. Open a pull request into `dev`; release from a reviewed release commit. Keep `GOAL.md` local and untracked. Never modify the original `Nigh/ahko` repository.
