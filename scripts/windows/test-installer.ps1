param(
    [string]$InstallerPath = 'dist/AP-Lite-Windows-x64-Setup.exe',
    [string]$ArchivePath = 'dist/AP-Lite-Windows-x64.zip'
)

$ErrorActionPreference = 'Stop'
$installer = (Resolve-Path -LiteralPath $InstallerPath).Path
$archive = (Resolve-Path -LiteralPath $ArchivePath).Path
$installDir = Join-Path $env:LOCALAPPDATA 'Programs\AP Lite'
$player = Join-Path $installDir 'APLite.exe'
$uninstaller = Join-Path $installDir 'unins000.exe'
$shortcut = Join-Path ([Environment]::GetFolderPath('Programs')) 'AP Lite.lnk'
$registration = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\HughOzean.AP-Lite_is1'
$silent = @('/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', '/SP-')
$work = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())

function Invoke-CheckedProcess($file, $arguments) {
    $process = Start-Process -FilePath $file -ArgumentList $arguments -Wait -PassThru
    if ($process.ExitCode -ne 0) { throw "$file returned exit code $($process.ExitCode)" }
}

if ((Test-Path -LiteralPath $installDir) -or (Test-Path -LiteralPath $shortcut) -or (Test-Path -LiteralPath $registration)) {
    throw 'An AP Lite installation or shortcut already exists. Run this test in a clean Windows user profile.'
}

Expand-Archive -LiteralPath $archive -DestinationPath $work
$reference = Join-Path $work 'AP-Lite-Windows'
$playlist = Join-Path $installDir 'smoke-test.m3u'
try {
    Invoke-CheckedProcess $installer $silent
    $installed = Get-ItemProperty -LiteralPath $registration
    $version = (Get-Content -LiteralPath "$PSScriptRoot/../../VERSION" -Raw).Trim()
    if ($installed.DisplayVersion -ne $version) {
        throw "Expected a per-user uninstall entry for version $version"
    }
    if (!(Test-Path -LiteralPath $shortcut -PathType Leaf)) { throw 'Start menu shortcut missing' }
    $shell = New-Object -ComObject WScript.Shell
    $target = $shell.CreateShortcut($shortcut).TargetPath
    if ([IO.Path]::GetFullPath($target) -ne [IO.Path]::GetFullPath($player)) {
        throw "Start menu shortcut points to the wrong executable: $target"
    }

    Set-Content -LiteralPath $playlist -Value '#EXTM3U'
    Invoke-CheckedProcess $installer $silent
    foreach ($file in Get-ChildItem -LiteralPath $reference -Recurse -File) {
        $relative = [IO.Path]::GetRelativePath($reference, $file.FullName)
        $actual = Get-FileHash -LiteralPath (Join-Path $installDir $relative)
        if ($actual.Hash -ne (Get-FileHash -LiteralPath $file.FullName).Hash) {
            throw "Installed file differs from portable release: $relative"
        }
    }
    # Exercise the installed binary's noninteractive entry point without requiring a display.
    Invoke-CheckedProcess $player @('--ap-lite-update-helper')
    python "$PSScriptRoot/../smoke-decoder.py" (Join-Path $installDir 'bin/ffmpeg.exe')
    if ($LASTEXITCODE -ne 0) { throw 'Installed decoder failed its playback test' }

    Invoke-CheckedProcess $uninstaller $silent
    foreach ($item in @($player, $uninstaller, $shortcut, (Join-Path $installDir 'bin'), (Join-Path $installDir 'Licenses'))) {
        if (Test-Path -LiteralPath $item) { throw "Uninstall left a managed item: $item" }
    }
    if (Test-Path -LiteralPath $registration) { throw 'Uninstall left a Windows uninstall entry' }
    if ((Get-Content -LiteralPath $playlist -Raw).Trim() -ne '#EXTM3U') { throw 'User playlist was modified' }
    Write-Host 'Verified per-user install, shortcut, reinstall, release payload, decoder and uninstall.'
} finally {
    if (Test-Path -LiteralPath $uninstaller) { Invoke-CheckedProcess $uninstaller $silent }
    if (Test-Path -LiteralPath $playlist) { Remove-Item -LiteralPath $playlist }
    if ((Test-Path -LiteralPath $installDir) -and !(Get-ChildItem -LiteralPath $installDir -Force)) {
        [IO.Directory]::Delete($installDir)
    }
    Remove-Item -LiteralPath $work -Recurse -Force
}
