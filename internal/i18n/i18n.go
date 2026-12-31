package i18n

import (
	"strings"
	"sync/atomic"
)

type Words struct {
	AllFiles, ReceivedOnes, SentOnes, InExplorer, ClearFiles, NoFiles, NoFilesHint, ReceivedFrom, SentTo, FileGone, Today, Yesterday, DayFormat, OpensInExplorer string
	InviteDetail, Contribute, ContributeDetail                                                                                                                   string
	Tutorial, Diagnosis, CheckIt, CheckAgain, CopyReport                                                                                                         string
	CopiedReport, CheckingNow, AllGood, OneToCheck, ManyToCheck                                                                                                  string
	CheckHint, CheckStopped, CheckNoNetwork, CheckNetwork, Firewall                                                                                              string
	CheckFirewall, CheckNoRule, CheckBlocked, CheckNotAdded, CheckConnected                                                                                      string
	CheckOffline, CheckVersion, CheckOnline, CheckAlone, CheckOthers                                                                                             string
	CheckHeld, CheckAdministrator, CheckNoAdministrator, OnTheNetwork, NobodyElse                                                                                string
	OfferTitle, OfferDetail, OfferHint, NotNow, Permissions                                                                                                      string
	FirewallDetail, Notifications, Notify, NotifyDetail, YourData                                                                                                string
	ReportDetail, StaysHere, Documents, PrivacyPolicy, Terms                                                                                                     string
	TermsDetail, TermsPage, LikeIt, LikeItDetail, StarIt                                                                                                         string
	RateIt                                                                                                                                                       string

	SeeTour, Next, Skip, Later                          string
	Done, StepOf, TourHello, TourCross                  string
	TourAdd, TourArrange, TourShare, TourKeys           string
	TourAdministrator, TourRole, HasThem, HasThemDetail string
	HasNot, HasNotDetail, QuickClipboard, QuickLock     string
	QuickAdministrator, MoreActions, CopyInstall        string
	CopiedInstall                                       string

	Screens, Connection, Settings, About string

	Open, Quit, Pause, Resume, Paused     string
	PausedByKey, ResumedByKey             string
	InstallVersion, NewVersion, UpdatedTo string

	Starting, Searching, Waiting, NotRunning string
	LinkedTo, LinkedToSome                   string
	OneMachine, ManyMachines                 string

	ClientHint, AloneHint, NoServerYet         string
	DropHint, PausedHint                       string
	HintDrag, HintRight, HintDouble, HintClick string
	HintFiles                                  string
	ThisMachine, Online, Offline, PointerHere  string
	Remove, RemoveName, SetUp                  string
	SendFiles, TakeMouse, BringMouse, DropHere string
	Sending, Receiving, AndMore, Cancel        string
	Sent, Received, TransferFailed             string
	FilesFrom, TooBigToPaste                   string
	OtherServer, OtherServerDetail             string
	CannotSave, VersionOf                      string

	AddMachine, Add, AddHint, NotListed                   string
	ControlsOthers, CallingIt, CompareCode, WaitingAccept string
	ItAccepted, SameCode, WantsThis, AcceptHint           string
	AskedFrom                                             string
	StopsControlling, Accept, Refuse, NowConfirm          string
	WasAdded, JoinedIt, ItRefused, ItCancelled            string
	PairGone, PairLate, PairTaken, PairFailed             string
	Back, Close, RemoveTitle, RemoveDetail                string
	Removed, ToBeAdded, ToBeAddedSteps                    string

	RoleServer, RoleServerDetail      string
	RoleClient, RoleClientDetail      string
	Address, AddressDetail, NoAddress string
	Advertise, AdvertiseDetail        string
	Secret, SecretDetail              string
	SecretField, SecretFieldDetail    string
	SecretSaved, Save                 string
	SecretShort                       string
	AutoFind, AutoFindDetail          string
	LookingNow, ByNetwork, ByDNS      string
	Use, InUse                        string
	Manual, ManualDetail, Connect     string
	AddressInvalid                    string

	ProblemNobody, ProblemNobodySteps           string
	ProblemSeveral, ProblemSeveralSteps         string
	ProblemUnreachable, ProblemUnreachableSteps string
	ProblemSecret, ProblemSecretSteps           string
	ProblemVersion, ProblemVersionSteps         string
	ProblemName, ProblemNameSteps               string
	ProblemRemoved, ProblemRemovedSteps         string
	Retrying                                    string

	General, Sharing, MouseAndKeyboard, Files      string
	StartWithSystem, StartDetail                   string
	Language, LanguageDetail, Automatic            string
	Clipboard, ClipboardDetail                     string
	TakeFiles, TakeFilesDetail                     string
	FilesFolder, Change                            string
	SameCharacters, SameCharactersDetail           string
	EdgeDelay, EdgeDelayDetail, NoDelay            string
	GuardCorners, GuardCornersDetail               string
	BringBack, BringBackDetail                     string
	PauseKey, PauseKeyDetail                       string
	LockKey, LockKeyDetail                         string
	PressKeys, NoKey, KeyNeedsModifier             string
	Folder, FolderDetail, OpenIt                   string
	Copy, Copied, CannotCopy, CannotChange         string
	On, Off                                        string
	Tagline, SourceCode, ReportProblem, License    string
	Updates, HowToUpdate, UpdatesDetail            string
	UpdateAuto, UpdateNotify, UpdateOff            string
	CheckNow, Checking, UpToDate, Unpublished      string
	NeverChecked, VersionFound, DownloadingIt      string
	ReadyToInstall, InstallingIt, UpdateFailed     string
	InstallNow, SeeVersion, PortableUpdate, Links  string
	FromTheStore, FromTheStoreDetail, StartRefused string

	Statistics, StatisticsDetail, StatisticsQuestion string
	StatisticsYes, StatisticsNo, StatisticsMore      string
	Privacy, PrivacyDetail, PrivacyPage              string

	HasInput, ScreenOff, UseItsInput, SwitchedOffHint    string
	Move, ToLeft, ToRight, ToTop, ToBottom               string
	SwitchOff, SwitchOn, Rename, Properties              string
	Shortcuts, RemoteDesktop, SharedFolders, Terminal    string
	WakeUp, LockIt, LockAll, GoTo                        string
	ControlAdministrator, AdministratorBlocks            string
	AdministratorAllowed, AdministratorFailed            string
	CannotOpen, NoAddressOf, WakeSent, NoHardwareOf      string
	WantsToLead, LeadDetail, Allow                       string
	PassingTo, PassingDetail, AskingFor, AllowThere      string
	NowLeads, NowLeadsHere, LeadRefused, LeadFailed      string
	NameOnDesk, NameOnDeskDetail                         string
	PointerSpeed, WheelSpeed, ReverseWheel               string
	Typing, TypingDetail, SameKeys, KeyboardThere        string
	SwapKeys, SwapKeysDetail, JumpKey, JumpKeyDetail     string
	Remap, RemapDetail, RemapUnknown, RemapInvalid       string
	AddressOf, AddressOfDetail, Saved                    string
	Crossing, KeysSection                                string
	KeyboardLayout, KeyboardLayoutDetail                 string
	DoubleTap, DoubleTapDetail, WithCtrl, WithCtrlDetail string
	LockTogether, LockTogetherDetail                     string
	Mouse, Keyboard, NoSwap, Decimal                     string
}

var english = Words{
	AllFiles:        "All",
	ReceivedOnes:    "Received",
	SentOnes:        "Sent",
	InExplorer:      "Show in Explorer",
	ClearFiles:      "Clear the list. The files are not deleted.",
	NoFiles:         "No files yet",
	NoFilesHint:     "Drop files on a machine, on the main page, to send them.",
	ReceivedFrom:    "From %s",
	SentTo:          "To %s",
	FileGone:        "Moved or deleted",
	Today:           "Today",
	Yesterday:       "Yesterday",
	DayFormat:       "Jan 2, 2006",
	OpensInExplorer: "Programs open from Explorer\nCheck the file before you open it.",
	InviteDetail:    "Can you rate it? It takes a few seconds.", Contribute: "Contribute", ContributeDetail: "Ideas, translations and code are welcome. The code is open.",
	Tutorial:             "Tutorial",
	Diagnosis:            "Diagnostics",
	CheckIt:              "Check",
	CheckAgain:           "Check again",
	CopyReport:           "Copy report",
	CopiedReport:         "Report copied\nIt has no names, addresses or typed text.",
	CheckingNow:          "Checking",
	AllGood:              "Everything is working",
	OneToCheck:           "1 item needs attention",
	ManyToCheck:          "%d items need attention",
	CheckHint:            "Network, firewall, machines and permissions.",
	CheckStopped:         "Jaywalk is stopped\nOpen Connection and check the settings.",
	CheckNoNetwork:       "This machine is not on a network\nConnect it to the Wi-Fi or to the cable of the other machines.",
	CheckNetwork:         "This machine is on the network\nAddress: %s",
	Firewall:             "Windows Firewall",
	CheckFirewall:        "The firewall allows Jaywalk\nOther machines of the network can connect.",
	CheckNoRule:          "The firewall may block Jaywalk\nWindows asks for an administrator to allow it on the local network.",
	CheckBlocked:         "The firewall blocks Jaywalk\nWindows asks for an administrator to allow it on the local network.",
	CheckNotAdded:        "On the server, click Add machine and select %s.",
	CheckConnected:       "The connection is working.",
	CheckOffline:         "%s is disconnected\nTurn it on, open Jaywalk on it and check that it is on the same network.",
	CheckVersion:         "%s has another version\nIt has %s and this machine has %s. Update the older one.",
	CheckOnline:          "%s is connected\n%s, %d ms",
	CheckAlone:           "No machine was added\nOpen Jaywalk on the other machine and add it here.",
	CheckOthers:          "There is another server on the network\n%s. Keep only one, or select the server on each client.",
	CheckHeld:            "Another program holds the pointer\nA game or a similar program keeps the pointer in one area. Close it if the pointer does not cross.",
	CheckAdministrator:   "Administrator windows are allowed\nUntil you quit Jaywalk.",
	CheckNoAdministrator: "Administrator windows are not allowed\nThe mouse and keyboard stop in the windows of programs that run as administrator.",
	OnTheNetwork:         "Machines on the network",
	NobodyElse:           "No other machine found",
	OfferTitle:           "Control administrator windows too?",
	OfferDetail:          "Some programs, such as installers and the Task Manager, run as administrator. Windows blocks Jaywalk in their windows until you allow it.",
	OfferHint:            "Windows asks for confirmation on this machine, each time Jaywalk opens. Answer with its own mouse and keyboard.",
	NotNow:               "Not now",
	Permissions:          "Permissions",
	FirewallDetail:       "Lets the other machines of the local network connect.",
	Notifications:        "Notifications",
	Notify:               "Show notifications",
	NotifyDetail:         "Files, pauses and new versions. Requests that need your answer always appear.",
	YourData:             "Your data",
	ReportDetail:         "Opens a page on GitHub with the diagnosis, without names or addresses. You read it before sending.",
	StaysHere:            "Settings, keys and log stay on this machine.",
	Documents:            "Documents",
	PrivacyPolicy:        "Privacy policy",
	Terms:                "Terms of use",
	TermsDetail:          "What you can do and what the author does not guarantee.",
	TermsPage:            "terms.md",
	LikeIt:               "Do you like Jaywalk?",
	LikeItDetail:         "It is free. A star helps other people find it.",
	StarIt:               "Star on GitHub",
	RateIt:               "Rate in the Store",

	SeeTour:            "How it works",
	Next:               "Next",
	Skip:               "Skip",
	Later:              "Later",
	Done:               "Done",
	StepOf:             "Step %d of %d",
	TourHello:          "Hello!",
	TourCross:          "One mouse and keyboard for all\nMove the pointer to the edge of the screen. It goes to the next machine, and the keyboard goes with it.",
	TourAdd:            "Connect your machines\nOpen Jaywalk on each machine. On the server, click Add machine and check that the code is the same on both screens.",
	TourArrange:        "Put each screen in its place\nDrag the screens to match your desk. The pointer crosses where two screens touch.",
	TourShare:          "Copy on one, paste on another\nThe clipboard is shared between Windows machines. To send files, drop them on a screen in this window.",
	TourKeys:           "Bring the mouse back at any time\nPress %s on the keyboard of the server. To pause or resume sharing, press %s.",
	TourAdministrator:  "Programs that run as administrator\nWindows blocks Jaywalk in their windows. When you open one, click the notification of Jaywalk to allow it.",
	TourRole:           "Does this machine have the mouse and keyboard?\nTo change it later, open Connection.",
	HasThem:            "Yes, this one",
	HasThemDetail:      "Server: controls the other machines",
	HasNot:             "No, another one",
	HasNotDetail:       "Client: controlled by the server",
	QuickClipboard:     "Clipboard",
	QuickLock:          "Lock all",
	QuickAdministrator: "Administrator windows",
	MoreActions:        "More actions",
	CopyInstall:        "Copy install command",
	CopiedInstall:      "Install command copied\nPaste it in PowerShell on the other Windows machine.",

	Screens: "Screens", Connection: "Connection", Settings: "Settings", About: "About",

	Open: "Open Jaywalk", Quit: "Quit Jaywalk", Pause: "Pause", Resume: "Resume", Paused: "Paused",
	PausedByKey: "Paused. The mouse stays on this machine.", ResumedByKey: "Sharing resumed.",
	InstallVersion: "Install version %s", NewVersion: "Version %s is available", UpdatedTo: "Updated to version %s",

	Starting: "Starting", Searching: "Looking for the server", Waiting: "Waiting for clients", NotRunning: "Stopped",
	LinkedTo: "Connected to %s", LinkedToSome: "Connected",
	OneMachine: "1 machine connected", ManyMachines: "%d machines connected",

	ClientHint:  "The screen positions are set on the server.",
	AloneHint:   "Open Jaywalk on the other machine, on the same network, and click Add machine.",
	NoServerYet: "The screens are shown after this machine connects to the server.",
	PausedHint:  "The mouse, keyboard and clipboard are not shared.",
	DropHint:    "Drop the files on a connected screen.",
	HintDrag:    "Drag: position",
	HintRight:   "Right-click: options",
	HintDouble:  "Double-click: properties",
	HintClick:   "Click: details",
	HintFiles:   "Drop files: send",
	ThisMachine: "This machine", Online: "Connected", Offline: "Disconnected", PointerHere: "Mouse here",
	Remove: "Delete", RemoveName: "Delete %s", SetUp: "Set up connection",
	SendFiles: "Send files", TakeMouse: "Send the mouse", BringMouse: "Bring the mouse back", DropHere: "Drop to send to %s",
	Sending: "Sending %s to %s", Receiving: "Receiving %s from %s", AndMore: "%s and %d more", Cancel: "Cancel",
	Sent: "Sent to %s: %s", Received: "Received from %s: %s", TransferFailed: "The files were not sent\nCheck that the other machine is connected and has free space. Details: %s",
	FilesFrom: "Files from %s", TooBigToPaste: "Files above the clipboard limit\nDrop them on a screen in the Jaywalk window.",
	OtherServer: "Another server on the network: %s", OtherServerDetail: "With more than one server, clients do not connect automatically. Keep only one, or select the server on each client.", CannotSave: "Could not save the settings\nCheck that jaywalk.yaml is valid and not read-only. Details: %s", VersionOf: "version %s",

	AddMachine:       "Add machine",
	Add:              "Add",
	AddHint:          "Open Jaywalk on the other machine, on the same network.",
	NotListed:        "Machine not listed? On it, open Connection and type this address: %s",
	ControlsOthers:   "server",
	CallingIt:        "Connecting to %s",
	CompareCode:      "If %s shows this code, click Accept there.",
	WaitingAccept:    "Waiting for confirmation",
	ItAccepted:       "%s accepted",
	SameCode:         "Add the machine only if both codes are the same.",
	WantsThis:        "%s requests control of this machine",
	AcceptHint:       "Accept only if you made this request and %s shows the same code.",
	AskedFrom:        "Source address: %s",
	StopsControlling: "This machine will become a client.",
	Accept:           "Accept",
	Refuse:           "Refuse",
	NowConfirm:       "Confirm on %s.",
	WasAdded:         "%s was added. Drag its screen to its physical position.",
	JoinedIt:         "%s now controls this machine.",
	ItRefused:        "%s refused the request.\nWait one minute before a new request.",
	ItCancelled:      "%s cancelled.",
	PairGone:         "The connection to %s was lost.\nCheck the network and try again.",
	PairLate:         "%s did not respond in time.\nOpen Jaywalk on it and try again.",
	PairTaken:        "The name %s is already in use.\nChange the name of one of the machines.",
	PairFailed:       "Pairing failed.\nTry again. Details: %s",
	Back:             "Back",
	Close:            "Close",
	RemoveTitle:      "Delete %s?",
	RemoveDetail:     "The machine is removed and its access is revoked. To use it again, add it again.",
	Removed:          "%s was deleted.",
	ToBeAdded:        "Waiting to be added",
	ToBeAddedSteps:   "Open Jaywalk on the server.\nClick Add machine and select %s.\nCheck that the code is the same on both screens and accept.",

	RoleServer: "Server", RoleServerDetail: "Controls the other machines",
	RoleClient: "Client", RoleClientDetail: "Controlled by the server",
	Address: "Address of this machine", AddressDetail: "For clients that do not find the server automatically. You can also use the name %s.", NoAddress: "No network",
	Advertise: "Network discovery", AdvertiseDetail: "Clients find this machine automatically.",
	Secret: "Shared secret", SecretDetail: "For machines configured manually. Keep it private, like a password.",
	SecretField: "Server secret", SecretFieldDetail: "Only for manual configuration. Copy it from the Connection page of the server.",
	SecretSaved: "Secret saved", Save: "Save",
	SecretShort: "Secret too short\nUse at least %d characters.",
	AutoFind:    "Find the server automatically", AutoFindDetail: "Searches the local network and the DNS.",
	LookingNow: "Searching the network", ByNetwork: "Local network", ByDNS: "DNS",
	Use: "Use", InUse: "In use",
	Manual: "Server address", ManualDetail: "IP or host name. Examples: 192.168.0.10, desk.company.com.", Connect: "Connect",
	AddressInvalid: "Invalid address\nType an IP or a host name. The port is optional.",

	ProblemNobody:           "No server found",
	ProblemNobodySteps:      "Open Jaywalk on the server.\nConnect both machines to the same network.\nIf the server is on another network, type its address in Connection.",
	ProblemSeveral:          "More than one server found",
	ProblemSeveralSteps:     "Select the server of this machine.",
	ProblemUnreachable:      "The server does not respond",
	ProblemUnreachableSteps: "Check that the server is on and that Jaywalk is open.\nCheck the server address in Connection.\nAllow Jaywalk in the firewall of the server.",
	ProblemSecret:           "The server refused the secret",
	ProblemSecretSteps:      "On the server, open Settings, Connection, and copy the shared secret.\nOn this machine, paste it in Connection, Server secret.",
	ProblemVersion:          "Incompatible versions",
	ProblemVersionSteps:     "Install the latest version on this machine and on the server.",
	ProblemName:             "Machine name already in use",
	ProblemNameSteps:        "Open the settings folder and change the name in jaywalk.yaml.\nRestart Jaywalk.",
	ProblemRemoved:          "This machine is not registered on the server",
	ProblemRemovedSteps:     "On the server, click Add machine and select this machine.\nCheck that the code is the same on both screens and accept.",
	Retrying:                "Retrying automatically",

	General: "General", Sharing: "Clipboard and files", MouseAndKeyboard: "Mouse and keyboard", Files: "Files",
	StartWithSystem: "Start with Windows", StartDetail: "Opens in the notification area.",
	Language: "Language", LanguageDetail: "Window and menu.", Automatic: "Automatic",
	Clipboard: "Share the clipboard", ClipboardDetail: "Text, images and files up to 200 MB.",
	TakeFiles: "Receive files", TakeFilesDetail: "Accepts the files sent by the other machines.",
	FilesFolder: "Destination folder", Change: "Change",
	SameCharacters: "Same characters", SameCharactersDetail: "Types the characters of the server keyboard. Turn it off to send the key position.",
	EdgeDelay: "Edge delay", EdgeDelayDetail: "Time at the edge before the mouse changes screen.", NoDelay: "None",
	GuardCorners: "Block the corners", GuardCornersDetail: "The mouse does not change screen at the corners.",
	BringBack: "Return the mouse", BringBackDetail: "Moves the mouse to this machine.",
	PauseKey: "Pause and resume", PauseKeyDetail: "Stops and resumes sharing.",
	LockKey: "Lock the mouse to the screen", LockKeyDetail: "Prevents the change of screen until pressed again.",
	PressKeys: "Press the keys", NoKey: "None", KeyNeedsModifier: "Invalid shortcut\nUse Ctrl, Alt, Shift or Windows with another key, or a function key.",
	Folder: "Settings folder", FolderDetail: "Settings, secret and log", OpenIt: "Open",
	Copy: "Copy", Copied: "Copied", CannotCopy: "Could not copy\nAnother program is using the clipboard. Try again. Details: %s", CannotChange: "Could not change the setting\nDetails: %s",
	On: "On", Off: "Off",
	Tagline: "One mouse and keyboard for all your machines.", SourceCode: "Source code", ReportProblem: "Report a problem", License: "MIT license",
	Updates: "Updates", HowToUpdate: "How to update", UpdatesDetail: "Downloaded from GitHub and verified. Installed when the mouse is not on another screen.",
	UpdateAuto: "Automatic", UpdateNotify: "Notify", UpdateOff: "Off",
	CheckNow: "Check now", Checking: "Checking", UpToDate: "Jaywalk is up to date", Unpublished: "No version published",
	NeverChecked: "Not checked yet", VersionFound: "Version %s is available", DownloadingIt: "Downloading version %s",
	ReadyToInstall: "Version %s is ready to install", InstallingIt: "Installing version %s", UpdateFailed: "Update failed: %s",
	InstallNow: "Install now", SeeVersion: "View on GitHub", PortableUpdate: "Portable version: no automatic updates.", Links: "Links",
	FromTheStore: "Updated by the Microsoft Store", FromTheStoreDetail: "New versions are installed automatically.",
	StartRefused: "Disabled by Windows\nEnable Jaywalk in the list that opened.",

	Statistics: "Anonymous usage statistics", StatisticsDetail: "Includes pages, actions, problem types, versions, language, country and region. Does not include names, addresses, files or typed text.",
	StatisticsQuestion: "Share anonymous usage statistics?", StatisticsYes: "Share", StatisticsNo: "Do not share", StatisticsMore: "See what is sent",
	Privacy: "Privacy", PrivacyDetail: "Data sent and data not sent.", PrivacyPage: "privacy.md",
	HasInput: "Server", ScreenOff: "Disabled", UseItsInput: "Set as server",
	SwitchedOffHint: "%s is disabled and does not receive the mouse. To enable it, drag it next to another screen.",
	Move:            "Move", ToLeft: "Left", ToRight: "Right", ToTop: "Up", ToBottom: "Down",
	SwitchOff: "Disable", SwitchOn: "Enable", Rename: "Rename", Properties: "Properties",
	Shortcuts: "Shortcuts", RemoteDesktop: "Remote Desktop", SharedFolders: "Shared folders", Terminal: "Terminal (SSH)",
	WakeUp: "Wake on LAN", LockIt: "Lock", LockAll: "Lock all machines", GoTo: "Go to %s",
	ControlAdministrator: "Control administrator windows",
	AdministratorBlocks:  "%s is running as administrator, and Windows blocks Jaywalk in its window. Click here to allow it.",
	AdministratorAllowed: "Jaywalk controls administrator windows until you quit it.",
	AdministratorFailed:  "Jaywalk could not control administrator windows. Quit Jaywalk, open it again and try once more.",
	CannotOpen:           "Could not open\nDetails: %s", NoAddressOf: "Unknown address: %s\nSet it in Properties.",
	WakeSent: "Wake on LAN signal sent to %s.", NoHardwareOf: "Unknown MAC address: %s\nThe machine must connect once.",
	WantsToLead: "%s requests to be the server", LeadDetail: "The mouse and keyboard of %s will control all machines.", Allow: "Allow",
	PassingTo: "Setting %s as server", PassingDetail: "The other machines reconnect automatically.",
	AskingFor: "Waiting for %s", AllowThere: "Click Allow on %s.",
	NowLeads: "%s is now the server.", NowLeadsHere: "This machine is now the server.",
	LeadRefused: "%s refused the request.", LeadFailed: "The server was not changed\n%s did not respond. Check that it is connected and try again.",
	NameOnDesk: "Display name", NameOnDeskDetail: "Machine name: %s.",
	PointerSpeed: "Mouse speed", WheelSpeed: "Scroll speed", ReverseWheel: "Reverse scrolling",
	Typing: "Input mode", TypingDetail: "Same characters: types the characters of your keyboard. Same keys: sends the key position, for games.",
	SameKeys: "Same keys", KeyboardThere: "Layout of the machine: %s",
	SwapKeys: "Swap modifier keys", SwapKeysDetail: "Cmd is the Windows key. For a Mac, use Ctrl ↔ Cmd: Ctrl+C copies.",
	Remap: "Key mapping", RemapDetail: "Example: capslock = escape, f9 = printscreen",
	RemapUnknown: "Unknown key: %s\nUse the key names of the documentation.", RemapInvalid: "Invalid key mapping\nExample: capslock = escape.",
	JumpKey: "Shortcut to this machine", JumpKeyDetail: "Moves the mouse to this machine.",
	AddressOf: "Address", AddressOfDetail: "For Remote Desktop, shared folders and SSH. Default: address of the last connection.", Saved: "Saved",
	Crossing: "Change of screen", KeysSection: "Keyboard and shortcuts",
	KeyboardLayout: "Keyboard layout", KeyboardLayoutDetail: "Layout of the keyboard of this machine. Automatic: layout of the active window.",
	DoubleTap: "Require two touches at the edge", DoubleTapDetail: "The mouse changes screen on the second touch.",
	WithCtrl: "Require Ctrl", WithCtrlDetail: "The mouse changes screen only with Ctrl pressed.",
	LockTogether: "Lock all machines together", LockTogetherDetail: "When this machine is locked, the others are also locked.",
	Mouse: "Mouse", Keyboard: "Keyboard", NoSwap: "None", Decimal: ".",
}

var portuguese = Words{
	AllFiles:        "Todos",
	ReceivedOnes:    "Recebidos",
	SentOnes:        "Enviados",
	InExplorer:      "Ver no Explorer",
	ClearFiles:      "Limpar a lista. Os arquivos não são excluídos.",
	NoFiles:         "Nenhum arquivo ainda",
	NoFilesHint:     "Solte arquivos em uma máquina, na tela principal, para enviar.",
	ReceivedFrom:    "De %s",
	SentTo:          "Para %s",
	FileGone:        "Movido ou excluído",
	Today:           "Hoje",
	Yesterday:       "Ontem",
	DayFormat:       "02/01/2006",
	OpensInExplorer: "Programas são abertos pelo Explorer\nConfira o arquivo antes de abrir.",
	InviteDetail:    "Pode avaliar? Leva só alguns segundos.", Contribute: "Contribuir", ContributeDetail: "Ideias, traduções e código são bem-vindos. O código é aberto.",
	Tutorial:             "Tutorial",
	Diagnosis:            "Diagnóstico",
	CheckIt:              "Verificar",
	CheckAgain:           "Verificar de novo",
	CopyReport:           "Copiar relatório",
	CopiedReport:         "Relatório copiado\nEle não tem nomes, endereços nem texto digitado.",
	CheckingNow:          "Verificando",
	AllGood:              "Tudo funcionando",
	OneToCheck:           "1 item precisa de atenção",
	ManyToCheck:          "%d itens precisam de atenção",
	CheckHint:            "Rede, firewall, máquinas e permissões.",
	CheckStopped:         "O Jaywalk está parado\nAbra Conexão e confira as configurações.",
	CheckNoNetwork:       "Esta máquina está sem rede\nConecte-a ao Wi-Fi ou ao cabo das outras máquinas.",
	CheckNetwork:         "Esta máquina está na rede\nEndereço: %s",
	Firewall:             "Firewall do Windows",
	CheckFirewall:        "O firewall permite o Jaywalk\nAs outras máquinas da rede podem se conectar.",
	CheckNoRule:          "O firewall pode bloquear o Jaywalk\nO Windows pede um administrador para permitir na rede local.",
	CheckBlocked:         "O firewall bloqueia o Jaywalk\nO Windows pede um administrador para permitir na rede local.",
	CheckNotAdded:        "No servidor, clique em Adicionar máquina e selecione %s.",
	CheckConnected:       "A conexão está funcionando.",
	CheckOffline:         "%s está desconectada\nLigue-a, abra o Jaywalk nela e confira se está na mesma rede.",
	CheckVersion:         "%s está com outra versão\nEla tem a %s e esta máquina tem a %s. Atualize a mais antiga.",
	CheckOnline:          "%s está conectada\n%s, %d ms",
	CheckAlone:           "Nenhuma máquina foi adicionada\nAbra o Jaywalk na outra máquina e adicione-a aqui.",
	CheckOthers:          "Há outro servidor na rede\n%s. Mantenha só um ou selecione o servidor em cada cliente.",
	CheckHeld:            "Outro programa está prendendo o ponteiro\nUm jogo ou programa parecido mantém o ponteiro em uma área. Feche-o se o ponteiro não passar.",
	CheckAdministrator:   "Janelas de administrador permitidas\nAté você sair do Jaywalk.",
	CheckNoAdministrator: "Janelas de administrador não permitidas\nO mouse e o teclado param nas janelas de programas executados como administrador.",
	OnTheNetwork:         "Máquinas na rede",
	NobodyElse:           "Nenhuma outra máquina encontrada",
	OfferTitle:           "Controlar também janelas de administrador?",
	OfferDetail:          "Alguns programas, como instaladores e o Gerenciador de Tarefas, são executados como administrador. O Windows bloqueia o Jaywalk nas janelas deles até você permitir.",
	OfferHint:            "O Windows pede confirmação nesta máquina, cada vez que o Jaywalk abre. Responda com o mouse e o teclado dela.",
	NotNow:               "Agora não",
	Permissions:          "Permissões",
	FirewallDetail:       "Permite que as outras máquinas da rede local se conectem.",
	Notifications:        "Notificações",
	Notify:               "Mostrar notificações",
	NotifyDetail:         "Arquivos, pausas e novas versões. Pedidos que precisam da sua resposta sempre aparecem.",
	YourData:             "Seus dados",
	ReportDetail:         "Abre uma página no GitHub com o diagnóstico, sem nomes nem endereços. Você lê antes de enviar.",
	StaysHere:            "Configurações, chaves e log ficam nesta máquina.",
	Documents:            "Documentos",
	PrivacyPolicy:        "Política de privacidade",
	Terms:                "Termos de uso",
	TermsDetail:          "O que você pode fazer e o que o autor não garante.",
	TermsPage:            "terms.pt-BR.md",
	LikeIt:               "Gostou do Jaywalk?",
	LikeItDetail:         "Ele é gratuito. Uma estrela ajuda outras pessoas a encontrá-lo.",
	StarIt:               "Dar estrela no GitHub",
	RateIt:               "Avaliar na Store",

	SeeTour:            "Como funciona",
	Next:               "Avançar",
	Skip:               "Pular",
	Later:              "Depois",
	Done:               "Concluir",
	StepOf:             "Etapa %d de %d",
	TourHello:          "Olá!",
	TourCross:          "Um mouse e um teclado para tudo\nLeve o ponteiro até a borda da tela. Ele passa para a próxima máquina, e o teclado vai junto.",
	TourAdd:            "Conecte suas máquinas\nAbra o Jaywalk em cada máquina. No servidor, clique em Adicionar máquina e confira se o código é igual nas duas telas.",
	TourArrange:        "Coloque cada tela no lugar\nArraste as telas para ficarem como na sua mesa. O ponteiro passa onde duas telas se encostam.",
	TourShare:          "Copie em uma, cole na outra\nA área de transferência é compartilhada entre máquinas Windows. Para enviar arquivos, solte-os sobre uma tela nesta janela.",
	TourKeys:           "Traga o mouse de volta quando quiser\nPressione %s no teclado do servidor. Para pausar ou retomar, pressione %s.",
	TourAdministrator:  "Programas executados como administrador\nO Windows bloqueia o Jaywalk nas janelas deles. Ao abrir um, clique no aviso do Jaywalk para permitir.",
	TourRole:           "O mouse e o teclado estão nesta máquina?\nPara mudar depois, abra Conexão.",
	HasThem:            "Sim, nesta",
	HasThemDetail:      "Servidor: controla as outras máquinas",
	HasNot:             "Não, em outra",
	HasNotDetail:       "Cliente: controlada pelo servidor",
	QuickClipboard:     "Área de transferência",
	QuickLock:          "Bloquear todas",
	QuickAdministrator: "Janelas de administrador",
	MoreActions:        "Mais ações",
	CopyInstall:        "Copiar comando de instalação",
	CopiedInstall:      "Comando de instalação copiado\nCole no PowerShell da outra máquina Windows.",

	Screens: "Telas", Connection: "Conexão", Settings: "Configurações", About: "Sobre",

	Open: "Abrir o Jaywalk", Quit: "Sair do Jaywalk", Pause: "Pausar", Resume: "Retomar", Paused: "Pausado",
	PausedByKey: "Pausado. O mouse permanece nesta máquina.", ResumedByKey: "Compartilhamento retomado.",
	InstallVersion: "Instalar a versão %s", NewVersion: "A versão %s está disponível", UpdatedTo: "Atualizado para a versão %s",

	Starting: "Iniciando", Searching: "Procurando o servidor", Waiting: "Aguardando clientes", NotRunning: "Parado",
	LinkedTo: "Conectada a %s", LinkedToSome: "Conectada",
	OneMachine: "1 máquina conectada", ManyMachines: "%d máquinas conectadas",

	ClientHint:  "As posições das telas são definidas no servidor.",
	AloneHint:   "Abra o Jaywalk na outra máquina, na mesma rede, e clique em Adicionar máquina.",
	NoServerYet: "As telas são exibidas depois que esta máquina se conecta ao servidor.",
	PausedHint:  "O mouse, o teclado e a área de transferência não são compartilhados.",
	DropHint:    "Solte os arquivos em uma tela conectada.",
	HintDrag:    "Arrastar: posição",
	HintRight:   "Clique direito: opções",
	HintDouble:  "Clique duplo: propriedades",
	HintClick:   "Clique: detalhes",
	HintFiles:   "Soltar arquivos: enviar",
	ThisMachine: "Esta máquina", Online: "Conectada", Offline: "Desconectada", PointerHere: "Mouse aqui",
	Remove: "Excluir", RemoveName: "Excluir %s", SetUp: "Configurar conexão",
	SendFiles: "Enviar arquivos", TakeMouse: "Enviar o mouse", BringMouse: "Trazer o mouse", DropHere: "Solte para enviar a %s",
	Sending: "Enviando %s para %s", Receiving: "Recebendo %s de %s", AndMore: "%s e mais %d", Cancel: "Cancelar",
	Sent: "Enviado para %s: %s", Received: "Recebido de %s: %s", TransferFailed: "Os arquivos não foram enviados\nVerifique se a outra máquina está conectada e com espaço livre. Detalhes: %s",
	FilesFrom: "Arquivos de %s", TooBigToPaste: "Arquivos acima do limite da área de transferência\nSolte-os em uma tela na janela do Jaywalk.",
	OtherServer: "Outro servidor na rede: %s", OtherServerDetail: "Com mais de um servidor, os clientes não se conectam automaticamente. Mantenha somente um ou selecione o servidor em cada cliente.", CannotSave: "Não foi possível salvar as configurações\nVerifique se o jaywalk.yaml é válido e não está como somente leitura. Detalhes: %s", VersionOf: "versão %s",

	AddMachine:       "Adicionar máquina",
	Add:              "Adicionar",
	AddHint:          "Abra o Jaywalk na outra máquina, na mesma rede.",
	NotListed:        "A máquina não aparece na lista? Nela, abra Conexão e digite este endereço: %s",
	ControlsOthers:   "servidor",
	CallingIt:        "Conectando a %s",
	CompareCode:      "Se %s mostrar este código, clique em Aceitar nela.",
	WaitingAccept:    "Aguardando confirmação",
	ItAccepted:       "%s aceitou",
	SameCode:         "Adicione a máquina somente se os dois códigos forem iguais.",
	WantsThis:        "%s solicita o controle desta máquina",
	AcceptHint:       "Aceite somente se você fez este pedido e %s mostra o mesmo código.",
	AskedFrom:        "Endereço de origem: %s",
	StopsControlling: "Esta máquina passará a ser cliente.",
	Accept:           "Aceitar",
	Refuse:           "Recusar",
	NowConfirm:       "Confirme em %s.",
	WasAdded:         "%s foi adicionada. Arraste a tela para a posição física dela.",
	JoinedIt:         "%s agora controla esta máquina.",
	ItRefused:        "%s recusou o pedido.\nAguarde um minuto para fazer um novo pedido.",
	ItCancelled:      "%s cancelou.",
	PairGone:         "A conexão com %s foi perdida.\nVerifique a rede e tente novamente.",
	PairLate:         "%s não respondeu a tempo.\nAbra o Jaywalk nela e tente novamente.",
	PairTaken:        "O nome %s já está em uso.\nAltere o nome de uma das máquinas.",
	PairFailed:       "Falha no pareamento.\nTente novamente. Detalhes: %s",
	Back:             "Voltar",
	Close:            "Fechar",
	RemoveTitle:      "Excluir %s?",
	RemoveDetail:     "A máquina é removida e o acesso dela é revogado. Para usá-la de novo, adicione-a novamente.",
	Removed:          "%s foi excluída.",
	ToBeAdded:        "Aguardando ser adicionada",
	ToBeAddedSteps:   "Abra o Jaywalk no servidor.\nClique em Adicionar máquina e selecione %s.\nConfira se o código é igual nas duas telas e aceite.",

	RoleServer: "Servidor", RoleServerDetail: "Controla as outras máquinas",
	RoleClient: "Cliente", RoleClientDetail: "Controlada pelo servidor",
	Address: "Endereço desta máquina", AddressDetail: "Para clientes que não encontram o servidor automaticamente. Também é possível usar o nome %s.", NoAddress: "Sem rede",
	Advertise: "Descoberta na rede", AdvertiseDetail: "Os clientes encontram esta máquina automaticamente.",
	Secret: "Segredo compartilhado", SecretDetail: "Para máquinas configuradas manualmente. Mantenha em sigilo, como uma senha.",
	SecretField: "Segredo do servidor", SecretFieldDetail: "Somente para configuração manual. Copie da página Conexão do servidor.",
	SecretSaved: "Segredo salvo", Save: "Salvar",
	SecretShort: "Segredo muito curto\nUse no mínimo %d caracteres.",
	AutoFind:    "Encontrar o servidor automaticamente", AutoFindDetail: "Procura na rede local e no DNS.",
	LookingNow: "Procurando na rede", ByNetwork: "Rede local", ByDNS: "DNS",
	Use: "Usar", InUse: "Em uso",
	Manual: "Endereço do servidor", ManualDetail: "IP ou nome do host. Exemplos: 192.168.0.10, mesa.empresa.com.", Connect: "Conectar",
	AddressInvalid: "Endereço inválido\nDigite um IP ou um nome de host. A porta é opcional.",

	ProblemNobody:           "Nenhum servidor encontrado",
	ProblemNobodySteps:      "Abra o Jaywalk no servidor.\nConecte as duas máquinas à mesma rede.\nSe o servidor estiver em outra rede, digite o endereço dele em Conexão.",
	ProblemSeveral:          "Mais de um servidor encontrado",
	ProblemSeveralSteps:     "Selecione o servidor desta máquina.",
	ProblemUnreachable:      "O servidor não responde",
	ProblemUnreachableSteps: "Verifique se o servidor está ligado e com o Jaywalk aberto.\nConfira o endereço do servidor em Conexão.\nLibere o Jaywalk no firewall do servidor.",
	ProblemSecret:           "O servidor recusou o segredo",
	ProblemSecretSteps:      "No servidor, abra Configurações, Conexão, e copie o segredo compartilhado.\nNesta máquina, cole em Conexão, Segredo do servidor.",
	ProblemVersion:          "Versões incompatíveis",
	ProblemVersionSteps:     "Instale a versão mais recente nesta máquina e no servidor.",
	ProblemName:             "Nome de máquina já em uso",
	ProblemNameSteps:        "Abra a pasta de configurações e altere o nome em jaywalk.yaml.\nReinicie o Jaywalk.",
	ProblemRemoved:          "Esta máquina não está cadastrada no servidor",
	ProblemRemovedSteps:     "No servidor, clique em Adicionar máquina e selecione esta máquina.\nConfira se o código é igual nas duas telas e aceite.",
	Retrying:                "Nova tentativa automática",

	General: "Geral", Sharing: "Área de transferência e arquivos", MouseAndKeyboard: "Mouse e teclado", Files: "Arquivos",
	StartWithSystem: "Iniciar com o Windows", StartDetail: "Abre na área de notificação.",
	Language: "Idioma", LanguageDetail: "Janela e menu.", Automatic: "Automático",
	Clipboard: "Compartilhar a área de transferência", ClipboardDetail: "Textos, imagens e arquivos de até 200 MB.",
	TakeFiles: "Receber arquivos", TakeFilesDetail: "Aceita os arquivos enviados pelas outras máquinas.",
	FilesFolder: "Pasta de destino", Change: "Alterar",
	SameCharacters: "Mesmos caracteres", SameCharactersDetail: "Digita os caracteres do teclado do servidor. Desative para enviar a posição da tecla.",
	EdgeDelay: "Tempo de espera na borda", EdgeDelayDetail: "Tempo na borda antes de o mouse mudar de tela.", NoDelay: "Nenhum",
	GuardCorners: "Bloquear os cantos", GuardCornersDetail: "O mouse não muda de tela pelos cantos.",
	BringBack: "Retornar o mouse", BringBackDetail: "Move o mouse para esta máquina.",
	PauseKey: "Pausar e retomar", PauseKeyDetail: "Interrompe e retoma o compartilhamento.",
	LockKey: "Fixar o mouse na tela", LockKeyDetail: "Impede a mudança de tela até ser pressionado de novo.",
	PressKeys: "Pressione as teclas", NoKey: "Nenhum", KeyNeedsModifier: "Atalho inválido\nUse Ctrl, Alt, Shift ou Windows com outra tecla, ou uma tecla de função.",
	Folder: "Pasta de configurações", FolderDetail: "Configurações, segredo e log", OpenIt: "Abrir",
	Copy: "Copiar", Copied: "Copiado", CannotCopy: "Não foi possível copiar\nOutro programa está usando a área de transferência. Tente novamente. Detalhes: %s", CannotChange: "Não foi possível alterar a configuração\nDetalhes: %s",
	On: "Ligado", Off: "Desligado",
	Tagline: "Um mouse e um teclado para todas as suas máquinas.", SourceCode: "Código-fonte", ReportProblem: "Relatar um problema", License: "Licença MIT",
	Updates: "Atualizações", HowToUpdate: "Como atualizar", UpdatesDetail: "Baixadas do GitHub e verificadas. Instaladas quando o mouse não está em outra tela.",
	UpdateAuto: "Automáticas", UpdateNotify: "Notificar", UpdateOff: "Desligadas",
	CheckNow: "Verificar agora", Checking: "Verificando", UpToDate: "O Jaywalk está atualizado", Unpublished: "Nenhuma versão publicada",
	NeverChecked: "Ainda não verificado", VersionFound: "A versão %s está disponível", DownloadingIt: "Baixando a versão %s",
	ReadyToInstall: "A versão %s está pronta para instalar", InstallingIt: "Instalando a versão %s", UpdateFailed: "Falha na atualização: %s",
	InstallNow: "Instalar agora", SeeVersion: "Ver no GitHub", PortableUpdate: "Versão portátil: sem atualização automática.", Links: "Links",
	FromTheStore: "Atualizado pela Microsoft Store", FromTheStoreDetail: "As novas versões são instaladas automaticamente.",
	StartRefused: "Desativado pelo Windows\nAtive o Jaywalk na lista aberta.",

	Statistics: "Estatísticas anônimas de uso", StatisticsDetail: "Inclui páginas, ações, tipos de problema, versões, idioma, país e região. Não inclui nomes, endereços, arquivos nem texto digitado.",
	StatisticsQuestion: "Compartilhar estatísticas anônimas de uso?", StatisticsYes: "Compartilhar", StatisticsNo: "Não compartilhar", StatisticsMore: "Ver o que é enviado",
	Privacy: "Privacidade", PrivacyDetail: "Dados enviados e dados não enviados.", PrivacyPage: "privacy.pt-BR.md",
	HasInput: "Servidor", ScreenOff: "Desativada", UseItsInput: "Definir como servidor",
	SwitchedOffHint: "%s está desativada e não recebe o mouse. Para ativar, arraste-a para o lado de outra tela.",
	Move:            "Mover", ToLeft: "Para a esquerda", ToRight: "Para a direita", ToTop: "Para cima", ToBottom: "Para baixo",
	SwitchOff: "Desativar", SwitchOn: "Ativar", Rename: "Renomear", Properties: "Propriedades",
	Shortcuts: "Atalhos", RemoteDesktop: "Área de Trabalho Remota", SharedFolders: "Pastas compartilhadas", Terminal: "Terminal (SSH)",
	WakeUp: "Ligar pela rede (Wake on LAN)", LockIt: "Bloquear", LockAll: "Bloquear todas as máquinas", GoTo: "Ir para %s",
	ControlAdministrator: "Controlar janelas de administrador",
	AdministratorBlocks:  "%s está em execução como administrador, e o Windows bloqueia o Jaywalk na janela dele. Clique aqui para permitir.",
	AdministratorAllowed: "O Jaywalk controla janelas de administrador até você sair dele.",
	AdministratorFailed:  "Não foi possível controlar janelas de administrador. Saia do Jaywalk, abra-o de novo e tente outra vez.",
	CannotOpen:           "Não foi possível abrir\nDetalhes: %s", NoAddressOf: "Endereço desconhecido: %s\nInforme-o em Propriedades.",
	WakeSent: "Sinal de Wake on LAN enviado para %s.", NoHardwareOf: "Endereço MAC desconhecido: %s\nA máquina precisa se conectar uma vez.",
	WantsToLead: "%s solicita ser o servidor", LeadDetail: "O mouse e o teclado de %s controlarão todas as máquinas.", Allow: "Permitir",
	PassingTo: "Definindo %s como servidor", PassingDetail: "As outras máquinas se reconectam automaticamente.",
	AskingFor: "Aguardando %s", AllowThere: "Clique em Permitir em %s.",
	NowLeads: "%s agora é o servidor.", NowLeadsHere: "Esta máquina agora é o servidor.",
	LeadRefused: "%s recusou o pedido.", LeadFailed: "O servidor não foi alterado\n%s não respondeu. Verifique se está conectada e tente novamente.",
	NameOnDesk: "Nome de exibição", NameOnDeskDetail: "Nome da máquina: %s.",
	PointerSpeed: "Velocidade do mouse", WheelSpeed: "Velocidade da rolagem", ReverseWheel: "Inverter a rolagem",
	Typing: "Modo de digitação", TypingDetail: "Mesmos caracteres: digita os caracteres do seu teclado. Mesmas teclas: envia a posição da tecla, para jogos.",
	SameKeys: "Mesmas teclas", KeyboardThere: "Layout da máquina: %s",
	SwapKeys: "Inverter teclas modificadoras", SwapKeysDetail: "Cmd é a tecla Windows. Para um Mac, use Ctrl ↔ Cmd: Ctrl+C copia.",
	Remap: "Mapeamento de teclas", RemapDetail: "Exemplo: capslock = escape, f9 = printscreen",
	RemapUnknown: "Tecla desconhecida: %s\nUse os nomes de tecla da documentação.", RemapInvalid: "Mapeamento inválido\nExemplo: capslock = escape.",
	JumpKey: "Atalho para esta máquina", JumpKeyDetail: "Move o mouse para esta máquina.",
	AddressOf: "Endereço", AddressOfDetail: "Para Área de Trabalho Remota, pastas e SSH. Padrão: endereço da última conexão.", Saved: "Salvo",
	Crossing: "Mudança de tela", KeysSection: "Teclado e atalhos",
	KeyboardLayout: "Layout do teclado", KeyboardLayoutDetail: "Layout do teclado desta máquina. Automático: layout da janela ativa.",
	DoubleTap: "Exigir dois toques na borda", DoubleTapDetail: "O mouse muda de tela no segundo toque.",
	WithCtrl: "Exigir Ctrl", WithCtrlDetail: "O mouse muda de tela somente com Ctrl pressionado.",
	LockTogether: "Bloquear todas as máquinas juntas", LockTogetherDetail: "Quando esta máquina é bloqueada, as outras também são.",
	Mouse: "Mouse", Keyboard: "Teclado", NoSwap: "Nenhuma", Decimal: ",",
}

var spanish = Words{
	AllFiles:        "Todos",
	ReceivedOnes:    "Recibidos",
	SentOnes:        "Enviados",
	InExplorer:      "Ver en el Explorador",
	ClearFiles:      "Limpiar la lista. Los archivos no se eliminan.",
	NoFiles:         "Aún no hay archivos",
	NoFilesHint:     "Suelta archivos en un equipo, en la página principal, para enviarlos.",
	ReceivedFrom:    "De %s",
	SentTo:          "A %s",
	FileGone:        "Movido o eliminado",
	Today:           "Hoy",
	Yesterday:       "Ayer",
	DayFormat:       "02/01/2006",
	OpensInExplorer: "Los programas se abren desde el Explorador\nRevisa el archivo antes de abrirlo.",
	InviteDetail:    "¿Puedes valorarlo? Solo toma unos segundos.", Contribute: "Contribuir", ContributeDetail: "Ideas, traducciones y código son bienvenidos. El código es abierto.",
	Tutorial:             "Tutorial",
	Diagnosis:            "Diagnóstico",
	CheckIt:              "Comprobar",
	CheckAgain:           "Comprobar otra vez",
	CopyReport:           "Copiar informe",
	CopiedReport:         "Informe copiado\nNo tiene nombres, direcciones ni texto escrito.",
	CheckingNow:          "Comprobando",
	AllGood:              "Todo funciona",
	OneToCheck:           "1 elemento necesita atención",
	ManyToCheck:          "%d elementos necesitan atención",
	CheckHint:            "Red, firewall, equipos y permisos.",
	CheckStopped:         "Jaywalk está detenido\nAbre Conexión y revisa la configuración.",
	CheckNoNetwork:       "Este equipo no tiene red\nConéctalo al Wi-Fi o al cable de los demás equipos.",
	CheckNetwork:         "Este equipo está en la red\nDirección: %s",
	Firewall:             "Firewall de Windows",
	CheckFirewall:        "El firewall permite Jaywalk\nLos demás equipos de la red pueden conectarse.",
	CheckNoRule:          "El firewall puede bloquear Jaywalk\nWindows pide un administrador para permitirlo en la red local.",
	CheckBlocked:         "El firewall bloquea Jaywalk\nWindows pide un administrador para permitirlo en la red local.",
	CheckNotAdded:        "En el servidor, haz clic en Añadir equipo y selecciona %s.",
	CheckConnected:       "La conexión funciona.",
	CheckOffline:         "%s está desconectado\nEnciéndelo, abre Jaywalk en él y comprueba que esté en la misma red.",
	CheckVersion:         "%s tiene otra versión\nTiene la %s y este equipo tiene la %s. Actualiza el más antiguo.",
	CheckOnline:          "%s está conectado\n%s, %d ms",
	CheckAlone:           "No se añadió ningún equipo\nAbre Jaywalk en el otro equipo y añádelo aquí.",
	CheckOthers:          "Hay otro servidor en la red\n%s. Mantén solo uno o selecciona el servidor en cada cliente.",
	CheckHeld:            "Otro programa retiene el puntero\nUn juego o programa similar mantiene el puntero en una zona. Ciérralo si el puntero no pasa.",
	CheckAdministrator:   "Ventanas de administrador permitidas\nHasta que salgas de Jaywalk.",
	CheckNoAdministrator: "Ventanas de administrador no permitidas\nEl ratón y el teclado se detienen en las ventanas de programas que se ejecutan como administrador.",
	OnTheNetwork:         "Equipos en la red",
	NobodyElse:           "No se encontró otro equipo",
	OfferTitle:           "¿Controlar también ventanas de administrador?",
	OfferDetail:          "Algunos programas, como los instaladores y el Administrador de tareas, se ejecutan como administrador. Windows bloquea Jaywalk en sus ventanas hasta que lo permitas.",
	OfferHint:            "Windows pide confirmación en este equipo cada vez que Jaywalk se abre. Responde con su propio ratón y teclado.",
	NotNow:               "Ahora no",
	Permissions:          "Permisos",
	FirewallDetail:       "Permite que los demás equipos de la red local se conecten.",
	Notifications:        "Notificaciones",
	Notify:               "Mostrar notificaciones",
	NotifyDetail:         "Archivos, pausas y versiones nuevas. Las solicitudes que necesitan tu respuesta siempre aparecen.",
	YourData:             "Tus datos",
	ReportDetail:         "Abre una página en GitHub con el diagnóstico, sin nombres ni direcciones. La lees antes de enviarla.",
	StaysHere:            "La configuración, las claves y el registro quedan en este equipo.",
	Documents:            "Documentos",
	PrivacyPolicy:        "Política de privacidad",
	Terms:                "Términos de uso",
	TermsDetail:          "Lo que puedes hacer y lo que el autor no garantiza.",
	TermsPage:            "terms.es.md",
	LikeIt:               "¿Te gusta Jaywalk?",
	LikeItDetail:         "Es gratis. Una estrella ayuda a otras personas a encontrarlo.",
	StarIt:               "Dar estrella en GitHub",
	RateIt:               "Valorar en la Store",

	SeeTour:            "Cómo funciona",
	Next:               "Siguiente",
	Skip:               "Omitir",
	Later:              "Después",
	Done:               "Finalizar",
	StepOf:             "Paso %d de %d",
	TourHello:          "¡Hola!",
	TourCross:          "Un ratón y un teclado para todo\nLleva el puntero al borde de la pantalla. Pasa al siguiente equipo, y el teclado va con él.",
	TourAdd:            "Conecta tus equipos\nAbre Jaywalk en cada equipo. En el servidor, haz clic en Añadir equipo y comprueba que el código sea igual en las dos pantallas.",
	TourArrange:        "Pon cada pantalla en su lugar\nArrastra las pantallas para que estén como en tu mesa. El puntero pasa donde dos pantallas se tocan.",
	TourShare:          "Copia en uno, pega en otro\nEl portapapeles se comparte entre equipos Windows. Para enviar archivos, suéltalos sobre una pantalla en esta ventana.",
	TourKeys:           "Trae el ratón de vuelta cuando quieras\nPulsa %s en el teclado del servidor. Para pausar o reanudar, pulsa %s.",
	TourAdministrator:  "Programas que se ejecutan como administrador\nWindows bloquea Jaywalk en sus ventanas. Al abrir uno, haz clic en el aviso de Jaywalk para permitirlo.",
	TourRole:           "¿El ratón y el teclado están en este equipo?\nPara cambiarlo después, abre Conexión.",
	HasThem:            "Sí, en este",
	HasThemDetail:      "Servidor: controla los demás equipos",
	HasNot:             "No, en otro",
	HasNotDetail:       "Cliente: controlado por el servidor",
	QuickClipboard:     "Portapapeles",
	QuickLock:          "Bloquear todos",
	QuickAdministrator: "Ventanas de administrador",
	MoreActions:        "Más acciones",
	CopyInstall:        "Copiar comando de instalación",
	CopiedInstall:      "Comando de instalación copiado\nPégalo en PowerShell en el otro equipo Windows.",

	Screens: "Pantallas", Connection: "Conexión", Settings: "Configuración", About: "Acerca de",

	Open: "Abrir Jaywalk", Quit: "Salir de Jaywalk", Pause: "Pausar", Resume: "Reanudar", Paused: "En pausa",
	PausedByKey: "En pausa. El ratón permanece en este equipo.", ResumedByKey: "Uso compartido reanudado.",
	InstallVersion: "Instalar la versión %s", NewVersion: "La versión %s está disponible", UpdatedTo: "Actualizado a la versión %s",

	Starting: "Iniciando", Searching: "Buscando el servidor", Waiting: "Esperando clientes", NotRunning: "Detenido",
	LinkedTo: "Conectado a %s", LinkedToSome: "Conectado",
	OneMachine: "1 equipo conectado", ManyMachines: "%d equipos conectados",

	ClientHint:  "Las posiciones de las pantallas se definen en el servidor.",
	AloneHint:   "Abre Jaywalk en el otro equipo, en la misma red, y haz clic en Añadir equipo.",
	NoServerYet: "Las pantallas se muestran cuando este equipo se conecta al servidor.",
	PausedHint:  "El ratón, el teclado y el portapapeles no se comparten.",
	DropHint:    "Suelta los archivos en una pantalla conectada.",
	HintDrag:    "Arrastrar: posición",
	HintRight:   "Clic derecho: opciones",
	HintDouble:  "Doble clic: propiedades",
	HintClick:   "Clic: detalles",
	HintFiles:   "Soltar archivos: enviar",
	ThisMachine: "Este equipo", Online: "Conectado", Offline: "Desconectado", PointerHere: "Ratón aquí",
	Remove: "Eliminar", RemoveName: "Eliminar %s", SetUp: "Configurar conexión",
	SendFiles: "Enviar archivos", TakeMouse: "Enviar el ratón", BringMouse: "Traer el ratón", DropHere: "Suelta para enviar a %s",
	Sending: "Enviando %s a %s", Receiving: "Recibiendo %s de %s", AndMore: "%s y %d más", Cancel: "Cancelar",
	Sent: "Enviado a %s: %s", Received: "Recibido de %s: %s", TransferFailed: "Los archivos no se enviaron\nComprueba que el otro equipo esté conectado y tenga espacio libre. Detalles: %s",
	FilesFrom: "Archivos de %s", TooBigToPaste: "Archivos por encima del límite del portapapeles\nSuéltalos en una pantalla en la ventana de Jaywalk.",
	OtherServer: "Otro servidor en la red: %s", OtherServerDetail: "Con más de un servidor, los clientes no se conectan automáticamente. Mantén solo uno o selecciona el servidor en cada cliente.", CannotSave: "No se pudo guardar la configuración\nComprueba que jaywalk.yaml sea válido y no sea de solo lectura. Detalles: %s", VersionOf: "versión %s",

	AddMachine:       "Añadir equipo",
	Add:              "Añadir",
	AddHint:          "Abre Jaywalk en el otro equipo, en la misma red.",
	NotListed:        "¿El equipo no aparece en la lista? En él, abre Conexión y escribe esta dirección: %s",
	ControlsOthers:   "servidor",
	CallingIt:        "Conectando con %s",
	CompareCode:      "Si %s muestra este código, haz clic en Aceptar allí.",
	WaitingAccept:    "Esperando confirmación",
	ItAccepted:       "%s aceptó",
	SameCode:         "Añade el equipo solo si los dos códigos son iguales.",
	WantsThis:        "%s solicita el control de este equipo",
	AcceptHint:       "Acepta solo si hiciste esta solicitud y %s muestra el mismo código.",
	AskedFrom:        "Dirección de origen: %s",
	StopsControlling: "Este equipo pasará a ser cliente.",
	Accept:           "Aceptar",
	Refuse:           "Rechazar",
	NowConfirm:       "Confirma en %s.",
	WasAdded:         "%s se añadió. Arrastra su pantalla a su posición física.",
	JoinedIt:         "%s ahora controla este equipo.",
	ItRefused:        "%s rechazó la solicitud.\nEspera un minuto antes de una nueva solicitud.",
	ItCancelled:      "%s canceló.",
	PairGone:         "Se perdió la conexión con %s.\nComprueba la red e inténtalo de nuevo.",
	PairLate:         "%s no respondió a tiempo.\nAbre Jaywalk en él e inténtalo de nuevo.",
	PairTaken:        "El nombre %s ya está en uso.\nCambia el nombre de uno de los equipos.",
	PairFailed:       "Error de emparejamiento.\nInténtalo de nuevo. Detalles: %s",
	Back:             "Volver",
	Close:            "Cerrar",
	RemoveTitle:      "¿Eliminar %s?",
	RemoveDetail:     "El equipo se elimina y se revoca su acceso. Para usarlo de nuevo, agrégalo otra vez.",
	Removed:          "%s se eliminó.",
	ToBeAdded:        "Esperando ser añadido",
	ToBeAddedSteps:   "Abre Jaywalk en el servidor.\nHaz clic en Añadir equipo y selecciona %s.\nComprueba que el código sea igual en las dos pantallas y acepta.",

	RoleServer: "Servidor", RoleServerDetail: "Controla los demás equipos",
	RoleClient: "Cliente", RoleClientDetail: "Controlado por el servidor",
	Address: "Dirección de este equipo", AddressDetail: "Para clientes que no encuentran el servidor automáticamente. También puedes usar el nombre %s.", NoAddress: "Sin red",
	Advertise: "Detección en la red", AdvertiseDetail: "Los clientes encuentran este equipo automáticamente.",
	Secret: "Secreto compartido", SecretDetail: "Para equipos configurados manualmente. Mantenlo en privado, como una contraseña.",
	SecretField: "Secreto del servidor", SecretFieldDetail: "Solo para la configuración manual. Cópialo de la página Conexión del servidor.",
	SecretSaved: "Secreto guardado", Save: "Guardar",
	SecretShort: "Secreto demasiado corto\nUsa al menos %d caracteres.",
	AutoFind:    "Encontrar el servidor automáticamente", AutoFindDetail: "Busca en la red local y en el DNS.",
	LookingNow: "Buscando en la red", ByNetwork: "Red local", ByDNS: "DNS",
	Use: "Usar", InUse: "En uso",
	Manual: "Dirección del servidor", ManualDetail: "IP o nombre de host. Ejemplos: 192.168.0.10, mesa.empresa.com.", Connect: "Conectar",
	AddressInvalid: "Dirección no válida\nEscribe una IP o un nombre de host. El puerto es opcional.",

	ProblemNobody:           "No se encontró ningún servidor",
	ProblemNobodySteps:      "Abre Jaywalk en el servidor.\nConecta los dos equipos a la misma red.\nSi el servidor está en otra red, escribe su dirección en Conexión.",
	ProblemSeveral:          "Se encontró más de un servidor",
	ProblemSeveralSteps:     "Selecciona el servidor de este equipo.",
	ProblemUnreachable:      "El servidor no responde",
	ProblemUnreachableSteps: "Comprueba que el servidor esté encendido y con Jaywalk abierto.\nComprueba la dirección del servidor en Conexión.\nPermite Jaywalk en el firewall del servidor.",
	ProblemSecret:           "El servidor rechazó el secreto",
	ProblemSecretSteps:      "En el servidor, abre Configuración, Conexión, y copia el secreto compartido.\nEn este equipo, pégalo en Conexión, Secreto del servidor.",
	ProblemVersion:          "Versiones incompatibles",
	ProblemVersionSteps:     "Instala la versión más reciente en este equipo y en el servidor.",
	ProblemName:             "Nombre de equipo ya en uso",
	ProblemNameSteps:        "Abre la carpeta de configuración y cambia el nombre en jaywalk.yaml.\nReinicia Jaywalk.",
	ProblemRemoved:          "Este equipo no está registrado en el servidor",
	ProblemRemovedSteps:     "En el servidor, haz clic en Añadir equipo y selecciona este equipo.\nComprueba que el código sea igual en las dos pantallas y acepta.",
	Retrying:                "Reintento automático",

	General: "General", Sharing: "Portapapeles y archivos", MouseAndKeyboard: "Ratón y teclado", Files: "Archivos",
	StartWithSystem: "Iniciar con Windows", StartDetail: "Se abre en el área de notificación.",
	Language: "Idioma", LanguageDetail: "Ventana y menú.", Automatic: "Automático",
	Clipboard: "Compartir el portapapeles", ClipboardDetail: "Texto, imágenes y archivos de hasta 200 MB.",
	TakeFiles: "Recibir archivos", TakeFilesDetail: "Acepta los archivos enviados por los demás equipos.",
	FilesFolder: "Carpeta de destino", Change: "Cambiar",
	SameCharacters: "Mismos caracteres", SameCharactersDetail: "Escribe los caracteres del teclado del servidor. Desactívalo para enviar la posición de la tecla.",
	EdgeDelay: "Tiempo de espera en el borde", EdgeDelayDetail: "Tiempo en el borde antes de que el ratón cambie de pantalla.", NoDelay: "Ninguno",
	GuardCorners: "Bloquear las esquinas", GuardCornersDetail: "El ratón no cambia de pantalla por las esquinas.",
	BringBack: "Devolver el ratón", BringBackDetail: "Mueve el ratón a este equipo.",
	PauseKey: "Pausar y reanudar", PauseKeyDetail: "Detiene y reanuda el uso compartido.",
	LockKey: "Fijar el ratón en la pantalla", LockKeyDetail: "Impide el cambio de pantalla hasta pulsarlo de nuevo.",
	PressKeys: "Pulsa las teclas", NoKey: "Ninguno", KeyNeedsModifier: "Atajo no válido\nUsa Ctrl, Alt, Shift o Windows con otra tecla, o una tecla de función.",
	Folder: "Carpeta de configuración", FolderDetail: "Configuración, secreto y registro", OpenIt: "Abrir",
	Copy: "Copiar", Copied: "Copiado", CannotCopy: "No se pudo copiar\nOtro programa está usando el portapapeles. Inténtalo de nuevo. Detalles: %s", CannotChange: "No se pudo cambiar la configuración\nDetalles: %s",
	On: "Activado", Off: "Desactivado",
	Tagline: "Un ratón y un teclado para todos tus equipos.", SourceCode: "Código fuente", ReportProblem: "Informar de un problema", License: "Licencia MIT",
	Updates: "Actualizaciones", HowToUpdate: "Cómo actualizar", UpdatesDetail: "Se descargan de GitHub y se verifican. Se instalan cuando el ratón no está en otra pantalla.",
	UpdateAuto: "Automáticas", UpdateNotify: "Notificar", UpdateOff: "Desactivadas",
	CheckNow: "Buscar ahora", Checking: "Buscando", UpToDate: "Jaywalk está actualizado", Unpublished: "Ninguna versión publicada",
	NeverChecked: "Aún no comprobado", VersionFound: "La versión %s está disponible", DownloadingIt: "Descargando la versión %s",
	ReadyToInstall: "La versión %s está lista para instalar", InstallingIt: "Instalando la versión %s", UpdateFailed: "Error de actualización: %s",
	InstallNow: "Instalar ahora", SeeVersion: "Ver en GitHub", PortableUpdate: "Versión portátil: sin actualización automática.", Links: "Enlaces",
	FromTheStore: "Actualizado por Microsoft Store", FromTheStoreDetail: "Las versiones nuevas se instalan automáticamente.",
	StartRefused: "Desactivado por Windows\nActiva Jaywalk en la lista abierta.",

	Statistics: "Estadísticas anónimas de uso", StatisticsDetail: "Incluye páginas, acciones, tipos de problema, versiones, idioma, país y región. No incluye nombres, direcciones, archivos ni texto escrito.",
	StatisticsQuestion: "¿Compartir estadísticas anónimas de uso?", StatisticsYes: "Compartir", StatisticsNo: "No compartir", StatisticsMore: "Ver qué se envía",
	Privacy: "Privacidad", PrivacyDetail: "Datos enviados y datos no enviados.", PrivacyPage: "privacy.es.md",
	HasInput: "Servidor", ScreenOff: "Desactivada", UseItsInput: "Definir como servidor",
	SwitchedOffHint: "%s está desactivada y no recibe el ratón. Para activarla, arrástrala junto a otra pantalla.",
	Move:            "Mover", ToLeft: "A la izquierda", ToRight: "A la derecha", ToTop: "Arriba", ToBottom: "Abajo",
	SwitchOff: "Desactivar", SwitchOn: "Activar", Rename: "Cambiar el nombre", Properties: "Propiedades",
	Shortcuts: "Accesos directos", RemoteDesktop: "Escritorio remoto", SharedFolders: "Carpetas compartidas", Terminal: "Terminal (SSH)",
	WakeUp: "Encender por red (Wake on LAN)", LockIt: "Bloquear", LockAll: "Bloquear todos los equipos", GoTo: "Ir a %s",
	ControlAdministrator: "Controlar ventanas de administrador",
	AdministratorBlocks:  "%s se ejecuta como administrador, y Windows bloquea Jaywalk en su ventana. Haz clic aquí para permitirlo.",
	AdministratorAllowed: "Jaywalk controla las ventanas de administrador hasta que salgas de él.",
	AdministratorFailed:  "No se pudieron controlar las ventanas de administrador. Sal de Jaywalk, ábrelo de nuevo e inténtalo otra vez.",
	CannotOpen:           "No se pudo abrir\nDetalles: %s", NoAddressOf: "Dirección desconocida: %s\nIndícala en Propiedades.",
	WakeSent: "Señal de Wake on LAN enviada a %s.", NoHardwareOf: "Dirección MAC desconocida: %s\nEl equipo debe conectarse una vez.",
	WantsToLead: "%s solicita ser el servidor", LeadDetail: "El ratón y el teclado de %s controlarán todos los equipos.", Allow: "Permitir",
	PassingTo: "Definiendo %s como servidor", PassingDetail: "Los demás equipos se reconectan automáticamente.",
	AskingFor: "Esperando a %s", AllowThere: "Haz clic en Permitir en %s.",
	NowLeads: "%s ahora es el servidor.", NowLeadsHere: "Este equipo ahora es el servidor.",
	LeadRefused: "%s rechazó la solicitud.", LeadFailed: "El servidor no cambió\n%s no respondió. Comprueba que esté conectado e inténtalo de nuevo.",
	NameOnDesk: "Nombre para mostrar", NameOnDeskDetail: "Nombre del equipo: %s.",
	PointerSpeed: "Velocidad del ratón", WheelSpeed: "Velocidad del desplazamiento", ReverseWheel: "Invertir el desplazamiento",
	Typing: "Modo de escritura", TypingDetail: "Mismos caracteres: escribe los caracteres de tu teclado. Mismas teclas: envía la posición de la tecla, para juegos.",
	SameKeys: "Mismas teclas", KeyboardThere: "Distribución del equipo: %s",
	SwapKeys: "Invertir teclas modificadoras", SwapKeysDetail: "Cmd es la tecla Windows. Para un Mac, usa Ctrl ↔ Cmd: Ctrl+C copia.",
	Remap: "Asignación de teclas", RemapDetail: "Ejemplo: capslock = escape, f9 = printscreen",
	RemapUnknown: "Tecla desconocida: %s\nUsa los nombres de tecla de la documentación.", RemapInvalid: "Asignación no válida\nEjemplo: capslock = escape.",
	JumpKey: "Atajo a este equipo", JumpKeyDetail: "Mueve el ratón a este equipo.",
	AddressOf: "Dirección", AddressOfDetail: "Para Escritorio remoto, carpetas y SSH. Predeterminado: dirección de la última conexión.", Saved: "Guardado",
	Crossing: "Cambio de pantalla", KeysSection: "Teclado y atajos",
	KeyboardLayout: "Distribución del teclado", KeyboardLayoutDetail: "Distribución del teclado de este equipo. Automático: distribución de la ventana activa.",
	DoubleTap: "Exigir dos toques en el borde", DoubleTapDetail: "El ratón cambia de pantalla en el segundo toque.",
	WithCtrl: "Exigir Ctrl", WithCtrlDetail: "El ratón cambia de pantalla solo con Ctrl pulsado.",
	LockTogether: "Bloquear todos los equipos juntos", LockTogetherDetail: "Cuando se bloquea este equipo, los demás también.",
	Mouse: "Ratón", Keyboard: "Teclado", NoSwap: "Ninguna", Decimal: ",",
}

type Tongue struct{ Tag, Name string }

var Tongues = []Tongue{{"en", "English"}, {"pt", "Português"}, {"es", "Español"}}

func For(tag string) *Words {
	tag = strings.ToLower(tag)
	switch {
	case strings.HasPrefix(tag, "pt"):
		return &portuguese
	case strings.HasPrefix(tag, "es"):
		return &spanish
	}
	return &english
}

var chosen atomic.Value

func Use(tag string) { chosen.Store(tag) }

func Tag() string {
	if tag, _ := chosen.Load().(string); tag != "" {
		return tag
	}
	return systemLanguage()
}

func Current() *Words { return For(Tag()) }
