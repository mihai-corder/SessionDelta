#Requires -Version 7.2
param([Parameter(Mandatory)][string]$OutFile)
$ErrorActionPreference = 'Stop'
$notices = [Text.StringBuilder]::new()
$seen = [Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
function Add-LicenseText([string]$Component, [string]$Dir, [switch]$Required) {
    $files = @(Get-ChildItem -File -LiteralPath $Dir | Where-Object {
        $_.Name -match '^(LICENSE|LICENCE|COPYING|NOTICE|PATENTS)([.-].*)?$'
    } | Sort-Object Name)
    if ($Required -and -not ($files.Name -match '^(LICENSE|LICENCE|COPYING)')) {
        throw "No license found for $Component"
    }
    foreach ($file in $files) {
        if (!$seen.Add($file.FullName)) { continue }
        $null = $notices.AppendLine("===== $Component / $($file.Name) =====").AppendLine()
        $null = $notices.AppendLine([IO.File]::ReadAllText($file.FullName).TrimEnd()).AppendLine()
    }
}

$null = $notices.AppendLine('SessionDelta third-party notices').AppendLine()
$null = $notices.AppendLine('These terms apply to the listed third-party components.').AppendLine()
Add-LicenseText "Go $(go env GOVERSION)" (go env GOROOT) -Required
$packages = go list -deps -tags 'desktop,production,wv2runtime.error' -f '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}}|{{.Module.Version}}|{{.Module.Dir}}|{{.Dir}}{{end}}{{end}}' ./desktop ./cmd/sessiondelta
if ($LASTEXITCODE -ne 0 -or !$packages) { throw 'Unable to enumerate runtime modules' }
foreach ($line in ($packages | Sort-Object -Unique)) {
    if (!$line) { continue }
    $module, $version, $base, $package = $line -split '\|'
    Add-LicenseText "$module $version" $base -Required
    $current = $package
    while ($current -ne $base) {
        $relative = [IO.Path]::GetRelativePath($base, $current).Replace('\','/')
        if ($relative.StartsWith('..')) { throw "Unexpected path for $module" }
        Add-LicenseText "$module/$relative $version" $current
        $current = Split-Path -LiteralPath $current
    }
}
$lock = Get-Content desktop/package-lock.json -Raw | ConvertFrom-Json -AsHashtable
foreach ($name in 'react','react-dom','scheduler','lucide-react') {
    $dir = "desktop/node_modules/$name"
    $version = (Get-Content "$dir/package.json" -Raw | ConvertFrom-Json).version
    if ($lock.packages["node_modules/$name"].version -ne $version) { throw "Lock mismatch for $name" }
    Add-LicenseText "$name $version" $dir -Required
}
[IO.File]::WriteAllText($OutFile, $notices.ToString(), [Text.UTF8Encoding]::new($false))
