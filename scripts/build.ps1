param(
    [string]$Version = $(if ($env:VERSION) { $env:VERSION } else { "0.1.0-dev" }),
    [string]$Commit = $(if ($env:GITHUB_SHA) { $env:GITHUB_SHA } else { "unknown" })
)

$ErrorActionPreference = "Stop"
$oldGoos = $env:GOOS
$oldGoarch = $env:GOARCH
$oldCgo = $env:CGO_ENABLED
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    $semverPattern = '^v?(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-((0|[1-9]\d*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*)(\.(0|[1-9]\d*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*))*))?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$'
    if ($Version -cnotmatch $semverPattern) {
        throw "Version must be valid SemVer: $Version"
    }
    if ($Commit -notmatch '^(unknown|[0-9a-fA-F]{7,64})$') {
        throw "Commit must be a hexadecimal revision or unknown: $Commit"
    }
    $resourceVersion = $Version.TrimStart([char[]]@('v'))
    $numericVersion = ($resourceVersion -split '[-+]', 2)[0]
    $fileVersion = "$numericVersion.0"
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    $env:CGO_ENABLED = "0"
    New-Item -ItemType Directory -Force -Path "dist" | Out-Null
    Remove-Item -Force -ErrorAction SilentlyContinue "dist/ahko.exe"
    $resourceName = [guid]::NewGuid().ToString("N")
    $resource = "cmd/ahko/resource-$resourceName.syso"
    try {
        & go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.7.0 `
            -64 -propagate-ver-strings `
            -o $resource -file-version $fileVersion -product-version $fileVersion `
            versioninfo.json
        if ($LASTEXITCODE -ne 0) { throw "goversioninfo failed with exit code $LASTEXITCODE" }

        $ldflags = "-s -w -H windowsgui -X github.com/Nigh/ahko-go/internal/meta.Version=$resourceVersion -X github.com/Nigh/ahko-go/internal/meta.Commit=$Commit"
        & go build -trimpath -buildvcs=false -ldflags $ldflags -o "dist/ahko.exe" ./cmd/ahko
        if ($LASTEXITCODE -ne 0) { throw "go build failed with exit code $LASTEXITCODE" }
    }
    finally {
        Remove-Item -Force -ErrorAction SilentlyContinue $resource
    }
    Get-Item "dist/ahko.exe" | Select-Object FullName, Length
}
finally {
    if ($null -eq $oldGoos) { Remove-Item Env:GOOS -ErrorAction SilentlyContinue } else { $env:GOOS = $oldGoos }
    if ($null -eq $oldGoarch) { Remove-Item Env:GOARCH -ErrorAction SilentlyContinue } else { $env:GOARCH = $oldGoarch }
    if ($null -eq $oldCgo) { Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue } else { $env:CGO_ENABLED = $oldCgo }
    Pop-Location
}
