[Setup]
AppId=HughOzean.AP-Lite
AppName=AP Lite
AppVersion={#AppVersion}
VersionInfoVersion={#AppVersion}.0
AppPublisher=HughOzean
AppPublisherURL=https://hughozean.github.io/AP-Lite/
DefaultDirName={localappdata}\Programs\AP Lite
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
DisableProgramGroupPage=yes
UninstallDisplayIcon={app}\APLite.exe
OutputBaseFilename=AP-Lite-Windows-x64-Setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes
RestartApplications=no
ChangesAssociations=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
; From jrsoftware/issrc tag is-6_7_1, Files/Languages/Unofficial.
Name: "chinesesimplified"; MessagesFile: "ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "{#Payload}\APLite.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Payload}\bin\ffmpeg.exe"; DestDir: "{app}\bin"; Flags: ignoreversion
Source: "{#Payload}\Licenses\*"; DestDir: "{app}\Licenses"; Flags: ignoreversion recursesubdirs

[Icons]
Name: "{userprograms}\AP Lite"; Filename: "{app}\APLite.exe"; WorkingDir: "{app}"
Name: "{userdesktop}\AP Lite"; Filename: "{app}\APLite.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\APLite.exe"; Description: "{cm:LaunchProgram,AP Lite}"; Flags: nowait postinstall skipifsilent

[Code]
const
  Classes = 'Software\Classes\';
  Verbs = 'Software\Classes\SystemFileAssociations';
  Capabilities = 'Software\APLite\Capabilities';

function HasValue(Key, Name, Expected: String): Boolean;
var
  Value: String;
begin
  Result := RegQueryStringValue(HKCU, Key, Name, Value) and (CompareText(Value, Expected) = 0);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Command, QuotedExe, ProgId, Extension, Verb: String;
  Names: TArrayOfString;
  I: Integer;
begin
  if CurUninstallStep <> usUninstall then Exit;
  QuotedExe := '"' + ExpandConstant('{app}\APLite.exe') + '"';
  Command := QuotedExe + ' "%1"';

  { AP Lite registers these on demand from Settings. A portable copy might now own them. }
  if RegGetSubkeyNames(HKCU, 'Software\Classes', Names) then
    for I := 0 to GetArrayLength(Names) - 1 do begin
      ProgId := Names[I];
      if (CompareText(Copy(ProgId, 1, 7), 'APLite.') = 0) and
          HasValue(Classes + ProgId + '\shell\open\command', '', Command) then begin
        Extension := Copy(ProgId, 7, Length(ProgId));
        RegDeleteValue(HKCU, Classes + Extension + '\OpenWithProgids', ProgId);
        RegDeleteKeyIncludingSubkeys(HKCU, Classes + ProgId);
      end;
    end;

  if RegGetSubkeyNames(HKCU, Verbs, Names) then
    for I := 0 to GetArrayLength(Names) - 1 do begin
      Verb := Verbs + '\' + Names[I] + '\shell\APLite.Play';
      if HasValue(Verb + '\command', '', Command) then
        RegDeleteKeyIncludingSubkeys(HKCU, Verb);
    end;

  if HasValue(Capabilities, 'ApplicationIcon', QuotedExe + ',0') then begin
    if HasValue('Software\RegisteredApplications', 'AP Lite', Capabilities) then
      RegDeleteValue(HKCU, 'Software\RegisteredApplications', 'AP Lite');
    RegDeleteKeyIncludingSubkeys(HKCU, Capabilities);
    RegDeleteKeyIfEmpty(HKCU, 'Software\APLite');
  end;
end;
