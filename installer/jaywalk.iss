; Per-user installer. Built by scripts/build-installer.ps1:
;   iscc /DAppVersion=1.0.0 /DFileVersion=1.0.0.0 /DArch=x64 /DSource=..\publish\x64 /O..\dist installer\jaywalk.iss
; Without the wizard: setup.exe /VERYSILENT /ROLE=client /SECRETFILE=C:\path\secret [/CONNECT=192.168.0.10]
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

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "ptbr"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"

[CustomMessages]
en.RoleTitle=This machine
en.RoleText=What does this machine do?
en.RoleHint=Install first on the machine that has the mouse and keyboard.
en.RoleServer=It has the mouse and keyboard that I want to share (server)
en.RoleClient=It is controlled by the mouse and keyboard of another machine (client)
en.LinkTitle=Connection to the server
en.LinkText=Which secret does the server use?
en.LinkHint=The installer showed the secret at the end, on the machine that has the mouse and keyboard. It is also in the file %APPDATA%\jaywalk\secret of that machine.
en.LinkSecret=Secret:
en.LinkAddress=Address of the server (leave it empty to find it on the network):
en.SecretMissing=Type the secret of the server.
en.AddressInvalid=The address can only be a name or an IP, with or without a port.
en.SecretFileMissing=The file of the secret was not found: %1
en.ShowTitle=Secret of your machines
en.ShowText=Copy this secret. The installer asks for it on the other machines.
en.ShowHint=Treat it like a password: whoever has it and is on your network can type on your machines.%n%nIt stays in this file, in case you need it again:
en.ShowCopy=&Copy
en.ShowCopied=Copied
en.TaskStart=Start with Windows
en.TaskDesktop=Create a shortcut on the desktop
en.TaskFirewall=Allow it in Windows Firewall, only from the local network (asks for an administrator)
en.FirewallFailed=The firewall was not changed. If Windows asks when Jaywalk opens, allow the access.
en.SecretFailed=The secret could not be created. After the installation, run "jaywalk keygen".
en.SettingsFailed=The settings could not be written to %1
en.ServiceInstalled=The Jaywalk service is installed and keeps the program in use. Run "jaywalk service remove" and start the installer again.
ptbr.RoleTitle=Esta máquina
ptbr.RoleText=O que esta máquina faz?
ptbr.RoleHint=Instale primeiro na máquina que tem o mouse e o teclado.
ptbr.RoleServer=Tem o mouse e o teclado que quero compartilhar (servidor)
ptbr.RoleClient=É controlada pelo mouse e teclado de outra máquina (cliente)
ptbr.LinkTitle=Conexão com o servidor
ptbr.LinkText=Qual é o segredo do servidor?
ptbr.LinkHint=O instalador mostrou o segredo no final, na máquina que tem o mouse e o teclado. Ele também está no arquivo %APPDATA%\jaywalk\secret daquela máquina.
ptbr.LinkSecret=Segredo:
ptbr.LinkAddress=Endereço do servidor (deixe vazio para encontrar pela rede):
ptbr.SecretMissing=Digite o segredo do servidor.
ptbr.AddressInvalid=O endereço só pode ser um nome ou um IP, com ou sem porta.
ptbr.SecretFileMissing=O arquivo do segredo não foi encontrado: %1
ptbr.ShowTitle=Segredo das suas máquinas
ptbr.ShowText=Copie este segredo. O instalador pede por ele nas outras máquinas.
ptbr.ShowHint=Trate como uma senha: quem tem o segredo e está na sua rede pode digitar nas suas máquinas.%n%nEle fica neste arquivo, se você precisar de novo:
ptbr.ShowCopy=&Copiar
ptbr.ShowCopied=Copiado
ptbr.TaskStart=Iniciar com o Windows
ptbr.TaskDesktop=Criar um atalho na área de trabalho
ptbr.TaskFirewall=Permitir no Firewall do Windows, só pela rede local (pede um administrador)
ptbr.FirewallFailed=O firewall não foi alterado. Se o Windows perguntar quando o Jaywalk abrir, permita o acesso.
ptbr.SecretFailed=Não foi possível criar o segredo. Depois da instalação, execute "jaywalk keygen".
ptbr.SettingsFailed=Não foi possível gravar as configurações em %1
ptbr.ServiceInstalled=O serviço do Jaywalk está instalado e mantém o programa em uso. Execute "jaywalk service remove" e abra o instalador de novo.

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
  EditCopy = $0301;

var
  RolePage: TInputOptionWizardPage;
  LinkPage: TInputQueryWizardPage;
  ShowPage: TWizardPage;
  SecretEdit: TNewEdit;
  CopyButton: TNewButton;
  HadSettings, HadSecret, SecretCreated, WasOpen: Boolean;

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
  Result := Exec(ExpandConstant('{sys}\netsh.exe'), 'advfirewall firewall show rule name="jaywalk"', '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0);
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

procedure CopySecret(Sender: TObject);
begin
  SecretEdit.SelectAll;
  SendMessage(SecretEdit.Handle, EditCopy, 0, 0);
  CopyButton.Caption := CustomMessage('ShowCopied');
end;

procedure CreateShowPage;
var
  Hint: TNewStaticText;
  Path: TNewEdit;
begin
  ShowPage := CreateCustomPage(wpInfoAfter, CustomMessage('ShowTitle'), CustomMessage('ShowText'));

  CopyButton := TNewButton.Create(ShowPage);
  CopyButton.Parent := ShowPage.Surface;
  CopyButton.Caption := CustomMessage('ShowCopy');
  CopyButton.Width := ScaleX(90);
  CopyButton.Height := WizardForm.NextButton.Height;
  CopyButton.Left := ShowPage.SurfaceWidth - CopyButton.Width;
  CopyButton.OnClick := @CopySecret;

  SecretEdit := TNewEdit.Create(ShowPage);
  SecretEdit.Parent := ShowPage.Surface;
  SecretEdit.ReadOnly := True;
  SecretEdit.Width := CopyButton.Left - ScaleX(8);
  SecretEdit.Top := (CopyButton.Height - SecretEdit.Height) div 2;

  Hint := TNewStaticText.Create(ShowPage);
  Hint.Parent := ShowPage.Surface;
  Hint.AutoSize := False;
  Hint.WordWrap := True;
  Hint.Caption := CustomMessage('ShowHint');
  Hint.Top := CopyButton.Height + ScaleY(16);
  Hint.Width := ShowPage.SurfaceWidth;
  Hint.AdjustHeight;

  Path := TNewEdit.Create(ShowPage);
  Path.Parent := ShowPage.Surface;
  Path.ReadOnly := True;
  Path.Text := SecretFile;
  Path.Top := Hint.Top + Hint.Height + ScaleY(8);
  Path.Width := ShowPage.SurfaceWidth;
end;

function InitializeSetup: Boolean;
begin
  HadSettings := FileExists(SettingsFile) or FileExists(ExpandConstant('{userappdata}\flit\flit.yaml'));
  HadSecret := FileExists(SecretFile) or FileExists(ExpandConstant('{userappdata}\flit\secret'));
  Result := True;
end;

procedure InitializeWizard;
var
  Given: AnsiString;
begin
  RolePage := CreateInputOptionPage(wpLicense, CustomMessage('RoleTitle'), CustomMessage('RoleText'), CustomMessage('RoleHint'), True, False);
  RolePage.Add(CustomMessage('RoleServer'));
  RolePage.Add(CustomMessage('RoleClient'));
  RolePage.SelectedValueIndex := 0;
  if CompareText(ExpandConstant('{param:ROLE}'), 'client') = 0 then RolePage.SelectedValueIndex := 1;

  LinkPage := CreateInputQueryPage(RolePage.ID, CustomMessage('LinkTitle'), CustomMessage('LinkText'), CustomMessage('LinkHint'));
  LinkPage.Add(CustomMessage('LinkSecret'), False);
  LinkPage.Add(CustomMessage('LinkAddress'), False);
  if LoadStringFromFile(ExpandConstant('{param:SECRETFILE}'), Given) then LinkPage.Values[0] := Trim(String(Given));
  LinkPage.Values[1] := ExpandConstant('{param:CONNECT}');

  CreateShowPage;
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := False;
  if PageID = RolePage.ID then Result := HadSettings and HadSecret;
  if PageID = LinkPage.ID then Result := (HadSettings and HadSecret) or not IsClient;
  if PageID = ShowPage.ID then Result := not SecretCreated;
end;

function IsAddress(Value: String): Boolean;
var
  I: Integer;
begin
  Result := True;
  for I := 1 to Length(Value) do
    if Pos(Lowercase(Value[I]), 'abcdefghijklmnopqrstuvwxyz0123456789.-_:[]') = 0 then Result := False;
end;

function NextButtonClick(CurPageID: Integer): Boolean;
var
  Problem: String;
begin
  if CurPageID = LinkPage.ID then begin
    if (Trim(LinkPage.Values[0]) = '') and not HadSecret then Problem := CustomMessage('SecretMissing');
    if not IsAddress(Trim(LinkPage.Values[1])) then Problem := CustomMessage('AddressInvalid');
    if Problem <> '' then SuppressibleMsgBox(Problem, mbError, MB_OK, IDOK);
  end;
  Result := Problem = '';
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
    Address := Trim(LinkPage.Values[1]);
    if Address = '' then Address := 'auto';
    Body := 'client:' + #10 + '  connect: "' + Address + '"' + #10 + '  reconnect: 2s' + #10;
  end else
    Body := 'server:' + #10 + '  listen: 0.0.0.0:24801' + #10;
  Body := '# Written by the Jaywalk installer. Editing it by hand still works.' + #10#10 + Body;
  if not SaveStringToFile(SettingsFile, AnsiString(Body), False) then
    SuppressibleMsgBox(FmtMessage(CustomMessage('SettingsFailed'), [SettingsFile]), mbError, MB_OK, IDOK);
end;

procedure WriteSecret;
var
  Secret: AnsiString;
  Code: Integer;
begin
  if IsClient then begin
    if not SaveStringToFile(SecretFile, AnsiString(Trim(LinkPage.Values[0])) + #10, False) then
      SuppressibleMsgBox(FmtMessage(CustomMessage('SettingsFailed'), [SecretFile]), mbError, MB_OK, IDOK);
    Exit;
  end;
  SecretCreated := Exec(ExpandConstant('{app}\jaywalk.exe'), 'keygen -o "' + SecretFile + '"', '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0)
    and LoadStringFromFile(SecretFile, Secret);
  if SecretCreated then
    SecretEdit.Text := Trim(String(Secret))
  else
    SuppressibleMsgBox(CustomMessage('SecretFailed'), mbError, MB_OK, IDOK);
end;

procedure AllowInFirewall;
var
  Commands: String;
begin
  { Deleting first also removes the block that Windows writes when its own question is refused. }
  Commands := 'netsh advfirewall firewall delete rule name="flit" & netsh advfirewall firewall delete rule name="flit mdns"'
    + ' & netsh advfirewall firewall delete rule name="jaywalk"'
    + ' & netsh advfirewall firewall add rule name="jaywalk" dir=in action=allow enable=yes profile=any remoteip=localsubnet program="' + ExpandConstant('{app}\jaywalk.exe') + '"';
  if not RunAsAdministrator(Commands) then
    SuppressibleMsgBox(CustomMessage('FirewallFailed'), mbInformation, MB_OK, IDOK);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep <> ssPostInstall then Exit;
  ForceDirectories(ExtractFileDir(SettingsFile));
  if not HadSettings then WriteSettings;
  if not HadSecret then WriteSecret;
  if WizardIsTaskSelected('firewall') then AllowInFirewall;
end;

{ Settings in %APPDATA%\jaywalk are kept: they hold the secret. }
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Commands: String;
begin
  if CurUninstallStep <> usUninstall then Exit;
  QuitApp;
  if HasService then
    Commands := 'sc stop jaywalk & taskkill /f /im jaywalk.exe & sc delete jaywalk & ';
  if HasFirewallRule or (Commands <> '') then
    RunAsAdministrator(Commands + 'netsh advfirewall firewall delete rule name="jaywalk"');
end;
