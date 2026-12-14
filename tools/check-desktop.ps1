#Requires -Version 7.2
# Visible native acceptance test. Run from the repository root, after verifying
# the package. Requires an interactive desktop and psutil for --seconds > 0.
param(
 [Parameter(Mandatory)][string]$Extracted,
 [Parameter(Mandatory)][string]$Fixture,
 [ValidateRange(0,1800)][int]$Seconds = 0,
 [string]$Python = 'python.exe'
)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
$fixturePath=(Resolve-Path -LiteralPath $Fixture).Path
if((Split-Path -Leaf $fixturePath) -notlike 'synth-*' -or [IO.File]::ReadAllText("$fixturePath\auth.json") -ne 'SD_CANARY_AUTH_7Q19'){throw 'Use tools/perf -keep output only'}
$exe=(Resolve-Path -LiteralPath "$Extracted/SessionDelta-Desktop.exe").Path
if (Get-Process -Name SessionDelta-Desktop -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe }) {throw 'Test binary already running'}
if($Seconds % 15){throw 'Use a multiple of 15 seconds'}
$script:owner=$null
$subtree=[System.Windows.Automation.TreeScope]::Descendants
function Open-Synthetic {
 $script:starter=Start-Process -FilePath $exe -WorkingDirectory (Split-Path $exe) -WindowStyle Normal -PassThru
 if (!$script:owner) {$script:owner = $starter}
 $clock=[Diagnostics.Stopwatch]::StartNew()
 do {
  Start-Sleep -Milliseconds 80
  $script:panel=Get-Process -Name SessionDelta-Desktop -ErrorAction SilentlyContinue | Where-Object {$_.Path -eq $exe -and $_.MainWindowHandle -ne 0} | Select-Object -First 1
  if($panel){$script:root=[System.Windows.Automation.AutomationElement]::FromHandle($panel.MainWindowHandle)}
 } until (($panel -and (Find-Panel '收到系统托盘')) -or $clock.Elapsed.TotalSeconds -gt 15)
 if(!$panel -or !(Find-Panel '收到系统托盘')){throw 'panel unavailable'}
 if ((Get-CimInstance Win32_Process -Filter "ProcessId=$($panel.Id)").ParentProcessId -ne $owner.Id) {throw 'cannot verify panel owner'}
 "open-ms=$($clock.ElapsedMilliseconds) starter=$($starter.Id) panel=$($panel.Id)"
}
function Find-Panel([string]$label){
 $condition=New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty,$label)
 $root.FindFirst($subtree,$condition)
}
function Get-PanelControls {
 $root.FindAll($subtree,[System.Windows.Automation.Condition]::TrueCondition)
}
function Invoke-Panel([string]$label){
 $ctrl=Get-PanelControls | Where-Object {$_.Current.Name -eq $label -and $_.Current.ControlType.ProgrammaticName -eq 'ControlType.Button'} | Select-Object -Last 1
 if(!$ctrl){throw "Button unavailable $label"}
 $ctrl.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
 Start-Sleep -Milliseconds 340
}
function Connect-Synthetic {
 Invoke-Panel '连接本机'
 if(!(Find-Panel $env:CODEX_HOME)){throw 'Unexpected directory'}
 foreach($label in @('识别会话和子任务','显示本机标题')){
  $ctrl=Get-PanelControls | Where-Object {$_.Current.Name -eq $label -and $_.Current.ControlType.ProgrammaticName -eq 'ControlType.Button'} | Select-Object -First 1
  $toggle=$ctrl.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern)
  if($toggle.Current.ToggleState -eq 'Off'){$toggle.Toggle();Start-Sleep -Milliseconds 230}
  if($toggle.Current.ToggleState -ne 'On'){throw 'Consent not enabled'}
 }
 $clock=[Diagnostics.Stopwatch]::StartNew()
 Invoke-Panel '开始会话监测'
 do {
  $count=(Get-PanelControls | Where-Object {$_.Current.Name -like '*SD_CANARY_TITLE*'}).Count
  if ($count -gt 0){break}
  Start-Sleep -Milliseconds 80
 } until ($clock.Elapsed.TotalSeconds -gt 12)
 if(!$count){throw 'No synthetic titles found'}
 "connect-ms=$($clock.ElapsedMilliseconds) titles-on-screen=$count"
}
function Hide-Synthetic {
 Invoke-Panel '收到系统托盘'
 Invoke-Panel '收到托盘'
 if (!$panel.WaitForExit(7500)){throw 'panel did not exit'}
 Start-Sleep -Milliseconds 500
 'panel released'
}
function Close-Synthetic {
 Invoke-Panel '完全退出'
 if (!$panel.WaitForExit(7500)){throw 'panel did not exit'}
 Start-Sleep -Milliseconds 450
 if(Get-Process -Name SessionDelta-Desktop -ErrorAction SilentlyContinue | Where-Object {$_.Path -eq $exe}){throw 'host still running'}
 'full exit'
}

$oldHome=$env:CODEX_HOME
$oldCache=$env:LOCALAPPDATA
try {
 $env:CODEX_HOME=$fixturePath
 $env:LOCALAPPDATA=Join-Path $PWD ('.local/test-profile-'+[guid]::NewGuid().ToString('N'))
 $null=New-Item -ItemType Directory -Path $env:LOCALAPPDATA
 Open-Synthetic
 if(!(Find-Panel '示例模式')){throw 'expected demo mode'}
 Connect-Synthetic
 Hide-Synthetic
 if($Seconds){
  & $Python -B -u (Join-Path $PSScriptRoot 'tray_soak.py') $owner.Id $fixturePath --seconds $Seconds
  if($LASTEXITCODE -ne 0){throw 'tray measurement failed'}
 }
 Open-Synthetic
 if(!(Find-Panel '监测中') -or $owner.HasExited){throw 'monitor lost across restore'}
 if($Seconds -ge 315 -and (Get-PanelControls | Where-Object {$_.Current.Name -like '已采样*21*'})){throw 'rolling window was reset'}
 Close-Synthetic
} finally {
 $env:CODEX_HOME=$oldHome
 $env:LOCALAPPDATA=$oldCache
}
