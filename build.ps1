$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$editions = Get-Content -Raw -Encoding UTF8 ./internal/release/notes.json | ConvertFrom-Json
$version = $editions[0].version
$flags = '-s -w -H=windowsgui'
if ($env:RUNS_VERSION) {
    if ($env:RUNS_VERSION -notmatch '^\d{1,5}\.\d{1,5}\.\d{1,5}$' -or
        $env:GITHUB_REPOSITORY_ID -notmatch '^[1-9][0-9]*$' -or
        $env:RUNS_PUBLIC_KEY -cnotmatch '^[a-f0-9]{64}$') { throw 'Invalid release settings' }
    if ($version -ne $env:RUNS_VERSION) { throw 'Patch notes do not match the build version' }
    $flags += " -X main.repositoryID=$env:GITHUB_REPOSITORY_ID -X main.releaseKey=$env:RUNS_PUBLIC_KEY"
}
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --product-version $version --file-version $version
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -buildvcs=false -ldflags $flags -o runs.exe .
exit $LASTEXITCODE
