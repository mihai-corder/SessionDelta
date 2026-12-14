param([switch]$Install, [string]$OutFile = (Join-Path $PSScriptRoot 'bin/SessionDelta-Desktop.exe'))
$OutFile = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutFile)
$ErrorActionPreference = 'Stop'
function Invoke-DesktopStep {
    param([scriptblock]$Step)
    & $Step
    if ($LASTEXITCODE -ne 0) { throw "Build failed ($LASTEXITCODE)" }
}
Push-Location -LiteralPath (Join-Path $PSScriptRoot 'desktop')
try {
    if ($Install -or !(Test-Path -LiteralPath 'node_modules/.bin/esbuild.cmd')) {
        Invoke-DesktopStep { npm.cmd ci --no-audit --no-fund --ignore-scripts }
    }
    Invoke-DesktopStep { npm.cmd run build }
    Invoke-DesktopStep { go run appicon.go }
    Invoke-DesktopStep { go tool github.com/akavel/rsrc -manifest manifest.xml -ico dist/app.ico -arch amd64 -o resource_windows_amd64.syso }
    $unexpected = Get-ChildItem -Force -LiteralPath 'dist' | Where-Object { $_.PSIsContainer -or $_.Name -cnotin @('.keep','app.ico','app.js','app.css','index.html') -or $_.LinkType }
    if ($unexpected) { throw 'Unexpected build assets in dist' }
    Invoke-DesktopStep { go build -buildvcs=false -trimpath -tags 'desktop,production,wv2runtime.error' -ldflags '-s -w -H windowsgui' -o $OutFile . }
    Get-Item -LiteralPath $OutFile | Select-Object FullName,Length
} finally {
    Pop-Location
}
