# Jhon | 2026-12-22 22:24 WITA | TAMBAH: Build native Windows dengan gate tes, tanpa memasang service.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
Set-Location $PSScriptRoot
& go test ./...
if ($LASTEXITCODE -ne 0) { throw 'Tests failed; build dihentikan' }
& go vet ./...
if ($LASTEXITCODE -ne 0) { throw 'Vet failed; build dihentikan' }
New-Item -ItemType Directory -Path 'bin' -Force | Out-Null
& go build -trimpath -o 'bin\rsbm-api-next.exe' .\cmd\rsbm-api
if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
if (Test-Path 'bin\rsbm-api.exe') {
 $stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
 Copy-Item 'bin\rsbm-api.exe' "bin\rsbm-api-$stamp.exe"
}
Move-Item 'bin\rsbm-api-next.exe' 'bin\rsbm-api.exe' -Force
Write-Output 'Build selesai: bin\rsbm-api.exe. Belum mengaktifkan service.'
