param(
    [Parameter(Mandatory=$true)]
    [string]$TargetFile,
    [int]$Port = 19450
)

$ErrorActionPreference = "Stop"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent $ScriptDir
$GarudakuExe = Join-Path $ScriptDir "garudaku.exe"

if (-not (Test-Path $GarudakuExe)) {
    Write-Host "[GALAT] garudaku.exe tidak ditemukan di $GarudakuExe" -ForegroundColor Red
    exit 1
}

$ResolvedTarget = Resolve-Path $TargetFile -ErrorAction SilentlyContinue
if (-not $ResolvedTarget) {
    Write-Host "[GALAT] Berkas '$TargetFile' tidak ditemukan." -ForegroundColor Red
    exit 1
}

# Jalankan backend Garudaku di proses terpisah
$env:GARUDAKU_DESKTOP_PORT = "$Port"
$Proc = Start-Process -FilePath $GarudakuExe -ArgumentList "run", "`"$($ResolvedTarget.Path)`"" -WorkingDirectory $RootDir -NoNewWindow -PassThru

$BaseUrl = "http://127.0.0.1:$Port"
$Ready = $false

for ($i = 0; $i -lt 40; $i++) {
    if ($Proc.HasExited) {
        Write-Host "[GALAT] Program Garudaku berhenti sebelum jendela terbuka." -ForegroundColor Red
        exit 1
    }
    try {
        $null = Invoke-RestMethod -Uri "$BaseUrl/ui" -Method Get -TimeoutSec 1
        $Ready = $true
        break
    } catch {
        Start-Sleep -Milliseconds 150
    }
}

if (-not $Ready) {
    Write-Host "[GALAT] Server Garudaku Desktop tidak merespons di port $Port." -ForegroundColor Red
    if (-not $Proc.HasExited) { Stop-Process -Id $Proc.Id -Force }
    exit 1
}

try {
    Add-Type -AssemblyName System.Windows.Forms
    Add-Type -AssemblyName System.Drawing
    [System.Windows.Forms.Application]::EnableVisualStyles()

    $ui = Invoke-RestMethod -Uri "$BaseUrl/ui" -Method Get

    $form = New-Object System.Windows.Forms.Form
    $form.Text = [string]$ui.judul
    $form.ClientSize = New-Object System.Drawing.Size([int]$ui.lebar, [int]$ui.tinggi)
    $form.StartPosition = "CenterScreen"
    $form.FormBorderStyle = [System.Windows.Forms.FormBorderStyle]::FixedSingle
    $form.MaximizeBox = $false
    $form.BackColor = [System.Drawing.Color]::FromArgb(245, 247, 250)
    $form.Font = New-Object System.Drawing.Font("Segoe UI", 10)

    $controlsById = @{}
    $inputIds = New-Object System.Collections.Generic.List[string]

    function Sync-UiState($state) {
        foreach ($comp in $state.komponen) {
            $id = [string]$comp.id
            if (-not $controlsById.ContainsKey($id)) { continue }
            $ctrl = $controlsById[$id]
            switch ([string]$comp.jenis) {
                "label" {
                    $ctrl.Text = [string]$comp.teks
                }
                "input" {
                    if ($ctrl.Text -ne [string]$comp.teks) {
                        $ctrl.Text = [string]$comp.teks
                    }
                }
                "tombol" {
                    $ctrl.Text = [string]$comp.teks
                }
                "daftar" {
                    $ctrl.BeginUpdate()
                    $ctrl.Items.Clear()
                    foreach ($it in $comp.item) {
                        $null = $ctrl.Items.Add([string]$it)
                    }
                    $ctrl.EndUpdate()
                }
            }
        }
        if ($state.pesan) {
            foreach ($msg in $state.pesan) {
                $null = [System.Windows.Forms.MessageBox]::Show(
                    [string]$msg.isi,
                    [string]$msg.judul,
                    [System.Windows.Forms.MessageBoxButtons]::OK,
                    [System.Windows.Forms.MessageBoxIcon]::Information
                )
            }
        }
    }

    foreach ($comp in $ui.komponen) {
        $id = [string]$comp.id
        $jenis = [string]$comp.jenis
        $x = [int]$comp.x
        $y = [int]$comp.y
        $w = [int]$comp.lebar
        $h = [int]$comp.tinggi

        switch ($jenis) {
            "label" {
                $lbl = New-Object System.Windows.Forms.Label
                $lbl.Location = New-Object System.Drawing.Point($x, $y)
                $lbl.Size = New-Object System.Drawing.Size($w, $h)
                $lbl.Text = [string]$comp.teks
                $lbl.ForeColor = [System.Drawing.Color]::FromArgb(30, 41, 59)
                $form.Controls.Add($lbl)
                $controlsById[$id] = $lbl
            }
            "input" {
                $tb = New-Object System.Windows.Forms.TextBox
                $tb.Location = New-Object System.Drawing.Point($x, $y)
                $tb.Size = New-Object System.Drawing.Size($w, $h)
                $tb.Text = [string]$comp.teks
                $tb.BackColor = [System.Drawing.Color]::White
                $tb.ForeColor = [System.Drawing.Color]::FromArgb(15, 23, 42)
                $form.Controls.Add($tb)
                $controlsById[$id] = $tb
                $inputIds.Add($id)
            }
            "tombol" {
                $btn = New-Object System.Windows.Forms.Button
                $btn.Location = New-Object System.Drawing.Point($x, $y)
                $btn.Size = New-Object System.Drawing.Size($w, $h)
                $btn.Text = [string]$comp.teks
                $btn.FlatStyle = [System.Windows.Forms.FlatStyle]::System
                $btn.Tag = $id
                $btn.Add_Click({
                    param($sender, $e)
                    $clickedId = [string]$sender.Tag
                    $inputs = @{}
                    foreach ($inId in $inputIds) {
                        $inputs[$inId] = $controlsById[$inId].Text
                    }
                    $body = (@{
                        id_tombol = $clickedId
                        nilai_input = $inputs
                    } | ConvertTo-Json -Compress)
                    $bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
                    $nextState = Invoke-RestMethod -Uri "$BaseUrl/aksi" -Method Post -Body $bytes -ContentType "application/json; charset=utf-8"
                    Sync-UiState $nextState
                })
                $form.Controls.Add($btn)
                $controlsById[$id] = $btn
            }
            "daftar" {
                $lb = New-Object System.Windows.Forms.ListBox
                $lb.Location = New-Object System.Drawing.Point($x, $y)
                $lb.Size = New-Object System.Drawing.Size($w, $h)
                foreach ($it in $comp.item) {
                    $null = $lb.Items.Add([string]$it)
                }
                $form.Controls.Add($lb)
                $controlsById[$id] = $lb
            }
        }
    }

    Sync-UiState $ui
    $null = $form.ShowDialog()
} finally {
    if ($Proc -and (-not $Proc.HasExited)) {
        Stop-Process -Id $Proc.Id -Force -ErrorAction SilentlyContinue
    }
}
