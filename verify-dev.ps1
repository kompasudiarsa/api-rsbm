# Jhon | 2026-12-22 22:36 WITA | TAMBAH: Smoke test dari PC development; output tidak menyertakan token.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
Set-Location $PSScriptRoot
$headers=@{Authorization='Bearer '+([IO.File]::ReadAllText((Join-Path $PSScriptRoot 'private\dev-token.txt')).Trim())}
function Check-HTTP([string]$path,[int]$expected,[bool]$auth=$true) {
 $status=0; $response=$null
 try {
  $args=@{Uri=('http://127.0.0.1:18089'+$path);UseBasicParsing=$true;TimeoutSec=10}
  if($auth){$args.Headers=$headers}
  $response=Invoke-WebRequest @args; $status=[int]$response.StatusCode
 } catch { if($_.Exception.Response){$status=[int]$_.Exception.Response.StatusCode}else{throw 'Listener development tidak dapat dihubungi'} }
 if($status -ne $expected){throw "HTTP check failed: $path expected=$expected actual=$status"}
 if($status -eq 200 -and $path.StartsWith('/api/')) {
  $body=$response.Content | ConvertFrom-Json
  if(!$body.data){throw "Missing data wrapper: $path"}
  if($path.Contains('/charts/')){if(!$body.data.series -or $body.data.series.Count -lt 1){throw 'Series kosong'};if($body.data.categories){foreach($series in $body.data.series){if($series.data.Count -ne $body.data.categories.Count){throw 'Panjang categories/series berbeda'}}}}
  if($path.Contains('dashboards/pelayanan') -and $body.data.charts.Count -ne 6){throw 'Jumlah chart historis bukan 6'}
 }
 [pscustomobject]@{Path=$path;Status=$status;Expected=$expected;Mode=(& {if($response){$response.Headers['X-RSBM-Data-Mode']}})}
}
$checks=@()
$checks+=Check-HTTP '/healthz' 200 $false
$checks+=Check-HTTP '/readyz' 200
foreach($name in @('pengunjung','tren-rajal','tren-ranap','ranap-jenis-pasien','rs-jenis-pasien','top-diagnosis')){$checks+=Check-HTTP ('/api/smart-dashboard/charts/'+$name+'?start_date=2026-12-20&end_date=2026-12-22') 200}
$checks+=Check-HTTP '/api/smart-dashboard/charts/tempat-tidur' 200
$checks+=Check-HTTP '/api/smart-dashboard/dashboards/pelayanan?month=2026-12' 200
$checks+=Check-HTTP '/api/smart-dashboard/dashboards/tempat-tidur' 200
$checks+=Check-HTTP '/api/smart-dashboard/charts/tren-ranap' 401 $false
$checks+=Check-HTTP '/api/smart-dashboard/charts/tren-ranap?kdprofile=99' 400
$checks+=Check-HTTP '/api/smart-dashboard/charts/jenis-pelayanan' 404
$checks+=Check-HTTP '/docs' 200 $false
$checks+=Check-HTTP '/openapi.json' 200 $false
$listener=Get-NetTCPConnection -State Listen -LocalPort 18089
$process=Get-CimInstance Win32_Process -Filter "ProcessId=$($listener.OwningProcess)" | Select-Object ProcessId,ExecutablePath
$doc=Invoke-WebRequest 'http://127.0.0.1:18089/docs' -UseBasicParsing
$hash=[BitConverter]::ToString([Security.Cryptography.SHA256]::Create().ComputeHash([Text.Encoding]::UTF8.GetBytes($doc.Content))).Replace('-','').ToLowerInvariant()
$expected=(Get-FileHash 'internal\service\assets\docs.html' -Algorithm SHA256).Hash.ToLowerInvariant()
if($hash -ne $expected){throw 'HTTP docs bytes mismatch'}
[pscustomobject]@{Checks=$checks;Listener=($listener | Select-Object LocalAddress,LocalPort,OwningProcess);Process=$process;BinarySHA256=(Get-FileHash 'bin\rsbm-api.exe' -Algorithm SHA256).Hash;DocsBytesMatch=($hash -eq $expected)} | ConvertTo-Json -Depth 5
