#Requires -Version 7.2
param([switch]$Install, [string]$OutputDirectory)
$ErrorActionPreference = 'Stop'
if (!$IsWindows -or (go env GOARCH) -ne 'amd64' -or (go env GOOS) -ne 'windows') {
    throw 'Build on Windows x64 with an amd64 Go toolchain'
}
$previousCGO = $env:CGO_ENABLED
$previousLive = $env:SESSIONDELTA_LIVE_CHECK
$previousNotifier = $env:npm_config_update_notifier
Push-Location -LiteralPath $PSScriptRoot
try {
    $env:CGO_ENABLED = '0'
    $env:SESSIONDELTA_LIVE_CHECK = '0'
    $env:npm_config_update_notifier = 'false'
    $version = (Get-Content desktop/package.json -Raw | ConvertFrom-Json).version
    if ($version -notmatch '^\d+\.\d+\.\d+(-rc\.\d+)?$') { throw 'Invalid version' }
    $name = "SessionDelta-v$version-windows-amd64"
    if (!$OutputDirectory) { $OutputDirectory = "release/v$version" }
    $out = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputDirectory)
    if (Test-Path -LiteralPath $out) { throw 'Use a new output folder to preserve previous releases' }
    $stage = Join-Path $PSScriptRoot ('.local/package-' + [guid]::NewGuid().ToString('N'))
    $null = New-Item -ItemType Directory -Path $stage
    $app = Join-Path $stage 'SessionDelta-Desktop.exe'
    $cli = Join-Path $stage 'sessiondelta.exe'
    & ./build-desktop.ps1 -Install:$Install -OutFile $app
    go build -trimpath -buildvcs=false -ldflags '-s -w' -o $cli ./cmd/sessiondelta
    if ($LASTEXITCODE -ne 0 -or (& $cli --version) -cne "SessionDelta $version") { throw 'CLI build or version mismatch' }
    go mod verify
    if ($LASTEXITCODE -ne 0) { throw 'Module verification failed' }
    go test -count=1 -shuffle=on ./...
    if ($LASTEXITCODE -ne 0) { throw 'Go tests failed' }
    go vet -tags 'desktop,production,wv2runtime.error' ./...
    if ($LASTEXITCODE -ne 0) { throw 'Go vet failed' }
    npm.cmd --prefix desktop test
    if ($LASTEXITCODE -ne 0) { throw 'UI tests failed' }

    $docs = @('README.md', 'README.zh-CN.md', 'PRIVACY.md')
    foreach ($doc in $docs) { Copy-Item -LiteralPath "docs/portable/$doc" -Destination $stage }
    foreach ($file in 'LICENSE','NOTICE') { Copy-Item -LiteralPath $file -Destination $stage }
    & ./tools/notices.ps1 -OutFile (Join-Path $stage 'THIRD-PARTY-NOTICES.txt')
    $notes = Get-Content docs/portable/RELEASE_NOTES.md -Raw -Encoding utf8
    if (!$notes.Contains("$name.zip")) { throw 'Release notes refer to a different build' }
    $files = @('SessionDelta-Desktop.exe','sessiondelta.exe','THIRD-PARTY-NOTICES.txt','LICENSE','NOTICE') + $docs
    $hashes = foreach ($file in $files) {
        $path = Join-Path $stage $file
        $item = Get-Item -LiteralPath $path
        if ($item.LinkType -or !$item.Length) { throw "Empty or linked file $file" }
        (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant() + '  ' + $file
    }
    $hashes | Set-Content -LiteralPath "$stage/SHA256SUMS.txt" -Encoding ascii
    # Add exactly these entries, never recurse into a workspace or a data folder.
    $draft = Join-Path $stage "$name.zip"
    $zip = [IO.Compression.ZipFile]::Open($draft, [IO.Compression.ZipArchiveMode]::Create)
    try {
        foreach ($file in ($files + 'SHA256SUMS.txt')) {
            $entry = $zip.CreateEntry("$name/$file", [IO.Compression.CompressionLevel]::Optimal)
            $entry.LastWriteTime = [DateTimeOffset]::new(2000,1,1,0,0,0,[TimeSpan]::Zero)
            $stream = $entry.Open()
            try {
                $data = [IO.File]::ReadAllBytes((Join-Path $stage $file))
                $stream.Write($data,0,$data.Length)
            } finally { $stream.Dispose() }
        }
    } finally { $zip.Dispose() }
    $hash = (Get-FileHash -LiteralPath $draft -Algorithm SHA256).Hash.ToLowerInvariant()
    & ./tools/verify-release.ps1 -Archive $draft -Sha256 $hash
    $null = New-Item -ItemType Directory -Path $out
    Copy-Item -LiteralPath $draft -Destination $out
    Copy-Item -LiteralPath 'docs/portable/RELEASE_NOTES.md' -Destination $out
    "$hash  $name.zip" | Set-Content -LiteralPath "$out/SHA256SUMS.txt" -Encoding ascii
    Get-ChildItem -LiteralPath $out | Select-Object FullName,Length
    Write-Output "SHA256 $hash"
} finally {
    Pop-Location
    $env:CGO_ENABLED = $previousCGO
    $env:SESSIONDELTA_LIVE_CHECK = $previousLive
    $env:npm_config_update_notifier = $previousNotifier
}
