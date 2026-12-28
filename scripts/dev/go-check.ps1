$ErrorActionPreference = 'Continue'
Set-Location (Split-Path -Parent (Split-Path -Parent $PSScriptRoot))
$env:GOTOOLCHAIN = 'local'
$out = Join-Path $env:TEMP 'go-check.txt'
"start $(Get-Date)" | Out-File $out
"== pin test deps compatible with Go 1.23" | Out-File $out -Append
go get github.com/rogpeppe/go-internal@v1.12.0 github.com/kr/pretty@v0.3.1 github.com/kr/text@v0.2.0 *>> $out
"== go mod tidy" | Out-File $out -Append
go mod tidy *>> $out
"== go build" | Out-File $out -Append
go build ./... *>> $out
"build exit=$LASTEXITCODE" | Out-File $out -Append
"== go vet" | Out-File $out -Append
go vet ./... *>> $out
"vet exit=$LASTEXITCODE" | Out-File $out -Append
"done $(Get-Date)" | Out-File $out -Append
