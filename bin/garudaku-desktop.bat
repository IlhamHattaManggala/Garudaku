@echo off
if "%~1"=="" (
    echo Penggunaan: garudaku-desktop ^<berkas.gku^>
    exit /b 1
)
powershell -NoProfile -ExecutionPolicy Bypass -STA -File "%~dp0garudaku-desktop.ps1" -TargetFile "%~1"
