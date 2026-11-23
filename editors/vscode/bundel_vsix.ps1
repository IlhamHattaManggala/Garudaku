# Skrip Pembundel Ekstensi VS Code Garudaku (.vsix)

$ErrorActionPreference = "Stop"

$workspaceRoot = Resolve-Path "$PSScriptRoot\..\.."
$distDir = Join-Path $workspaceRoot "dist"
if (-not (Test-Path $distDir)) {
    New-Item -ItemType Directory -Path $distDir | Out-Null
}

$vsixOutput = Join-Path $distDir "garudaku-vscode-1.0.0.vsix"
$tempDir = Join-Path $env:TEMP "garudaku_vsix_build"

if (Test-Path $tempDir) {
    Remove-Item -Recurse -Force $tempDir
}
New-Item -ItemType Directory -Path $tempDir | Out-Null
$extDir = Join-Path $tempDir "extension"
New-Item -ItemType Directory -Path $extDir | Out-Null

# Salin berkas manifest VSIX
Copy-Item "$PSScriptRoot\[Content_Types].xml" -Destination $tempDir
Copy-Item "$PSScriptRoot\extension.vsixmanifest" -Destination $tempDir

# Salin isi ekstensi ke subdirektori extension/
Copy-Item "$PSScriptRoot\package.json" -Destination $extDir
Copy-Item "$PSScriptRoot\icon.png" -Destination $extDir
Copy-Item "$PSScriptRoot\README.md" -Destination $extDir
Copy-Item "$PSScriptRoot\client.js" -Destination $extDir
Copy-Item "$PSScriptRoot\language-configuration.json" -Destination $extDir
Copy-Item -Recurse "$PSScriptRoot\syntaxes" -Destination $extDir
Copy-Item -Recurse "$PSScriptRoot\snippets" -Destination $extDir

# Hapus berkas lama jika ada
if (Test-Path $vsixOutput) {
    Remove-Item -Force $vsixOutput
}

# Kompresi ke format ZIP dengan ekstensi .vsix
Add-Type -AssemblyName System.IO.Compression.FileSystem
[System.IO.Compression.ZipFile]::CreateFromDirectory($tempDir, $vsixOutput)

# Bersihkan direktori sementara
Remove-Item -Recurse -Force $tempDir

Write-Host "Paket ekstensi VS Code berhasil dibuat: $vsixOutput"
Write-Host "Untuk memasang, jalankan perintah: code --install-extension `"$vsixOutput`""

