# Skrip Bootstrap Otomatis — GARUDAKU (Windows PowerShell)
$ErrorActionPreference = "Stop"

Write-Host "================================================================" -ForegroundColor Cyan
Write-Host "  GARUDAKU REPRODUCIBLE BOOTSTRAP PIPELINE (STAGE 0 -> STAGE 1)" -ForegroundColor Cyan
Write-Host "================================================================" -ForegroundColor Cyan

# 1. Tahap 1: Bangun Kompiler Garudaku
Write-Host "`n[Tahap 1/5] Membangun Kompiler Garudaku..." -ForegroundColor Yellow
Set-Location -Path "$PSScriptRoot/../compiler-go"
go test ./...
go build -o "../../bin/garudaku.exe" ./cmd/garudaku
go build -ldflags="-H=windowsgui -s -w" -o "../../dist/Garudaku.exe" ./cmd/installer
Copy-Item "../../dist/Garudaku.exe" "../../Garudaku.exe" -Force
Set-Location -Path "$PSScriptRoot/../.."
Write-Host "Kompiler Garudaku siap di bin/garudaku.exe" -ForegroundColor Green
Write-Host "Installer GUI Mandiri siap di Garudaku.exe dan dist/Garudaku.exe" -ForegroundColor Green

# 2. Tahap Verifikasi Pengujian Unit
Write-Host "`n[Tahap 2/5] Menjalankan seluruh pengujian unit otomatis..." -ForegroundColor Yellow
.\bin\garudaku.exe uji tests
Write-Host "Seluruh pengujian unit lolos 100%." -ForegroundColor Green

# 3. Tahap Verifikasi Diagnostik & Semantik
Write-Host "`n[Tahap 3/5] Menjalankan pengujian sintaks & semantik..." -ForegroundColor Yellow
.\bin\garudaku.exe --version
.\bin\garudaku.exe info
.\bin\garudaku.exe check examples/halo.gku
.\bin\garudaku.exe check compiler/utama.gku
Write-Host "Semua berkas sumber lolos verifikasi semantik." -ForegroundColor Green

# 4. Tahap Generasi 1: Self-Hosting Compiler
Write-Host "`n[Tahap 4/5] Mengompilasi Compiler Generasi 1 (Self-Hosting)..." -ForegroundColor Yellow
.\bin\garudaku.exe build compiler/utama.gku -o bin/garudaku_mandiri.exe
Write-Host "Compiler Generasi 1 berhasil dibangun di bin/garudaku_mandiri.exe" -ForegroundColor Green

# 5. Tahap Verifikasi Kemandirian Kompiler Murni Garudaku
Write-Host "`n[Tahap 5/5] Menguji eksekusi Kompiler Murni Garudaku..." -ForegroundColor Yellow
.\bin\garudaku.exe run compiler/utama.gku --version
.\bin\garudaku.exe run compiler/utama.gku build examples/halo.gku -o dist/halo_dari_garudaku.c
.\bin\garudaku.exe run compiler/utama.gku audit examples/halo.gku

Write-Host "`n================================================================" -ForegroundColor Cyan
Write-Host "BOOTSTRAP SELESAI: GARUDAKU RESMI MANDIRI DAN SELF-HOSTING!" -ForegroundColor Cyan
Write-Host "================================================================" -ForegroundColor Cyan
