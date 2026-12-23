# Jhon | 2026-12-22 22:24 WITA | TAMBAH: Runner development loopback dengan token lokal privat, tanpa mencetak nilainya.
param([switch]$Background)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
Set-Location $PSScriptRoot
if (!(Test-Path 'bin\rsbm-api.exe')) { throw 'Jalankan build.ps1 terlebih dahulu' }
if (!(Test-Path 'config\local.json')) {
 $config = Get-Content 'config\demo.example.json' -Raw | ConvertFrom-Json
 $config.listen = '127.0.0.1:18089'
 $config.public_base_url = 'http://127.0.0.1:18089'
 $config | ConvertTo-Json -Depth 8 | Set-Content 'config\local.json' -Encoding UTF8
}
$config = Get-Content 'config\local.json' -Raw | ConvertFrom-Json
# Jhon | 2026-12-23 09:05 WITA | UBAH: Izinkan postgres development dengan batas listener loopback tetap.
if ($config.mode -notin @('demo','postgres') -or $config.listen -ne '127.0.0.1:18089') { throw 'Runner ini khusus development loopback 18089; konfigurasi produksi dijalankan terpisah' }
if (Get-NetTCPConnection -State Listen -LocalPort 18089 -ErrorAction SilentlyContinue) { throw 'Port 18089 sedang dipakai; tidak menghentikan proses lain' }
New-Item -ItemType Directory -Path 'private' -Force | Out-Null
$identity = [System.Security.Principal.WindowsIdentity]::GetCurrent().Name
& icacls.exe 'private' /inheritance:r /grant:r "${identity}:(OI)(CI)F" '*S-1-5-18:(OI)(CI)F' | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'Tidak dapat membatasi akses direktori privat' }
if (!(Test-Path 'private\dev-token.txt')) {
 $bytes = New-Object byte[] 32
 $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
 try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
 [IO.File]::WriteAllText((Join-Path $PSScriptRoot 'private\dev-token.txt'),[Convert]::ToBase64String($bytes))
}
$env:RSBM_SMART_TOKEN = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'private\dev-token.txt')).Trim()
try {
 if ($Background) {
  # Jhon | 2026-12-22 22:36 WITA | UBAH: WMI melahirkan proses terpisah dari job SSH Windows.
  $runner = Join-Path $PSScriptRoot 'start-dev.ps1'
  $log = Join-Path $PSScriptRoot 'private\dev-session.log'
  $command = 'powershell.exe -NoProfile -NonInteractive -Command "& ''' + $runner + ''' *> ''' + $log + '''"'
  $result = Invoke-CimMethod -ClassName Win32_Process -MethodName Create -Arguments @{CommandLine=$command;CurrentDirectory=$PSScriptRoot}
  if ($result.ReturnValue -ne 0) { throw 'Tidak dapat memulai proses development mandiri' }
  Write-Output "Development launcher started, PID=$($result.ProcessId). Periksa /healthz; ini bukan service Windows."
 } else { & .\bin\rsbm-api.exe -config config\local.json; if ($LASTEXITCODE -ne 0) { throw 'API berhenti dengan error' } }
} finally { Remove-Item Env:RSBM_SMART_TOKEN -ErrorAction SilentlyContinue }
