$ErrorActionPreference = "Stop"

$OutputName = if ($args.Count -gt 0) { $args[0] } else { "提示词工程.exe" }

Write-Host "Generating Windows icon resource..."
go run github.com/akavel/rsrc@latest -arch amd64 -ico "assets/提示词工程图标.ico" -o rsrc_windows_amd64.syso

Write-Host "Building $OutputName ..."
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -trimpath -ldflags="-s -w -H=windowsgui" -o $OutputName .

Write-Host "Done: $OutputName"
