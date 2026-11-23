; ============================================================
; SKRIP INSTALASI RESMI GARUDAKU (INNO SETUP COMPILER / ISCC)
; Bahasa Pemrograman Mandiri Indonesia
; ============================================================

#define MyAppName "Garudaku"
#define MyAppVersion "0.5.0"
#define MyAppPublisher "Komunitas Pengembang Garudaku"
#define MyAppURL "https://github.com/garudaku"
#define MyAppExeName "garudaku.exe"

[Setup]
; Informasi Aplikasi
AppId={{9B7E4A12-88E2-4F1A-B44F-75D0382E9C5A}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion} (Mandiri)
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}
AppUpdatesURL={#MyAppURL}

; Direktori Tujuan
DefaultDirName={autopf}\Garudaku
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes

; Keluaran Pemasang
OutputDir=..\dist
OutputBaseFilename=Garudaku-Setup
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern

; Arsitektur Sistem Operasi (64-bit Native)
ArchitecturesInstallIn64BitMode=x64
ArchitecturesAllowed=x64

; Perubahan Lingkungan
ChangesEnvironment=yes
ChangesAssociations=yes

[Languages]
Name: "indonesian"; MessagesFile: "compiler:Languages\Indonesian.isl"
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "envPath"; Description: "Tambahkan Garudaku ke Variabel Lingkungan PATH Sistem (Dianjurkan)"; GroupDescription: "Konfigurasi Sistem:"; Flags: checkedonce
Name: "fileAssoc"; Description: "Asosiasikan berkas kode sumber Garudaku (.gku) ke Compiler"; GroupDescription: "Asosiasi Berkas:"; Flags: checkedonce
Name: "desktopicon"; Description: "Buat pintasan Terminal Garudaku di Desktop"; GroupDescription: "Pintasan Desktop:"; Flags: unchecked

[Files]
; Biner Eksekusi Inti
Source: "..\bin\{#MyAppExeName}"; DestDir: "{app}\bin"; Flags: ignoreversion
Source: "..\bin\garudaku_mandiri.exe"; DestDir: "{app}\bin"; Flags: ignoreversion skipifsourcedoesntexist

; Dokumentasi & Panduan
Source: "..\README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\docs\*"; DestDir: "{app}\docs"; Flags: ignoreversion recursesubdirs createallsubdirs

; Berkas Contoh Program
Source: "..\examples\*"; DestDir: "{app}\examples"; Flags: ignoreversion recursesubdirs createallsubdirs

; Ekstensi VS Code Mandiri
Source: "..\dist\garudaku-vscode-1.0.0.vsix"; DestDir: "{app}\vscode"; Flags: ignoreversion skipifsourcedoesntexist

; Web Playground
Source: "..\playground\*"; DestDir: "{app}\playground"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{group}\Garudaku REPL"; Filename: "{cmd}"; Parameters: "/K ""{app}\bin\{#MyAppExeName}"" repl"; WorkingDir: "{userdocs}"
Name: "{group}\Dokumentasi Garudaku"; Filename: "{app}\docs\spesifikasi-bahasa.md"
Name: "{group}\Hapus Instalasi {#MyAppName}"; Filename: "{uninstallexe}"
Name: "{autodesktop}\Garudaku REPL"; Filename: "{cmd}"; Parameters: "/K ""{app}\bin\{#MyAppExeName}"" repl"; WorkingDir: "{userdocs}"; Tasks: desktopicon

[Registry]
; Daftarkan ekstensi .gku
Root: HKA; Subkey: "Software\Classes\.gku"; ValueType: string; ValueName: ""; ValueData: "GarudakuSourceFile"; Flags: uninsdeletevalue; Tasks: fileAssoc
Root: HKA; Subkey: "Software\Classes\GarudakuSourceFile"; ValueType: string; ValueName: ""; ValueData: "Berkas Sumber Garudaku (.gku)"; Flags: uninsdeletekey; Tasks: fileAssoc
Root: HKA; Subkey: "Software\Classes\GarudakuSourceFile\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\bin\{#MyAppExeName},0"; Tasks: fileAssoc
Root: HKA; Subkey: "Software\Classes\GarudakuSourceFile\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\bin\{#MyAppExeName}"" run ""%1"""; Tasks: fileAssoc
Root: HKA; Subkey: "Software\Classes\GarudakuSourceFile\shell\check\command"; ValueType: string; ValueName: ""; ValueData: """{app}\bin\{#MyAppExeName}"" check ""%1"""; Tasks: fileAssoc

[Code]
// Prosedur pembaruan variabel PATH lingkungan Windows saat instalasi dan uninstalasi
procedure CurStepChanged(CurStep: TSetupStep);
var
  PathVar: string;
  AppBinDir: string;
begin
  if (CurStep = ssPostInstall) and WizardIsTaskSelected('envPath') then
  begin
    AppBinDir := ExpandConstant('{app}\bin');
    if RegQueryStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', PathVar) then
    begin
      if Pos(Uppercase(AppBinDir), Uppercase(PathVar)) = 0 then
      begin
        PathVar := PathVar + ';' + AppBinDir;
        RegWriteStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', PathVar);
      end;
    end
    else
    begin
      RegWriteStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', AppBinDir);
    end;
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  PathVar: string;
  AppBinDir: string;
  P: Integer;
begin
  if CurUninstallStep = usPostUninstall then
  begin
    AppBinDir := ExpandConstant('{app}\bin');
    if RegQueryStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', PathVar) then
    begin
      P := Pos(Uppercase(AppBinDir), Uppercase(PathVar));
      if P > 0 then
      begin
        Delete(PathVar, P, Length(AppBinDir) + 1);
        RegWriteStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', PathVar);
      end;
    end;
  end;
end;

