; Per-user installer. Built by scripts/build-installer.ps1:
;   iscc /DAppVersion=1.0.0 /DFileVersion=1.0.0.0 /DArch=x64 /DSource=..\publish\x64 /O..\dist installer\jaywalk.iss
; With /DPrivacy=<folder of the privacy policy as text>, it shows the policy and asks about the usage statistics.
; Without the wizard: setup.exe /VERYSILENT /ROLE=client [/CONNECT=192.168.0.10] [/SECRETFILE=C:\path\secret]
#ifndef AppVersion
  #error Set AppVersion
#endif
#ifndef FileVersion
  #error Set FileVersion
#endif
#ifndef Arch
  #error Set Arch to x64 or arm64
#endif

[Setup]
; Never change the id: Windows uses it to recognize updates.
AppId={{7D3E0C52-41B9-4E0E-9A57-2C8F6B1D90E4}
AppName=Jaywalk
AppVersion={#AppVersion}
AppVerName=Jaywalk {#AppVersion}
AppPublisher=Marcelo Roman
AppPublisherURL=https://github.com/marcelo-roman/jaywalk
AppSupportURL=https://github.com/marcelo-roman/jaywalk/issues
VersionInfoVersion={#FileVersion}
VersionInfoProductName=Jaywalk
VersionInfoProductTextVersion={#AppVersion}
DefaultDirName={localappdata}\Programs\Jaywalk
DisableDirPage=yes
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
MinVersion=10.0.14393
#if Arch == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#else
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#endif
OutputBaseFilename=Jaywalk-{#AppVersion}-{#Arch}-setup
SetupIconFile=jaywalk.ico
UninstallDisplayIcon={app}\jaywalk.exe
LicenseFile=..\LICENSE
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
ShowLanguageDialog=auto
#ifdef SignedUninstallerDir
SignedUninstaller=yes
SignedUninstallerDir={#SignedUninstallerDir}
#endif

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "ptbr"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"
Name: "es"; MessagesFile: "compiler:Languages\Spanish.isl"

[CustomMessages]
en.RoleTitle=This machine
en.RoleText=What does this machine do?
en.RoleHint=Install it on all of them. Then open Jaywalk on the one that has the mouse and keyboard and click Add machine.
en.RoleServer=It has the mouse and keyboard that I want to share (server)
en.RoleClient=It is controlled by the mouse and keyboard of another machine (client)
en.SecretFileMissing=The file of the secret was not found: %1
en.TaskStart=Start with Windows
en.TaskDesktop=Create a shortcut on the desktop
en.TaskFirewall=Allow it in Windows Firewall, only from the local network (asks for an administrator)
en.FirewallFailed=The firewall was not changed. If Windows asks when Jaywalk opens, allow the access.
en.SecretFailed=The secret could not be created. After the installation, run "jaywalk keygen".
en.SettingsFailed=The settings could not be written to %1
en.ServiceInstalled=The Jaywalk service is installed and keeps the program in use. Run "jaywalk service remove" and start the installer again.
en.PrivacyTitle=Privacy
en.PrivacyDescription=May Jaywalk send anonymous usage statistics?
en.PrivacyShare=&Yes, share anonymous usage statistics
en.PrivacyRefuse=N&o, send nothing
ptbr.RoleTitle=Esta máquina
ptbr.RoleText=O que esta máquina faz?
ptbr.RoleHint=Instale em todas. Depois abra o Jaywalk na que tem o mouse e o teclado e clique em Adicionar máquina.
ptbr.RoleServer=Tem o mouse e o teclado que quero compartilhar (servidor)
ptbr.RoleClient=É controlada pelo mouse e teclado de outra máquina (cliente)
ptbr.SecretFileMissing=O arquivo do segredo não foi encontrado: %1
ptbr.TaskStart=Iniciar com o Windows
ptbr.TaskDesktop=Criar um atalho na área de trabalho
ptbr.TaskFirewall=Permitir no Firewall do Windows, só pela rede local (pede um administrador)
ptbr.FirewallFailed=O firewall não foi alterado. Se o Windows perguntar quando o Jaywalk abrir, permita o acesso.
ptbr.SecretFailed=Não foi possível criar o segredo. Depois da instalação, execute "jaywalk keygen".
ptbr.SettingsFailed=Não foi possível gravar as configurações em %1
ptbr.ServiceInstalled=O serviço do Jaywalk está instalado e mantém o programa em uso. Execute "jaywalk service remove" e abra o instalador de novo.
ptbr.PrivacyTitle=Privacidade
ptbr.PrivacyDescription=O Jaywalk pode enviar estatísticas anônimas de uso?
ptbr.PrivacyShare=&Sim, compartilhar estatísticas anônimas de uso
ptbr.PrivacyRefuse=&Não, não enviar nada
es.RoleTitle=Este equipo
es.RoleText=¿Qué hace este equipo?
es.RoleHint=Instala en todos. Después abre Jaywalk en el que tiene el ratón y el teclado y haz clic en Añadir equipo.
es.RoleServer=Tiene el ratón y el teclado que quiero compartir (servidor)
es.RoleClient=Lo controlan el ratón y el teclado de otro equipo (cliente)
es.SecretFileMissing=No se encontró el archivo del secreto: %1
es.TaskStart=Iniciar con Windows
es.TaskDesktop=Crear un acceso directo en el escritorio
es.TaskFirewall=Permitir en el Firewall de Windows, solo desde la red local (pide un administrador)
es.FirewallFailed=No se cambió el firewall. Si Windows pregunta cuando se abra Jaywalk, permite el acceso.
es.SecretFailed=No se pudo crear el secreto. Después de la instalación, ejecuta "jaywalk keygen".
es.SettingsFailed=No se pudo guardar la configuración en %1
es.ServiceInstalled=El servicio de Jaywalk está instalado y mantiene el programa en uso. Ejecuta "jaywalk service remove" y abre el instalador de nuevo.
es.PrivacyTitle=Privacidad
es.PrivacyDescription=¿Jaywalk puede enviar estadísticas anónimas de uso?
es.PrivacyShare=&Sí, compartir estadísticas anónimas de uso
es.PrivacyRefuse=&No, no enviar nada

[Tasks]
Name: "autostart"; Description: "{cm:TaskStart}"
Name: "firewall"; Description: "{cm:TaskFirewall}"; Check: not HasFirewallRule
Name: "desktop"; Description: "{cm:TaskDesktop}"; Flags: unchecked

[InstallDelete]
Type: filesandordirs; Name: "{app}\licenses"
; Shortcuts of flit, the name until December 2026.
Type: files; Name: "{userprograms}\flit.lnk"
Type: files; Name: "{userdesktop}\flit.lnk"
Type: files; Name: "{%USERPROFILE}\Desktop\flit.lnk"
Type: files; Name: "{userstartup}\flit.vbs"
Type: files; Name: "{userstartup}\flit-cliente.vbs"
Type: files; Name: "{userstartup}\flit servidor.lnk"

[Files]
Source: "{#Source}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs
#ifdef Privacy
Source: "{#Privacy}\*.txt"; Flags: dontcopy
#endif
; Settings of flit. Its folder is left alone.
Source: "{userappdata}\flit\flit.yaml"; DestDir: "{userappdata}\jaywalk"; DestName: "jaywalk.yaml"; Flags: external skipifsourcedoesntexist onlyifdoesntexist uninsneveruninstall
Source: "{userappdata}\flit\secret"; DestDir: "{userappdata}\jaywalk"; Flags: external skipifsourcedoesntexist onlyifdoesntexist uninsneveruninstall

[Icons]
Name: "{userprograms}\Jaywalk"; Filename: "{app}\jaywalk.exe"
Name: "{userdesktop}\Jaywalk"; Filename: "{app}\jaywalk.exe"; Tasks: desktop

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueName: "jaywalk"; ValueType: string; ValueData: """{app}\jaywalk.exe"" -background"; Flags: uninsdeletevalue; Tasks: autostart
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueName: "jaywalk"; ValueType: none; Flags: deletevalue; Tasks: not autostart
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueName: "flit"; ValueType: none; Flags: deletevalue

[Run]
Filename: "{app}\jaywalk.exe"; Description: "{cm:LaunchProgram,Jaywalk}"; Flags: nowait postinstall skipifsilent
Filename: "{app}\jaywalk.exe"; Parameters: "-background"; Flags: nowait; Check: ClosedInSilence

[Code]
const
  TrayClass = 'jaywalkTray'; { internal/tray/tray_windows.go }
  TrayClose = $8005;
  FirewallRule = 'Jaywalk on the local network'; { the package of the Microsoft Store has rules called Jaywalk }

var
  RolePage: TInputOptionWizardPage;
  HadSettings, HadSecret, WasOpen: Boolean;
#ifdef Privacy
  PrivacyPage: TWizardPage;
  ShareButton, RefuseButton: TNewRadioButton;
#endif

function SettingsFile: String;
begin
  Result := ExpandConstant('{userappdata}\jaywalk\jaywalk.yaml');
end;

function SecretFile: String;
begin
  Result := ExpandConstant('{userappdata}\jaywalk\secret');
end;

function IsClient: Boolean;
begin
  Result := RolePage.SelectedValueIndex = 1;
end;

function HasFirewallRule: Boolean;
var
  Code: Integer;
begin
  Result := Exec(ExpandConstant('{sys}\netsh.exe'), 'advfirewall firewall show rule name="' + FirewallRule + '"', '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0);
end;

function HasService: Boolean;
begin
  Result := RegKeyExists(HKLM, 'SYSTEM\CurrentControlSet\Services\jaywalk');
end;

function RunAsAdministrator(Commands: String): Boolean;
var
  Code: Integer;
begin
  Result := ShellExec('runas', ExpandConstant('{cmd}'), '/c "' + Commands + '"', '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0);
end;

{ The tray window ends the program in order, so a grabbed mouse is given back. }
procedure QuitApp;
var
  Tray: HWND;
  I: Integer;
begin
  Tray := FindWindowByClassName(TrayClass);
  if Tray = 0 then Exit;
  WasOpen := True;
  PostMessage(Tray, TrayClose, 0, 0);
  for I := 1 to 50 do begin
    Sleep(100);
    if FindWindowByClassName(TrayClass) = 0 then Break;
  end;
  Sleep(500);
end;

{ Without the wizard nobody is asked to open it again, and a client that stays closed cannot be controlled. }
function ClosedInSilence: Boolean;
begin
  Result := WizardSilent and WasOpen;
end;

function InitializeSetup: Boolean;
begin
  HadSettings := FileExists(SettingsFile) or FileExists(ExpandConstant('{userappdata}\flit\flit.yaml'));
  HadSecret := FileExists(SecretFile) or FileExists(ExpandConstant('{userappdata}\flit\secret'));
  Result := True;
end;

#ifdef Privacy
{ Who already answered, here or in the program, is not asked again. }
function HasAnswerInSettings: Boolean;
var
  Settings: AnsiString;
begin
  Result := LoadStringFromFile(SettingsFile, Settings) and
    ((Pos(#10 + 'statistics: true', String(Settings)) > 0) or (Pos(#10 + 'statistics: false', String(Settings)) > 0));
end;

function HasAnswer: Boolean;
begin
  Result := ShareButton.Checked or RefuseButton.Checked;
end;

function ReadPolicy: String;
var
  Lines: TArrayOfString;
  I: Integer;
begin
  ExtractTemporaryFile(ActiveLanguage + '.txt');
  LoadStringsFromFile(ExpandConstant('{tmp}\') + ActiveLanguage + '.txt', Lines);
  for I := 0 to GetArrayLength(Lines) - 1 do Result := Result + Lines[I] + #13#10;
end;

procedure OnAnswer(Sender: TObject);
begin
  WizardForm.NextButton.Enabled := True;
end;

function AddAnswer(Text: String; Top: Integer): TNewRadioButton;
begin
  Result := TNewRadioButton.Create(PrivacyPage);
  Result.Parent := PrivacyPage.Surface;
  Result.Caption := Text;
  Result.Top := Top;
  Result.Width := PrivacyPage.SurfaceWidth;
  Result.Height := ScaleY(20);
  Result.Anchors := [akLeft, akRight, akBottom];
  Result.OnClick := @OnAnswer;
end;

procedure AddPrivacyPage;
var
  Policy: TNewMemo;
begin
  PrivacyPage := CreateCustomPage(wpLicense, CustomMessage('PrivacyTitle'), CustomMessage('PrivacyDescription'));
  Policy := TNewMemo.Create(PrivacyPage);
  Policy.Parent := PrivacyPage.Surface;
  Policy.Width := PrivacyPage.SurfaceWidth;
  Policy.Height := PrivacyPage.SurfaceHeight - ScaleY(52);
  Policy.Anchors := [akLeft, akTop, akRight, akBottom];
  Policy.ReadOnly := True;
  Policy.ScrollBars := ssVertical;
  Policy.Text := ReadPolicy;
  ShareButton := AddAnswer(CustomMessage('PrivacyShare'), PrivacyPage.SurfaceHeight - ScaleY(44));
  RefuseButton := AddAnswer(CustomMessage('PrivacyRefuse'), PrivacyPage.SurfaceHeight - ScaleY(22));
end;

{ Neither answer comes chosen, so going on takes a choice. }
procedure CurPageChanged(CurPageID: Integer);
begin
  if CurPageID = PrivacyPage.ID then WizardForm.NextButton.Enabled := HasAnswer;
end;

{ The program reads this file when it opens, keeps the answer in its settings and removes the file. }
procedure WriteAnswer;
var
  Answer: String;
begin
  if not HasAnswer then Exit;
  if ShareButton.Checked then Answer := 'yes' else Answer := 'no';
  SaveStringToFile(ExtractFilePath(SettingsFile) + 'statistics-answer', Answer, False);
end;
#endif

procedure InitializeWizard;
begin
  RolePage := CreateInputOptionPage(wpLicense, CustomMessage('RoleTitle'), CustomMessage('RoleText'), CustomMessage('RoleHint'), True, False);
  RolePage.Add(CustomMessage('RoleServer'));
  RolePage.Add(CustomMessage('RoleClient'));
  RolePage.SelectedValueIndex := 0;
  if CompareText(ExpandConstant('{param:ROLE}'), 'client') = 0 then RolePage.SelectedValueIndex := 1;
#ifdef Privacy
  AddPrivacyPage;
#endif
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := (PageID = RolePage.ID) and HadSettings;
#ifdef Privacy
  if PageID = PrivacyPage.ID then Result := WizardSilent or HasAnswerInSettings;
#endif
end;

function IsAddress(Value: String): Boolean;
var
  I: Integer;
begin
  Result := True;
  for I := 1 to Length(Value) do
    if Pos(Lowercase(Value[I]), 'abcdefghijklmnopqrstuvwxyz0123456789.-_:[],') = 0 then Result := False;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Given: String;
  Code: Integer;
begin
  Given := ExpandConstant('{param:SECRETFILE}');
  if (Given <> '') and not FileExists(Given) then
    Result := FmtMessage(CustomMessage('SecretFileMissing'), [Given])
  else if HasService then
    Result := CustomMessage('ServiceInstalled')
  else begin
    QuitApp;
    if DirExists(ExpandConstant('{userappdata}\flit')) then
      Exec(ExpandConstant('{sys}\taskkill.exe'), '/f /im flit.exe', '', SW_HIDE, ewWaitUntilTerminated, Code);
  end;
end;

procedure WriteSettings;
var
  Body, Address: String;
begin
  if IsClient then begin
    Address := Trim(ExpandConstant('{param:CONNECT}'));
    if (Address = '') or not IsAddress(Address) then Address := 'auto';
    Body := 'client:' + #10 + '  connect: "' + Address + '"' + #10 + '  reconnect: 2s' + #10;
  end else
    Body := 'server:' + #10 + '  listen: 0.0.0.0:24801' + #10;
  Body := '# Written by the Jaywalk installer. Editing it by hand still works.' + #10#10 + Body;
  if not SaveStringToFile(SettingsFile, AnsiString(Body), False) then
    SuppressibleMsgBox(FmtMessage(CustomMessage('SettingsFailed'), [SettingsFile]), mbError, MB_OK, IDOK);
end;

{ A client needs no secret: it gets a key of its own when it is added on the server. }
procedure WriteSecret;
var
  Given: AnsiString;
  Code: Integer;
begin
  if LoadStringFromFile(ExpandConstant('{param:SECRETFILE}'), Given) then begin
    if not SaveStringToFile(SecretFile, AnsiString(Trim(String(Given))) + #10, False) then
      SuppressibleMsgBox(FmtMessage(CustomMessage('SettingsFailed'), [SecretFile]), mbError, MB_OK, IDOK);
  end else if not HadSettings and not IsClient then
    if not (Exec(ExpandConstant('{app}\jaywalk.exe'), 'keygen -o "' + SecretFile + '"', '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0)) then
      SuppressibleMsgBox(CustomMessage('SecretFailed'), mbError, MB_OK, IDOK);
end;

{ By program, so it also takes away the block that Windows writes when its own question is refused. }
function ForgetInFirewall: String;
begin
  Result := 'netsh advfirewall firewall delete rule name=all program="' + ExpandConstant('{app}\jaywalk.exe') + '"';
end;

procedure AllowInFirewall;
var
  Commands: String;
begin
  Commands := 'netsh advfirewall firewall delete rule name="flit" & netsh advfirewall firewall delete rule name="flit mdns"'
    + ' & ' + ForgetInFirewall
    + ' & netsh advfirewall firewall add rule name="' + FirewallRule + '" dir=in action=allow enable=yes profile=any remoteip=localsubnet program="' + ExpandConstant('{app}\jaywalk.exe') + '"';
  if not RunAsAdministrator(Commands) then
    SuppressibleMsgBox(CustomMessage('FirewallFailed'), mbInformation, MB_OK, IDOK);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep <> ssPostInstall then Exit;
  ForceDirectories(ExtractFileDir(SettingsFile));
  if not HadSettings then WriteSettings;
  if not HadSecret then WriteSecret;
#ifdef Privacy
  WriteAnswer;
#endif
  if WizardIsTaskSelected('firewall') then AllowInFirewall;
end;

{ Settings in %APPDATA%\jaywalk are kept: they hold the secret and the keys. }
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Commands: String;
begin
  if CurUninstallStep <> usUninstall then Exit;
  QuitApp;
  if HasService then
    Commands := 'sc stop jaywalk & taskkill /f /im jaywalk.exe & sc delete jaywalk & ';
  if HasFirewallRule or (Commands <> '') then
    RunAsAdministrator(Commands + ForgetInFirewall);
end;
