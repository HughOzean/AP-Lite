# Build the per-user installer from the same archive the desktop updater uses.
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$dist = Join-Path $root 'dist'
$version = (Get-Content (Join-Path $root 'VERSION') -Raw).Trim()
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw 'Expected a stable X.Y.Z version in VERSION.' }

$compiler = Get-Command ISCC.exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1 -ExpandProperty Source
if (-not $compiler) {
    foreach ($programs in @(${env:ProgramFiles(x86)}, $env:ProgramFiles)) {
        $candidate = Join-Path $programs 'Inno Setup 6\ISCC.exe'
        if (Test-Path -LiteralPath $candidate -PathType Leaf) {
            $compiler = $candidate
            break
        }
    }
}
if (-not $compiler) { throw 'Install Inno Setup 6.5 or newer.' }

$staging = Join-Path ([IO.Path]::GetTempPath()) ('aplite-installer-' + [guid]::NewGuid())
New-Item -Path $staging -ItemType Directory | Out-Null
try {
    Expand-Archive -LiteralPath (Join-Path $dist 'AP-Lite-Windows-x64.zip') -DestinationPath $staging
    $payload = Join-Path $staging 'AP-Lite-Windows'
    & $compiler "/DAppVersion=$version" "/DPayload=$payload" "/O$dist" (Join-Path $PSScriptRoot 'installer.iss')
    if ($LASTEXITCODE -ne 0) { throw "Inno Setup compilation failed ($LASTEXITCODE)." }
} finally {
    Remove-Item -LiteralPath $staging -Recurse -Force
}
