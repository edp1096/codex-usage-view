$ErrorActionPreference = 'Stop'
$savedCGO, $savedArch, $savedOS = $env:CGO_ENABLED, $env:GOARCH, $env:GOOS
Push-Location $PSScriptRoot
try {
    $go = if (Test-Path '.tools/go/bin/go.exe') { (Resolve-Path '.tools/go/bin/go.exe').Path } else { 'go' }
    $env:CGO_ENABLED='0'
    $env:GOARCH='amd64'
    $env:GOOS='windows'
    & $go test -count=1 ./...
    if ($LASTEXITCODE) { throw 'Tests failed' }
    & $go vet ./...
    if ($LASTEXITCODE) { throw 'Vet failed' }
    New-Item -ItemType Directory -Path dist -Force | Out-Null
    & $go build -trimpath -ldflags='-s -w -H=windowsgui' -o dist/CodexUsageView.exe .
    if ($LASTEXITCODE) { throw 'Build failed' }
    $notices = @()
    $notices += Get-Content -LiteralPath (Join-Path (& $go env GOROOT) 'LICENSE') -Raw -Encoding utf8
    $modules = & $go list -deps -f '{{if .Module}}{{.Module.Dir}}{{end}}' . | Sort-Object -Unique
    if ($LASTEXITCODE) { throw 'Could not list dependencies' }
    foreach ($module in $modules) {
        if (!$module -or $module -eq $PWD.Path) { continue }
        foreach ($file in (Get-ChildItem -LiteralPath $module -Filter 'LICENSE*' -File)) {
            $notices += "$(Split-Path -Leaf $module) / $($file.Name)"
            $notices += Get-Content -LiteralPath $file.FullName -Raw -Encoding utf8
        }
    }
    $notices | Set-Content -LiteralPath dist/NOTICES.txt -Encoding utf8
    Compress-Archive -LiteralPath dist/CodexUsageView.exe,dist/NOTICES.txt,README.md -DestinationPath dist/CodexUsageView-win-x64.zip -Force
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [IO.Compression.ZipFile]::OpenRead((Resolve-Path dist/CodexUsageView-win-x64.zip).Path)
    try {
        $expected = @('CodexUsageView.exe','NOTICES.txt','README.md')
        if (Compare-Object $expected $zip.Entries.FullName) { throw 'Unexpected package contents' }
        $stream = $zip.GetEntry('CodexUsageView.exe').Open()
        try {
            if ((Get-FileHash -InputStream $stream).Hash -ne (Get-FileHash dist/CodexUsageView.exe).Hash) { throw 'ZIP integrity check failed' }
        } finally { $stream.Dispose() }
    } finally { $zip.Dispose() }
    Get-FileHash dist/CodexUsageView.exe,dist/CodexUsageView-win-x64.zip | Format-List
} finally {
    $env:CGO_ENABLED, $env:GOARCH, $env:GOOS = $savedCGO, $savedArch, $savedOS
    Pop-Location
}
