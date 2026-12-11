#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"
version="${VERSION:-0.1.0-dev}"
commit="${GITHUB_SHA:-unknown}"
semver_re='^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-((0|[1-9][0-9]*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*)(\.(0|[1-9][0-9]*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*))*))?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$'
if [[ ! "$version" =~ $semver_re ]]; then
  echo "Version must be valid SemVer: $version" >&2
  exit 1
fi
if [[ ! "$commit" =~ ^(unknown|[[:xdigit:]]{7,64})$ ]]; then
  echo "Commit must be a hexadecimal revision or unknown: $commit" >&2
  exit 1
fi
resource_version="${version#v}"
numeric_version="${resource_version%%[-+]*}"
file_version="$numeric_version.0"
resource="cmd/ahko/resource-$$.syso"
if [[ -e "$resource" ]]; then
  echo "Build resource already exists: $resource" >&2
  exit 1
fi
trap 'rm -f "$resource"' EXIT
mkdir -p dist
rm -f dist/ahko.exe
go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.7.0 \
  -64 "-o=$resource" "-file-version=$file_version" "-product-version=$file_version" -propagate-ver-strings versioninfo.json
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags "-s -w -H windowsgui -X github.com/Nigh/ahko-go/internal/meta.Version=$resource_version -X github.com/Nigh/ahko-go/internal/meta.Commit=$commit" \
  -o dist/ahko.exe ./cmd/ahko
ls -lh dist/ahko.exe
