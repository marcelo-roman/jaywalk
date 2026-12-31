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
en.RoleText=Select the role of this machine.
en.RoleHint=Install Jaywalk on all machines. Then open it on the server and click Add machine.
en.RoleServer=Server: shares its mouse and keyboard
en.RoleClient=Client: controlled by the server
en.SecretFileMissing=Secret file not found: %1
en.TaskStart=Start with Windows
en.TaskDesktop=Create a desktop shortcut
en.TaskFirewall=Allow in Windows Firewall, local network only (requires administrator)
en.TaskAdministrator=Control administrator windows (requires administrator)
en.AdministratorFailed=Jaywalk will not control administrator windows. To enable it, run the installer again.
en.FirewallFailed=The firewall rule was not created. When Windows requests access for Jaywalk, allow it.
en.SecretFailed=Could not create the secret. After the installation, run "jaywalk keygen".
en.SettingsFailed=Could not save the settings to %1
en.ServiceInstalled=The Jaywalk service of an earlier version is running. Run "jaywalk service remove" and start the installer again.
en.PrivacyTitle=Privacy
en.PrivacyDescription=Anonymous usage statistics
en.PrivacyShare=&Share anonymous usage statistics
en.PrivacyRefuse=Do &not share
ptbr.RoleTitle=Esta máquina
ptbr.RoleText=Selecione a função desta máquina.
ptbr.RoleHint=Instale o Jaywalk em todas as máquinas. Depois, abra-o no servidor e clique em Adicionar máquina.
ptbr.RoleServer=Servidor: compartilha o mouse e o teclado
ptbr.RoleClient=Cliente: controlada pelo servidor
ptbr.SecretFileMissing=Arquivo do segredo não encontrado: %1
ptbr.TaskStart=Iniciar com o Windows
ptbr.TaskDesktop=Criar atalho na área de trabalho
ptbr.TaskFirewall=Permitir no Firewall do Windows, somente na rede local (requer administrador)
ptbr.TaskAdministrator=Controlar janelas de administrador (requer administrador)
ptbr.AdministratorFailed=O Jaywalk não vai controlar janelas de administrador. Para ativar, execute o instalador de novo.
ptbr.FirewallFailed=A regra do firewall não foi criada. Quando o Windows solicitar acesso para o Jaywalk, permita.
ptbr.SecretFailed=Não foi possível criar o segredo. Depois da instalação, execute "jaywalk keygen".
ptbr.SettingsFailed=Não foi possível gravar as configurações em %1
ptbr.ServiceInstalled=O serviço de uma versão anterior do Jaywalk está em execução. Execute "jaywalk service remove" e abra o instalador de novo.
ptbr.PrivacyTitle=Privacidade
ptbr.PrivacyDescription=Estatísticas anônimas de uso
ptbr.PrivacyShare=&Compartilhar estatísticas anônimas de uso
ptbr.PrivacyRefuse=&Não compartilhar
es.RoleTitle=Este equipo
es.RoleText=Selecciona la función de este equipo.
es.RoleHint=Instala Jaywalk en todos los equipos. Después, ábrelo en el servidor y haz clic en Añadir equipo.
es.RoleServer=Servidor: comparte el ratón y el teclado
es.RoleClient=Cliente: controlado por el servidor
es.SecretFileMissing=Archivo del secreto no encontrado: %1
es.TaskStart=Iniciar con Windows
es.TaskDesktop=Crear un acceso directo en el escritorio
es.TaskFirewall=Permitir en el Firewall de Windows, solo en la red local (requiere administrador)
es.TaskAdministrator=Controlar ventanas de administrador (requiere administrador)
es.AdministratorFailed=Jaywalk no controlará las ventanas de administrador. Para activarlo, ejecuta el instalador de nuevo.
es.FirewallFailed=No se creó la regla del firewall. Cuando Windows solicite acceso para Jaywalk, permítelo.
es.SecretFailed=No se pudo crear el secreto. Después de la instalación, ejecuta "jaywalk keygen".
es.SettingsFailed=No se pudo guardar la configuración en %1
es.ServiceInstalled=El servicio de una versión anterior de Jaywalk está en ejecución. Ejecuta "jaywalk service remove" y abre el instalador de nuevo.
es.PrivacyTitle=Privacidad
es.PrivacyDescription=Estadísticas anónimas de uso
es.PrivacyShare=&Compartir estadísticas anónimas de uso
es.PrivacyRefuse=&No compartir

[Tasks]
Name: "autostart"; Description: "{cm:TaskStart}"
Name: "firewall"; Description: "{cm:TaskFirewall}"; Check: not HasFirewallRule
#ifdef SignedUninstallerDir
; Only a signed helper can control them without asking at each start. An update in silence does not add it, because nobody may be there to answer Windows.
Name: "administrator"; Description: "{cm:TaskAdministrator}"; Check: OffersHelper
#endif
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

function HelperFolder: String;
begin
  Result := ExpandConstant('{commonpf}\Jaywalk');
end;

function HasHelper: Boolean;
begin
  Result := FileExists(HelperFolder + '\jaywalk-input.exe');
end;

function OffersHelper: Boolean;
begin
  Result := not WizardSilent or (ExpandConstant('{param:ADMINISTRATOR|0}') = '1');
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

{ The program stays in the folder of the user, so it updates in silence. Windows gives uiAccess only to a helper that an administrator put in Program Files. }
procedure InstallHelper;
begin
  if not RunAsAdministrator('(if not exist "' + HelperFolder + '" mkdir "' + HelperFolder + '") & copy /y "' + ExpandConstant('{app}\jaywalk-input.exe') + '" "' + HelperFolder + '\jaywalk-input.exe"') then
    SuppressibleMsgBox(CustomMessage('AdministratorFailed'), mbInformation, MB_OK, IDOK);
end;

function RemoveHelper: String;
begin
  if HasHelper then
    Result := ' & del /f "' + HelperFolder + '\jaywalk-input.exe" & rmdir "' + HelperFolder + '"';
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
#ifdef SignedUninstallerDir
  if WizardIsTaskSelected('administrator') then InstallHelper;
#endif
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
  if HasFirewallRule or HasHelper or (Commands <> '') then
    RunAsAdministrator(Commands + ForgetInFirewall + RemoveHelper);
end;
