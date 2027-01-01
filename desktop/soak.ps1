param([Parameter(Mandatory)][string]$Executable,[int]$Minutes=480)
$ErrorActionPreference = 'Stop'
$log = "arc-soak-$(Get-Date -Format yyyyMMdd-HHmmss).csv"
$path = (Resolve-Path $Executable).Path
if (Get-Process -ErrorAction SilentlyContinue | Where-Object Path -eq $path) { throw "Close this copy first" }
$profilePath = Join-Path $PWD 'soak-profile'
$root = Start-Process $path -ArgumentList ('--user-data-dir="' + $profilePath + '"') -PassThru
try {
  for ($i=0; $i -le $Minutes; $i++) {
    if ($i -eq 0) { Start-Sleep 10 } else { Start-Sleep 60 }
    if ($root.HasExited) { throw "Widget exited early" }
    $group = Get-Process | Where-Object Path -eq $path
    $gpu = Get-CimInstance Win32_PerfFormattedData_GPUPerformanceCounters_GPUEngine -ErrorAction SilentlyContinue |
      Where-Object { $_.Name -match '^pid_(\d+)_' -and $group.Id -contains [int]$Matches[1] }
    [pscustomobject]@{
      minute=$i
      cpuSeconds=($group | Measure-Object CPU -Sum).Sum
      workingBytes=($group | Measure-Object WorkingSet64 -Sum).Sum
      gpuPercentSum=($gpu | Measure-Object UtilizationPercentage -Sum).Sum
    } | Export-Csv $log -NoTypeInformation -Append
  }
} finally { if (!$root.HasExited) { $root.CloseMainWindow() | Out-Null } }
