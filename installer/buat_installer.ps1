# Skrip Pembuat Pemasang Resmi Garudaku (Inno Setup / Standalone)

$ErrorActionPreference = "Continue"

$workspaceRoot = Resolve-Path "$PSScriptRoot\.."
$distDir = Join-Path $workspaceRoot "dist"
if (-not (Test-Path $distDir)) {
    New-Item -ItemType Directory -Path $distDir | Out-Null
}

Write-Host "============================================================"
Write-Host "PEMBUAT INSTALASI RESMI GARUDAKU (GARUDAKU-SETUP)"
Write-Host "============================================================"

# Cari kompilator Inno Setup (ISCC.exe)
$isccPaths = @(
    "ISCC.exe",
    "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe",
    "${env:ProgramFiles}\Inno Setup 6\ISCC.exe",
    "${env:ProgramFiles(x86)}\Inno Setup 5\ISCC.exe",
    "${env:ProgramFiles}\Inno Setup 5\ISCC.exe",
    "${env:LOCALAPPDATA}\Programs\Inno Setup 6\ISCC.exe"
)

$foundISCC = $null
foreach ($path in $isccPaths) {
    if (Get-Command $path -ErrorAction SilentlyContinue) {
        $foundISCC = (Get-Command $path).Source
        break
    } elseif (Test-Path $path) {
        $foundISCC = $path
        break
    }
}

$issScript = Join-Path $PSScriptRoot "garudaku_setup.iss"

if ($foundISCC) {
    Write-Host "[OK] Inno Setup Compiler ditemukan di: $foundISCC"
    Write-Host "[*] Mengompilasi $issScript..."
    & $foundISCC $issScript
    if ($LASTEXITCODE -eq 0) {
        Write-Host "[SUKSES] Berkas pemasang berhasil dibuat: $distDir\Garudaku-Setup.exe"
    } else {
        Write-Host "[PERINGATAN] Gagal mengompilasi skrip Inno Setup."
    }
} else {
    Write-Host "[INFO] Inno Setup (ISCC.exe) tidak terdeteksi pada sistem ini."
    Write-Host "[*] Menyusun paket instalasi mandiri Windows (One-Click Installer)..."
}

# Selalu buat installer batch mandiri portabel sebagai alternatif universal
$batInstaller = Join-Path $distDir "Pasang-Garudaku.bat"
$batContent = @"
@echo off
setlocal
title Pemasang Otomatis Garudaku
echo ============================================================
echo PEMASANG MANDIRI BAHASA PEMROGRAMAN GARUDAKU
echo Garudaku version 1.0.0 (Native 64-bit)
echo ============================================================
echo.

set "TARGET_DIR=%LOCALAPPDATA%\Garudaku"
set "BIN_DIR=%TARGET_DIR%\bin"

echo [*] Menyiapkan folder tujuan di: %TARGET_DIR%
if not exist "%BIN_DIR%" mkdir "%BIN_DIR%"

echo [*] Menyalin biner compiler garudaku.exe...
copy /y "%~dp0..\bin\garudaku.exe" "%BIN_DIR%\garudaku.exe" >nul
if exist "%~dp0..\bin\garudaku_mandiri.exe" copy /y "%~dp0..\bin\garudaku_mandiri.exe" "%BIN_DIR%\garudaku_mandiri.exe" >nul

echo [*] Mendaftarkan direktori ke variabel lingkungan PATH pengguna...
powershell -NoProfile -Command "[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ';%BIN_DIR%', 'User')"

echo [*] Mendaftarkan ekstensi berkas .gku ke Garudaku...
assoc .gku=GarudakuSourceFile >nul 2>&1
ftype GarudakuSourceFile="%BIN_DIR%\garudaku.exe" run "%%1" >nul 2>&1

echo.
echo ============================================================
echo [LULUS] INSTALASI GARUDAKU SELESAI DENGAN SUKSES!
echo.
echo Silakan buka terminal baru (CMD atau PowerShell) dan ketik:
echo   garudaku version
echo   garudaku repl
echo ============================================================
pause
"@

Set-Content -Path $batInstaller -Value $batContent -Encoding ASCII
Write-Host "[SUKSES] Berkas paket instalasi portabel Windows dibuat: $batInstaller"
Write-Host "Skrip instalasi Inno Setup tersedia di: $issScript"

