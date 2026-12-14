#Requires -Version 7.2
param(
    [Parameter(Mandatory)][string]$Archive,
    [Parameter(Mandatory)][ValidatePattern('^[A-Fa-f0-9]{64}$')][string]$Sha256
)
$ErrorActionPreference = 'Stop'
$path = (Resolve-Path -LiteralPath $Archive).Path
if ((Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash -ne $Sha256) { throw 'ZIP hash mismatch' }
$name = [IO.Path]::GetFileNameWithoutExtension($path)
if ($name -cnotmatch '^SessionDelta-v\d+\.\d+\.\d+(-rc\.\d+)?-windows-amd64$') { throw 'Invalid ZIP name' }
$allow = @('README.md','README.zh-CN.md','PRIVACY.md','SessionDelta-Desktop.exe','sessiondelta.exe','THIRD-PARTY-NOTICES.txt','LICENSE','NOTICE','SHA256SUMS.txt')
$manifest = @()
$actual = @()
$zip = [IO.Compression.ZipFile]::OpenRead($path)
try {
    if ($zip.Entries.Count -ne $allow.Count) { throw 'Unexpected entry count' }
    foreach ($entry in $zip.Entries) {
        $file = $entry.Name
        if ($file -cnotin $allow -or $entry.FullName -cne "$name/$file" -or $entry.Length -lt 1 -or $entry.Length -gt 32MB) {
            throw 'Unexpected, empty or oversized archive member'
        }
        $stream = $entry.Open()
        $buffer = [IO.MemoryStream]::new()
        try {
            $stream.CopyTo($buffer)
            $bytes = $buffer.ToArray()
        } finally { $stream.Dispose(); $buffer.Dispose() }
        if ($file -ceq 'SHA256SUMS.txt') {
            $manifest = [Text.Encoding]::ASCII.GetString($bytes).TrimEnd() -split '\r?\n'
            continue
        }
        $actual += [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($bytes)).ToLowerInvariant() + '  ' + $file
        $plain = [Text.Encoding]::Latin1.GetString($bytes)
        $wide = $plain.Replace([string][char]0, '')
        foreach ($marker in @('SD_CANARY_', 'facade01-1111-', 'synth-', ':\Users\', ':/Users/', $PSScriptRoot, 'MicrosoftEdgeWebview2Setup.exe')) {
            if ($plain.Contains($marker,[StringComparison]::OrdinalIgnoreCase) -or $wide.Contains($marker,[StringComparison]::OrdinalIgnoreCase)) {
                throw "Package contains a private marker or unexpected payload in $file"
            }
        }
        if ($file.EndsWith('.exe') -and !$plain.StartsWith('MZ')) { throw "Invalid executable $file" }
    }
    if (Compare-Object -ReferenceObject $allow -DifferenceObject @($zip.Entries.Name) -CaseSensitive) { throw 'Duplicate or missing entry' }
    if ($actual.Count -ne ($allow.Count - 1) -or (Compare-Object $manifest $actual -CaseSensitive)) { throw 'Embedded checksum mismatch' }
} finally { $zip.Dispose() }
Write-Output 'ZIP structure, markers and all eight embedded SHA-256 values verified.'
