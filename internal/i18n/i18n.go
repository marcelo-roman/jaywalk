package i18n

import (
	"strings"
	"sync/atomic"
)

type Words struct {
	Screens, Connection, Settings, About string

	Open, Quit, Pause, Resume, Paused     string
	PausedByKey, ResumedByKey             string
	InstallVersion, NewVersion, UpdatedTo string

	Starting, Searching, Waiting, NotRunning string
	LinkedTo, LinkedToSome                   string
	OneMachine, ManyMachines                 string

	DeskHint, ClientHint, AloneHint, NoServerYet string
	PickHint, PausedHint                         string
	ThisMachine, Online, Offline, PointerHere    string
	Remove, RemoveName, SetUp                    string
	SendFiles, TakeMouse, BringMouse, DropHere   string
	Sending, Receiving, AndMore, Cancel          string
	Sent, Received, TransferFailed               string
	FilesFrom, TooBigToPaste                     string
	OtherServer, CannotSave, VersionOf           string

	AddMachine, Add, AddHint, NotListed                   string
	ControlsOthers, CallingIt, CompareCode, WaitingAccept string
	ItAccepted, SameCode, WantsThis, AcceptHint           string
	AskedFrom                                             string
	StopsControlling, Accept, Refuse, NowConfirm          string
	WasAdded, JoinedIt, ItRefused, ItCancelled            string
	PairGone, PairLate, PairTaken, PairFailed             string
	Back, Close, RemoveTitle, RemoveDetail                string
	Removed, ToBeAdded, ToBeAddedHint, ProblemRemoved     string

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

	ProblemNobody, ProblemSeveral, ProblemUnreachable string
	ProblemSecret, ProblemVersion                     string
	ProblemName                                       string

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
	Screens: "Screens", Connection: "Connection", Settings: "Settings", About: "About",

	Open: "Open Jaywalk", Quit: "Quit Jaywalk", Pause: "Pause", Resume: "Resume", Paused: "Paused",
	PausedByKey: "Paused. The mouse stays on this machine.", ResumedByKey: "Sharing again.",
	InstallVersion: "Install version %s", NewVersion: "Version %s is available", UpdatedTo: "Updated to version %s",

	Starting: "Starting", Searching: "Looking for the server", Waiting: "Waiting for the other machines", NotRunning: "Not running",
	LinkedTo: "Connected to %s", LinkedToSome: "Connected",
	OneMachine: "1 machine connected", ManyMachines: "%d machines connected",

	DeskHint:    "Drag the screens to where they are on your desk. Right-click one for more, or double-click for its properties.",
	ClientHint:  "The positions are chosen on the machine that has the mouse and keyboard.",
	AloneHint:   "Open Jaywalk on the other machine, then add it here.",
	NoServerYet: "The screens show up here when this machine finds the server.",
	PickHint:    "Click a screen for its details. Drop files on it, or at the edge of your screen, to send them.",
	PausedHint:  "Paused: the mouse, the keyboard and the clipboard stay on each machine.",
	ThisMachine: "This machine", Online: "Connected", Offline: "Disconnected", PointerHere: "Mouse here",
	Remove: "Delete", RemoveName: "Delete %s", SetUp: "Set up the connection",
	SendFiles: "Send files", TakeMouse: "Take the mouse", BringMouse: "Bring the mouse back", DropHere: "Drop to send to %s",
	Sending: "Sending %s to %s", Receiving: "Receiving %s from %s", AndMore: "%s and %d more", Cancel: "Cancel",
	Sent: "Sent to %s: %s", Received: "Received from %s: %s", TransferFailed: "The files were not sent: %s",
	FilesFrom: "Files from %s", TooBigToPaste: "These files are too big to copy and paste. Drop them on a screen in the window of Jaywalk.",
	OtherServer: "There is another server on the network: %s", CannotSave: "It could not be saved: %s", VersionOf: "version %s",

	AddMachine:       "Add machine",
	Add:              "Add",
	AddHint:          "Open Jaywalk on the other machine, on this same network. It shows up here.",
	NotListed:        "Not here? On the other machine, open Connection and type the address of this one: %s",
	ControlsOthers:   "controls other machines",
	CallingIt:        "Calling %s",
	CompareCode:      "Click Accept on %s if it shows this same code.",
	WaitingAccept:    "Waiting for the answer",
	ItAccepted:       "%s accepted",
	SameCode:         "Is the code there the same as this one? Only add it if it is.",
	WantsThis:        "%s wants to control this machine",
	AcceptHint:       "Accept only if it was you who asked, and if %s shows this same code.",
	AskedFrom:        "The request comes from %s",
	StopsControlling: "This machine will stop controlling the others.",
	Accept:           "Accept",
	Refuse:           "Refuse",
	NowConfirm:       "Now confirm on %s.",
	WasAdded:         "%s was added. Drag its screen to where it is on your desk.",
	JoinedIt:         "%s controls this machine now.",
	ItRefused:        "%s did not accept. After a refusal, it takes another request in one minute.",
	ItCancelled:      "%s cancelled.",
	PairGone:         "The connection to %s was lost.",
	PairLate:         "%s took too long to answer.",
	PairTaken:        "There is already a machine called %s here. Change the name of one of them.",
	PairFailed:       "It did not work: %s",
	Back:             "Back",
	Close:            "Close",
	RemoveTitle:      "Delete %s?",
	RemoveDetail:     "It leaves your desk and cannot connect any more. To use it again, add it once more.",
	Removed:          "%s was deleted.",
	ToBeAdded:        "Waiting to be added",
	ToBeAddedHint:    "On the machine that has the mouse and keyboard, open Jaywalk and click Add machine.",
	ProblemRemoved:   "The server does not know this machine. To connect, click Add machine there.",

	RoleServer: "It has the mouse and keyboard", RoleServerDetail: "This machine controls the others",
	RoleClient: "It is controlled by another", RoleClientDetail: "It uses the mouse and keyboard of the server",
	Address: "Address of this machine", AddressDetail: "Use it, or the name %s, on a machine that does not find this one on its own.", NoAddress: "No network",
	Advertise: "Show up on the network", AdvertiseDetail: "The other machines find this one on their own.",
	Secret: "Secret of your machines", SecretDetail: "Only for a machine that is set up by hand. Treat it like a password.",
	SecretField: "Secret of the server", SecretFieldDetail: "Not needed when this machine is added there. Copy it from this same page on the machine that has the mouse and keyboard.",
	SecretSaved: "Secret saved", Save: "Save",
	SecretShort: "The secret needs at least %d characters",
	AutoFind:    "Find the server on its own", AutoFindDetail: "It looks on the local network and in the DNS of your network.",
	LookingNow: "Looking on the network", ByNetwork: "Local network", ByDNS: "DNS",
	Use: "Use", InUse: "In use",
	Manual: "Address of the server", ManualDetail: "An IP or a name, such as 192.168.0.10 or desk.company.com.", Connect: "Connect",
	AddressInvalid: "Type an IP or a name, with or without a port.",

	ProblemNobody:      "No server answered. Is Jaywalk open on the machine that has the mouse and keyboard?",
	ProblemSeveral:     "More than one server answered. Choose one below.",
	ProblemUnreachable: "The server did not answer at this address. Check the address and the firewall of that machine.",
	ProblemSecret:      "The secret of this machine is not the one of the server. Copy it again.",
	ProblemVersion:     "The server has another version of Jaywalk. Update both machines.",
	ProblemName:        "The server has a machine with a name too close to the name of this one. Give this machine another name.",

	General: "General", Sharing: "Copy, paste and files", MouseAndKeyboard: "Mouse and keyboard", Files: "Files",
	StartWithSystem: "Start with Windows", StartDetail: "It opens in the notification area, with no window.",
	Language: "Language", LanguageDetail: "Of this window and of the menu.", Automatic: "Automatic",
	Clipboard: "Copy on one, paste on another", ClipboardDetail: "Text, images and files up to 200 MB follow the mouse.",
	TakeFiles: "Receive files", TakeFilesDetail: "Files dropped on the screen of this machine, in the window of Jaywalk.",
	FilesFolder: "Folder of the files", Change: "Change",
	SameCharacters: "Same characters", SameCharactersDetail: "Each key types what it has printed on it, even when the keyboard layout of this machine is another one.",
	EdgeDelay: "Wait at the edge", EdgeDelayDetail: "How long the mouse pushes against the edge before it crosses.", NoDelay: "None",
	GuardCorners: "Guard the corners", GuardCornersDetail: "The mouse does not cross at the corners, where the close button and Start are.",
	BringBack: "Bring the mouse back", BringBackDetail: "The mouse returns to this machine, wherever it is.",
	PauseKey: "Pause and resume", PauseKeyDetail: "The mouse stops crossing to the other screens. Good for games.",
	LockKey: "Hold the mouse on the screen", LockKeyDetail: "The mouse only crosses again when you press it once more.",
	PressKeys: "Press the keys", NoKey: "None", KeyNeedsModifier: "Use it together with Ctrl, Alt, Shift or Windows, or use an F key.",
	Folder: "Settings folder", FolderDetail: "Positions, secret and log", OpenIt: "Open",
	Copy: "Copy", Copied: "Copied", CannotCopy: "It could not be copied: %s", CannotChange: "It could not be changed: %s",
	On: "On", Off: "Off",
	Tagline: "One mouse and keyboard for all your machines.", SourceCode: "Source code", ReportProblem: "Report a problem", License: "MIT license",
	Updates: "Updates", HowToUpdate: "How to update", UpdatesDetail: "They come from GitHub and are verified. The installation waits until nobody is using the other screens.",
	UpdateAuto: "Automatic", UpdateNotify: "Tell me", UpdateOff: "Off",
	CheckNow: "Check now", Checking: "Checking", UpToDate: "You have the newest version", Unpublished: "No version was published yet",
	NeverChecked: "Not checked yet", VersionFound: "Version %s is available", DownloadingIt: "Downloading version %s",
	ReadyToInstall: "Version %s is ready to install", InstallingIt: "Installing version %s", UpdateFailed: "The update did not work: %s",
	InstallNow: "Install now", SeeVersion: "See it on GitHub", PortableUpdate: "This copy was not set up by the installer, so it does not update on its own.", Links: "Links",
	FromTheStore: "The Microsoft Store updates Jaywalk", FromTheStoreDetail: "New versions arrive on their own, as in your other apps.",
	StartRefused: "Windows keeps it off. Turn it on in the list that opened.",

	Statistics: "Anonymous usage statistics", StatisticsDetail: "Pages and actions used, kinds of problems, versions, language, country and region. Never names, addresses, files or what you type.",
	StatisticsQuestion: "Share anonymous usage statistics?", StatisticsYes: "Share", StatisticsNo: "No, thanks", StatisticsMore: "See what is sent",
	Privacy: "Privacy", PrivacyDetail: "What Jaywalk sends, and what never leaves your machines.", PrivacyPage: "privacy.md",
	HasInput: "Mouse and keyboard", ScreenOff: "Switched off", UseItsInput: "Use the mouse and keyboard of this machine",
	SwitchedOffHint: "%s is switched off: the mouse does not go there. Drag it back beside another screen to switch it on.",
	Move:            "Move", ToLeft: "To the left", ToRight: "To the right", ToTop: "Up", ToBottom: "Down",
	SwitchOff: "Switch off", SwitchOn: "Switch on", Rename: "Rename", Properties: "Properties",
	Shortcuts: "Shortcuts", RemoteDesktop: "Remote Desktop", SharedFolders: "Shared folders", Terminal: "Terminal (SSH)",
	WakeUp: "Wake up over the network", LockIt: "Lock", LockAll: "Lock all the machines", GoTo: "Go to %s",
	CannotOpen: "It could not be opened: %s", NoAddressOf: "The address of %s is not known yet. Write it in its properties.",
	WakeSent: "The call to wake %s up was sent.", NoHardwareOf: "%s has to connect once before it can be woken up.",
	WantsToLead: "%s wants to have the mouse and keyboard", LeadDetail: "This machine and the others will be controlled by %s.", Allow: "Allow",
	PassingTo: "Passing the mouse and keyboard to %s", PassingDetail: "The other machines follow on their own.",
	AskingFor: "Asking %s", AllowThere: "Click Allow on %s.",
	NowLeads: "%s has the mouse and keyboard now.", NowLeadsHere: "This machine has the mouse and keyboard now.",
	LeadRefused: "%s did not allow it.", LeadFailed: "The mouse and keyboard stayed where they were: %s did not answer.",
	NameOnDesk: "Name on the desk", NameOnDeskDetail: "Only what is shown. The machine keeps its own name: %s.",
	PointerSpeed: "Mouse speed there", WheelSpeed: "Scroll speed there", ReverseWheel: "Reverse the scroll",
	Typing: "Typing", TypingDetail: "Same characters types what is printed on your keys. Same keys presses the same key there, which is better for games.",
	SameKeys: "Same keys", KeyboardThere: "Keyboard there: %s",
	SwapKeys: "Swap keys", SwapKeysDetail: "For a Mac. Cmd is the Windows key: with Ctrl ↔ Cmd, Ctrl+C copies on the Mac.",
	Remap: "Key mapping", RemapDetail: "Format: key = key, separated by commas.",
	RemapUnknown: "Unknown key: %s.", RemapInvalid: "Invalid key mapping. Example: capslock = escape.",
	JumpKey: "Shortcut to go there", JumpKeyDetail: "The mouse goes straight to this machine.",
	AddressOf: "Address for the shortcuts", AddressOfDetail: "For Remote Desktop, folders and SSH. Empty uses the address it connected from.", Saved: "Saved",
	Crossing: "Going from one screen to another", KeysSection: "Keyboard and shortcuts",
	KeyboardLayout: "Keyboard layout of this machine", KeyboardLayoutDetail: "How your keys become characters on the other machines. Automatic follows the window in use.",
	DoubleTap: "Cross with two touches", DoubleTapDetail: "The mouse only crosses when it touches the edge twice in a row.",
	WithCtrl: "Cross only with Ctrl", WithCtrlDetail: "Hold Ctrl to take the mouse to another screen.",
	LockTogether: "Lock all together", LockTogetherDetail: "When this machine is locked, the others are locked too.",
	Mouse: "Mouse", Keyboard: "Keyboard", NoSwap: "None", Decimal: ".",
}

var portuguese = Words{
	Screens: "Telas", Connection: "Conexão", Settings: "Configurações", About: "Sobre",

	Open: "Abrir o Jaywalk", Quit: "Sair do Jaywalk", Pause: "Pausar", Resume: "Retomar", Paused: "Pausado",
	PausedByKey: "Pausado. O mouse fica nesta máquina.", ResumedByKey: "Compartilhando de novo.",
	InstallVersion: "Instalar a versão %s", NewVersion: "A versão %s está disponível", UpdatedTo: "Atualizado para a versão %s",

	Starting: "Iniciando", Searching: "Procurando o servidor", Waiting: "Esperando as outras máquinas", NotRunning: "Parado",
	LinkedTo: "Conectada a %s", LinkedToSome: "Conectada",
	OneMachine: "1 máquina conectada", ManyMachines: "%d máquinas conectadas",

	DeskHint:    "Arraste as telas para onde elas estão na sua mesa. O botão direito mostra mais opções, e dois cliques abrem as propriedades.",
	ClientHint:  "As posições são escolhidas na máquina que tem o mouse e o teclado.",
	AloneHint:   "Abra o Jaywalk na outra máquina e adicione ela aqui.",
	NoServerYet: "As telas aparecem aqui quando esta máquina encontrar o servidor.",
	PickHint:    "Clique em uma tela para ver os detalhes. Solte arquivos nela, ou na borda da sua tela, para enviar.",
	PausedHint:  "Pausado: o mouse, o teclado e a área de transferência ficam em cada máquina.",
	ThisMachine: "Esta máquina", Online: "Conectada", Offline: "Desconectada", PointerHere: "Mouse aqui",
	Remove: "Excluir", RemoveName: "Excluir %s", SetUp: "Configurar a conexão",
	SendFiles: "Enviar arquivos", TakeMouse: "Levar o mouse", BringMouse: "Trazer o mouse", DropHere: "Solte para enviar a %s",
	Sending: "Enviando %s para %s", Receiving: "Recebendo %s de %s", AndMore: "%s e mais %d", Cancel: "Cancelar",
	Sent: "Enviado para %s: %s", Received: "Recebido de %s: %s", TransferFailed: "Os arquivos não foram enviados: %s",
	FilesFrom: "Arquivos de %s", TooBigToPaste: "Estes arquivos são grandes demais para copiar e colar. Solte em uma tela na janela do Jaywalk.",
	OtherServer: "Há outro servidor na rede: %s", CannotSave: "Não foi possível salvar: %s", VersionOf: "versão %s",

	AddMachine:       "Adicionar máquina",
	Add:              "Adicionar",
	AddHint:          "Abra o Jaywalk na outra máquina, nesta mesma rede. Ela aparece aqui.",
	NotListed:        "Não apareceu? Na outra máquina, abra Conexão e digite o endereço desta: %s",
	ControlsOthers:   "controla outras máquinas",
	CallingIt:        "Chamando %s",
	CompareCode:      "Clique em Aceitar em %s se lá aparecer este mesmo código.",
	WaitingAccept:    "Esperando a resposta",
	ItAccepted:       "%s aceitou",
	SameCode:         "O código de lá é igual a este? Só adicione se for.",
	WantsThis:        "%s quer controlar esta máquina",
	AcceptHint:       "Só aceite se foi você que pediu e se em %s aparecer este mesmo código.",
	AskedFrom:        "O pedido vem de %s",
	StopsControlling: "Esta máquina vai deixar de controlar as outras.",
	Accept:           "Aceitar",
	Refuse:           "Recusar",
	NowConfirm:       "Agora confirme em %s.",
	WasAdded:         "%s foi adicionada. Arraste a tela dela para onde ela está na sua mesa.",
	JoinedIt:         "Agora %s controla esta máquina.",
	ItRefused:        "%s não aceitou. Depois de uma recusa, ela recebe outro pedido em um minuto.",
	ItCancelled:      "%s cancelou.",
	PairGone:         "A conexão com %s caiu.",
	PairLate:         "%s demorou demais para responder.",
	PairTaken:        "Já existe uma máquina chamada %s aqui. Mude o nome de uma delas.",
	PairFailed:       "Não deu certo: %s",
	Back:             "Voltar",
	Close:            "Fechar",
	RemoveTitle:      "Excluir %s?",
	RemoveDetail:     "Ela sai da sua mesa e não consegue mais se conectar. Para usar de novo, adicione outra vez.",
	Removed:          "%s foi excluída.",
	ToBeAdded:        "Esperando ser adicionada",
	ToBeAddedHint:    "Na máquina que tem o mouse e o teclado, abra o Jaywalk e clique em Adicionar máquina.",
	ProblemRemoved:   "O servidor não reconhece esta máquina. Para conectar, clique em Adicionar máquina nele.",

	RoleServer: "Tem o mouse e o teclado", RoleServerDetail: "Esta máquina controla as outras",
	RoleClient: "É controlada por outra", RoleClientDetail: "Usa o mouse e o teclado do servidor",
	Address: "Endereço desta máquina", AddressDetail: "Use ele, ou o nome %s, em uma máquina que não encontrar esta sozinha.", NoAddress: "Sem rede",
	Advertise: "Aparecer na rede", AdvertiseDetail: "As outras máquinas encontram esta sozinhas.",
	Secret: "Segredo das suas máquinas", SecretDetail: "Só para uma máquina configurada à mão. Trate como uma senha.",
	SecretField: "Segredo do servidor", SecretFieldDetail: "Não precisa se esta máquina for adicionada lá. Copie nesta mesma página, na máquina que tem o mouse e o teclado.",
	SecretSaved: "Segredo salvo", Save: "Salvar",
	SecretShort: "O segredo precisa de pelo menos %d caracteres",
	AutoFind:    "Encontrar o servidor sozinha", AutoFindDetail: "Procura na rede local e no DNS da sua rede.",
	LookingNow: "Procurando na rede", ByNetwork: "Rede local", ByDNS: "DNS",
	Use: "Usar", InUse: "Em uso",
	Manual: "Endereço do servidor", ManualDetail: "Um IP ou um nome, como 192.168.0.10 ou mesa.empresa.com.", Connect: "Conectar",
	AddressInvalid: "Digite um IP ou um nome, com ou sem porta.",

	ProblemNobody:      "Nenhum servidor respondeu. O Jaywalk está aberto na máquina que tem o mouse e o teclado?",
	ProblemSeveral:     "Mais de um servidor respondeu. Escolha um abaixo.",
	ProblemUnreachable: "O servidor não respondeu neste endereço. Confira o endereço e o firewall daquela máquina.",
	ProblemSecret:      "O segredo desta máquina não é o do servidor. Copie de novo.",
	ProblemVersion:     "O servidor tem outra versão do Jaywalk. Atualize as duas máquinas.",
	ProblemName:        "O servidor tem uma máquina com um nome parecido demais com o desta. Dê outro nome a esta máquina.",

	General: "Geral", Sharing: "Copiar, colar e arquivos", MouseAndKeyboard: "Mouse e teclado", Files: "Arquivos",
	StartWithSystem: "Iniciar com o Windows", StartDetail: "Abre na área de notificação, sem janela.",
	Language: "Idioma", LanguageDetail: "Desta janela e do menu.", Automatic: "Automático",
	Clipboard: "Copiar em uma, colar na outra", ClipboardDetail: "Textos, imagens e arquivos de até 200 MB acompanham o mouse.",
	TakeFiles: "Receber arquivos", TakeFilesDetail: "Os que forem soltos na tela desta máquina, na janela do Jaywalk.",
	FilesFolder: "Pasta dos arquivos", Change: "Alterar",
	SameCharacters: "Mesmos caracteres", SameCharactersDetail: "Cada tecla digita o que está impresso nela, mesmo que o layout de teclado desta máquina seja outro.",
	EdgeDelay: "Espera na borda", EdgeDelayDetail: "Quanto o mouse insiste na borda antes de passar.", NoDelay: "Nenhuma",
	GuardCorners: "Proteger os cantos", GuardCornersDetail: "O mouse não passa pelos cantos, onde ficam o botão de fechar e o Iniciar.",
	BringBack: "Trazer o mouse de volta", BringBackDetail: "O mouse volta para esta máquina, onde quer que ele esteja.",
	PauseKey: "Pausar e retomar", PauseKeyDetail: "O mouse para de passar para as outras telas. Bom para jogos.",
	LockKey: "Prender o mouse na tela", LockKeyDetail: "O mouse só volta a passar quando você apertar de novo.",
	PressKeys: "Aperte as teclas", NoKey: "Nenhum", KeyNeedsModifier: "Use junto com Ctrl, Alt, Shift ou Windows, ou use uma tecla F.",
	Folder: "Pasta de configurações", FolderDetail: "Posições, segredo e registro", OpenIt: "Abrir",
	Copy: "Copiar", Copied: "Copiado", CannotCopy: "Não foi possível copiar: %s", CannotChange: "Não foi possível alterar: %s",
	On: "Ligado", Off: "Desligado",
	Tagline: "Um mouse e um teclado para todas as suas máquinas.", SourceCode: "Código-fonte", ReportProblem: "Relatar um problema", License: "Licença MIT",
	Updates: "Atualizações", HowToUpdate: "Como atualizar", UpdatesDetail: "Vêm do GitHub e são verificadas. A instalação espera até ninguém estar usando as outras telas.",
	UpdateAuto: "Automáticas", UpdateNotify: "Avisar", UpdateOff: "Desligadas",
	CheckNow: "Verificar agora", Checking: "Verificando", UpToDate: "Você tem a versão mais recente", Unpublished: "Nenhuma versão foi publicada ainda",
	NeverChecked: "Ainda não verificou", VersionFound: "A versão %s está disponível", DownloadingIt: "Baixando a versão %s",
	ReadyToInstall: "A versão %s está pronta para instalar", InstallingIt: "Instalando a versão %s", UpdateFailed: "A atualização não funcionou: %s",
	InstallNow: "Instalar agora", SeeVersion: "Ver no GitHub", PortableUpdate: "Esta cópia não foi instalada pelo instalador, por isso não se atualiza sozinha.", Links: "Links",
	FromTheStore: "A Microsoft Store atualiza o Jaywalk", FromTheStoreDetail: "As versões novas chegam sozinhas, como nos seus outros aplicativos.",
	StartRefused: "O Windows mantém desligado. Ligue na lista que abriu.",

	Statistics: "Estatísticas anônimas de uso", StatisticsDetail: "Páginas e ações usadas, tipos de problema, versões, idioma, país e região. Nunca nomes, endereços, arquivos ou o que você digita.",
	StatisticsQuestion: "Compartilhar estatísticas anônimas de uso?", StatisticsYes: "Compartilhar", StatisticsNo: "Não, obrigado", StatisticsMore: "Ver o que é enviado",
	Privacy: "Privacidade", PrivacyDetail: "O que o Jaywalk envia e o que nunca sai das suas máquinas.", PrivacyPage: "privacy.pt-BR.md",
	HasInput: "Mouse e teclado", ScreenOff: "Desativada", UseItsInput: "Usar o mouse e o teclado desta máquina",
	SwitchedOffHint: "%s está desativada: o mouse não vai até ela. Arraste de volta para o lado de outra tela para ativar.",
	Move:            "Mover", ToLeft: "Para a esquerda", ToRight: "Para a direita", ToTop: "Para cima", ToBottom: "Para baixo",
	SwitchOff: "Desativar", SwitchOn: "Ativar", Rename: "Renomear", Properties: "Propriedades",
	Shortcuts: "Atalhos", RemoteDesktop: "Área de Trabalho Remota", SharedFolders: "Pastas compartilhadas", Terminal: "Terminal (SSH)",
	WakeUp: "Ligar pela rede", LockIt: "Bloquear", LockAll: "Bloquear todas as máquinas", GoTo: "Ir para %s",
	CannotOpen: "Não foi possível abrir: %s", NoAddressOf: "O endereço de %s ainda não é conhecido. Escreva nas propriedades dela.",
	WakeSent: "O sinal para ligar %s foi enviado.", NoHardwareOf: "%s precisa conectar uma vez antes de poder ser ligada pela rede.",
	WantsToLead: "%s quer ficar com o mouse e o teclado", LeadDetail: "Esta máquina e as outras passam a ser controladas por %s.", Allow: "Permitir",
	PassingTo: "Passando o mouse e o teclado para %s", PassingDetail: "As outras máquinas acompanham sozinhas.",
	AskingFor: "Pedindo a %s", AllowThere: "Clique em Permitir em %s.",
	NowLeads: "Agora %s tem o mouse e o teclado.", NowLeadsHere: "Agora esta máquina tem o mouse e o teclado.",
	LeadRefused: "%s não permitiu.", LeadFailed: "O mouse e o teclado ficaram onde estavam: %s não respondeu.",
	NameOnDesk: "Nome na mesa", NameOnDeskDetail: "Só o que aparece. A máquina continua com o nome dela: %s.",
	PointerSpeed: "Velocidade do mouse nela", WheelSpeed: "Velocidade da rolagem nela", ReverseWheel: "Inverter a rolagem",
	Typing: "Digitação", TypingDetail: "Mesmos caracteres digita o que está impresso nas suas teclas. Mesmas teclas aperta a mesma tecla lá, o que é melhor para jogos.",
	SameKeys: "Mesmas teclas", KeyboardThere: "Teclado dela: %s",
	SwapKeys: "Trocar teclas", SwapKeysDetail: "Para um Mac. Cmd é a tecla Windows: com Ctrl ↔ Cmd, Ctrl+C copia no Mac.",
	Remap: "Mapeamento de teclas", RemapDetail: "Formato: tecla = tecla, separadas por vírgula.",
	RemapUnknown: "Tecla desconhecida: %s.", RemapInvalid: "Mapeamento inválido. Exemplo: capslock = escape.",
	JumpKey: "Atalho para ir até ela", JumpKeyDetail: "O mouse vai direto para esta máquina.",
	AddressOf: "Endereço para os atalhos", AddressOfDetail: "Para Área de Trabalho Remota, pastas e SSH. Vazio usa o endereço de onde ela conectou.", Saved: "Salvo",
	Crossing: "Passagem de uma tela para outra", KeysSection: "Teclado e atalhos",
	KeyboardLayout: "Layout do teclado desta máquina", KeyboardLayoutDetail: "Como as suas teclas viram caracteres nas outras máquinas. Automático segue a janela em uso.",
	DoubleTap: "Passar com dois toques", DoubleTapDetail: "O mouse só passa quando toca a borda duas vezes seguidas.",
	WithCtrl: "Passar só com Ctrl", WithCtrlDetail: "Segure Ctrl para levar o mouse a outra tela.",
	LockTogether: "Bloquear todas juntas", LockTogetherDetail: "Quando esta máquina é bloqueada, as outras também são.",
	Mouse: "Mouse", Keyboard: "Teclado", NoSwap: "Nenhuma", Decimal: ",",
}

var spanish = Words{
	Screens: "Pantallas", Connection: "Conexión", Settings: "Configuración", About: "Acerca de",

	Open: "Abrir Jaywalk", Quit: "Salir de Jaywalk", Pause: "Pausar", Resume: "Reanudar", Paused: "En pausa",
	PausedByKey: "En pausa. El ratón se queda en este equipo.", ResumedByKey: "Compartiendo de nuevo.",
	InstallVersion: "Instalar la versión %s", NewVersion: "La versión %s está disponible", UpdatedTo: "Actualizado a la versión %s",

	Starting: "Iniciando", Searching: "Buscando el servidor", Waiting: "Esperando a los otros equipos", NotRunning: "Detenido",
	LinkedTo: "Conectado a %s", LinkedToSome: "Conectado",
	OneMachine: "1 equipo conectado", ManyMachines: "%d equipos conectados",

	DeskHint:    "Arrastra las pantallas a donde están en tu mesa. El botón derecho muestra más opciones y el doble clic abre las propiedades.",
	ClientHint:  "Las posiciones se eligen en el equipo que tiene el ratón y el teclado.",
	AloneHint:   "Abre Jaywalk en el otro equipo y añádelo aquí.",
	NoServerYet: "Las pantallas aparecen aquí cuando este equipo encuentre el servidor.",
	PickHint:    "Haz clic en una pantalla para ver los detalles. Suelta archivos en ella, o en el borde de tu pantalla, para enviarlos.",
	PausedHint:  "En pausa: el ratón, el teclado y el portapapeles se quedan en cada equipo.",
	ThisMachine: "Este equipo", Online: "Conectado", Offline: "Desconectado", PointerHere: "Ratón aquí",
	Remove: "Eliminar", RemoveName: "Eliminar %s", SetUp: "Configurar la conexión",
	SendFiles: "Enviar archivos", TakeMouse: "Llevar el ratón", BringMouse: "Traer el ratón", DropHere: "Suelta para enviar a %s",
	Sending: "Enviando %s a %s", Receiving: "Recibiendo %s de %s", AndMore: "%s y %d más", Cancel: "Cancelar",
	Sent: "Enviado a %s: %s", Received: "Recibido de %s: %s", TransferFailed: "Los archivos no se enviaron: %s",
	FilesFrom: "Archivos de %s", TooBigToPaste: "Estos archivos son demasiado grandes para copiar y pegar. Suéltalos en una pantalla en la ventana de Jaywalk.",
	OtherServer: "Hay otro servidor en la red: %s", CannotSave: "No se pudo guardar: %s", VersionOf: "versión %s",

	AddMachine:       "Añadir equipo",
	Add:              "Añadir",
	AddHint:          "Abre Jaywalk en el otro equipo, en esta misma red. Aparece aquí.",
	NotListed:        "¿No aparece? En el otro equipo, abre Conexión y escribe la dirección de este: %s",
	ControlsOthers:   "controla otros equipos",
	CallingIt:        "Llamando a %s",
	CompareCode:      "Haz clic en Aceptar en %s si allí aparece este mismo código.",
	WaitingAccept:    "Esperando la respuesta",
	ItAccepted:       "%s aceptó",
	SameCode:         "¿El código de allí es igual a este? Añádelo solo si lo es.",
	WantsThis:        "%s quiere controlar este equipo",
	AcceptHint:       "Acepta solo si lo pediste tú y si en %s aparece este mismo código.",
	AskedFrom:        "La petición viene de %s",
	StopsControlling: "Este equipo dejará de controlar a los otros.",
	Accept:           "Aceptar",
	Refuse:           "Rechazar",
	NowConfirm:       "Ahora confirma en %s.",
	WasAdded:         "%s se añadió. Arrastra su pantalla a donde está en tu mesa.",
	JoinedIt:         "Ahora %s controla este equipo.",
	ItRefused:        "%s no aceptó. Tras un rechazo, recibe otra solicitud en un minuto.",
	ItCancelled:      "%s canceló.",
	PairGone:         "Se perdió la conexión con %s.",
	PairLate:         "%s tardó demasiado en responder.",
	PairTaken:        "Ya hay un equipo llamado %s aquí. Cambia el nombre de uno de ellos.",
	PairFailed:       "No funcionó: %s",
	Back:             "Volver",
	Close:            "Cerrar",
	RemoveTitle:      "¿Eliminar %s?",
	RemoveDetail:     "Sale de tu mesa y ya no puede conectarse. Para usarlo de nuevo, añádelo otra vez.",
	Removed:          "%s se eliminó.",
	ToBeAdded:        "Esperando ser añadido",
	ToBeAddedHint:    "En el equipo que tiene el ratón y el teclado, abre Jaywalk y haz clic en Añadir equipo.",
	ProblemRemoved:   "El servidor no reconoce este equipo. Para conectar, haz clic en Añadir equipo en él.",

	RoleServer: "Tiene el ratón y el teclado", RoleServerDetail: "Este equipo controla a los otros",
	RoleClient: "Lo controla otro equipo", RoleClientDetail: "Usa el ratón y el teclado del servidor",
	Address: "Dirección de este equipo", AddressDetail: "Úsala, o el nombre %s, en un equipo que no encuentre este por sí solo.", NoAddress: "Sin red",
	Advertise: "Aparecer en la red", AdvertiseDetail: "Los otros equipos encuentran este por sí solos.",
	Secret: "Secreto de tus equipos", SecretDetail: "Solo para un equipo configurado a mano. Trátalo como una contraseña.",
	SecretField: "Secreto del servidor", SecretFieldDetail: "No hace falta si este equipo se añade allí. Cópialo en esta misma página, en el equipo que tiene el ratón y el teclado.",
	SecretSaved: "Secreto guardado", Save: "Guardar",
	SecretShort: "El secreto necesita al menos %d caracteres",
	AutoFind:    "Encontrar el servidor por sí solo", AutoFindDetail: "Busca en la red local y en el DNS de tu red.",
	LookingNow: "Buscando en la red", ByNetwork: "Red local", ByDNS: "DNS",
	Use: "Usar", InUse: "En uso",
	Manual: "Dirección del servidor", ManualDetail: "Una IP o un nombre, como 192.168.0.10 o mesa.empresa.com.", Connect: "Conectar",
	AddressInvalid: "Escribe una IP o un nombre, con o sin puerto.",

	ProblemNobody:      "Ningún servidor respondió. ¿Jaywalk está abierto en el equipo que tiene el ratón y el teclado?",
	ProblemSeveral:     "Respondió más de un servidor. Elige uno abajo.",
	ProblemUnreachable: "El servidor no respondió en esta dirección. Revisa la dirección y el firewall de ese equipo.",
	ProblemSecret:      "El secreto de este equipo no es el del servidor. Cópialo de nuevo.",
	ProblemVersion:     "El servidor tiene otra versión de Jaywalk. Actualiza los dos equipos.",
	ProblemName:        "El servidor tiene un equipo con un nombre demasiado parecido al de este. Ponle otro nombre a este equipo.",

	General: "General", Sharing: "Copiar, pegar y archivos", MouseAndKeyboard: "Ratón y teclado", Files: "Archivos",
	StartWithSystem: "Iniciar con Windows", StartDetail: "Se abre en el área de notificación, sin ventana.",
	Language: "Idioma", LanguageDetail: "De esta ventana y del menú.", Automatic: "Automático",
	Clipboard: "Copiar en uno, pegar en otro", ClipboardDetail: "Textos, imágenes y archivos de hasta 200 MB acompañan al ratón.",
	TakeFiles: "Recibir archivos", TakeFilesDetail: "Los que se suelten en la pantalla de este equipo, en la ventana de Jaywalk.",
	FilesFolder: "Carpeta de los archivos", Change: "Cambiar",
	SameCharacters: "Mismos caracteres", SameCharactersDetail: "Cada tecla escribe lo que tiene impreso, aunque la distribución de teclado de este equipo sea otra.",
	EdgeDelay: "Espera en el borde", EdgeDelayDetail: "Cuánto empuja el ratón contra el borde antes de pasar.", NoDelay: "Ninguna",
	GuardCorners: "Proteger las esquinas", GuardCornersDetail: "El ratón no pasa por las esquinas, donde están el botón de cerrar e Inicio.",
	BringBack: "Traer el ratón de vuelta", BringBackDetail: "El ratón vuelve a este equipo, esté donde esté.",
	PauseKey: "Pausar y reanudar", PauseKeyDetail: "El ratón deja de pasar a las otras pantallas. Bueno para juegos.",
	LockKey: "Retener el ratón en la pantalla", LockKeyDetail: "El ratón solo vuelve a pasar cuando la pulses otra vez.",
	PressKeys: "Pulsa las teclas", NoKey: "Ninguno", KeyNeedsModifier: "Úsala junto con Ctrl, Alt, Shift o Windows, o usa una tecla F.",
	Folder: "Carpeta de configuración", FolderDetail: "Posiciones, secreto y registro", OpenIt: "Abrir",
	Copy: "Copiar", Copied: "Copiado", CannotCopy: "No se pudo copiar: %s", CannotChange: "No se pudo cambiar: %s",
	On: "Activado", Off: "Desactivado",
	Tagline: "Un ratón y un teclado para todos tus equipos.", SourceCode: "Código fuente", ReportProblem: "Informar de un problema", License: "Licencia MIT",
	Updates: "Actualizaciones", HowToUpdate: "Cómo actualizar", UpdatesDetail: "Vienen de GitHub y se verifican. La instalación espera hasta que nadie use las otras pantallas.",
	UpdateAuto: "Automáticas", UpdateNotify: "Avisar", UpdateOff: "Desactivadas",
	CheckNow: "Buscar ahora", Checking: "Buscando", UpToDate: "Tienes la versión más reciente", Unpublished: "Todavía no se publicó ninguna versión",
	NeverChecked: "Todavía no se buscó", VersionFound: "La versión %s está disponible", DownloadingIt: "Descargando la versión %s",
	ReadyToInstall: "La versión %s está lista para instalar", InstallingIt: "Instalando la versión %s", UpdateFailed: "La actualización no funcionó: %s",
	InstallNow: "Instalar ahora", SeeVersion: "Ver en GitHub", PortableUpdate: "Esta copia no la instaló el instalador, por eso no se actualiza sola.", Links: "Enlaces",
	FromTheStore: "Microsoft Store actualiza Jaywalk", FromTheStoreDetail: "Las versiones nuevas llegan solas, como en tus otras aplicaciones.",
	StartRefused: "Windows lo mantiene desactivado. Actívalo en la lista que se abrió.",

	Statistics: "Estadísticas anónimas de uso", StatisticsDetail: "Páginas y acciones usadas, tipos de problema, versiones, idioma, país y región. Nunca nombres, direcciones, archivos ni lo que escribes.",
	StatisticsQuestion: "¿Compartir estadísticas anónimas de uso?", StatisticsYes: "Compartir", StatisticsNo: "No, gracias", StatisticsMore: "Ver qué se envía",
	Privacy: "Privacidad", PrivacyDetail: "Lo que Jaywalk envía y lo que nunca sale de tus equipos.", PrivacyPage: "privacy.es.md",
	HasInput: "Ratón y teclado", ScreenOff: "Desactivada", UseItsInput: "Usar el ratón y el teclado de esta máquina",
	SwitchedOffHint: "%s está desactivada: el ratón no va hasta ella. Arrástrala de vuelta al lado de otra pantalla para activarla.",
	Move:            "Mover", ToLeft: "A la izquierda", ToRight: "A la derecha", ToTop: "Arriba", ToBottom: "Abajo",
	SwitchOff: "Desactivar", SwitchOn: "Activar", Rename: "Cambiar el nombre", Properties: "Propiedades",
	Shortcuts: "Accesos directos", RemoteDesktop: "Escritorio remoto", SharedFolders: "Carpetas compartidas", Terminal: "Terminal (SSH)",
	WakeUp: "Encender por la red", LockIt: "Bloquear", LockAll: "Bloquear todas las máquinas", GoTo: "Ir a %s",
	CannotOpen: "No se pudo abrir: %s", NoAddressOf: "Todavía no se conoce la dirección de %s. Escríbela en sus propiedades.",
	WakeSent: "Se envió la señal para encender %s.", NoHardwareOf: "%s tiene que conectarse una vez antes de poder encenderla por la red.",
	WantsToLead: "%s quiere quedarse con el ratón y el teclado", LeadDetail: "Esta máquina y las demás pasan a ser controladas por %s.", Allow: "Permitir",
	PassingTo: "Pasando el ratón y el teclado a %s", PassingDetail: "Las demás máquinas la siguen solas.",
	AskingFor: "Pidiendo a %s", AllowThere: "Haz clic en Permitir en %s.",
	NowLeads: "Ahora %s tiene el ratón y el teclado.", NowLeadsHere: "Ahora esta máquina tiene el ratón y el teclado.",
	LeadRefused: "%s no lo permitió.", LeadFailed: "El ratón y el teclado se quedaron donde estaban: %s no respondió.",
	NameOnDesk: "Nombre en la mesa", NameOnDeskDetail: "Solo lo que se muestra. La máquina conserva su nombre: %s.",
	PointerSpeed: "Velocidad del ratón en ella", WheelSpeed: "Velocidad del desplazamiento en ella", ReverseWheel: "Invertir el desplazamiento",
	Typing: "Escritura", TypingDetail: "Mismos caracteres escribe lo que está impreso en tus teclas. Mismas teclas pulsa la misma tecla allí, lo que es mejor para juegos.",
	SameKeys: "Mismas teclas", KeyboardThere: "Su teclado: %s",
	SwapKeys: "Intercambiar teclas", SwapKeysDetail: "Para un Mac. Cmd es la tecla Windows: con Ctrl ↔ Cmd, Ctrl+C copia en el Mac.",
	Remap: "Asignación de teclas", RemapDetail: "Formato: tecla = tecla, separadas por comas.",
	RemapUnknown: "Tecla desconocida: %s.", RemapInvalid: "Asignación no válida. Ejemplo: capslock = escape.",
	JumpKey: "Atajo para ir a ella", JumpKeyDetail: "El ratón va directo a esta máquina.",
	AddressOf: "Dirección para los accesos directos", AddressOfDetail: "Para Escritorio remoto, carpetas y SSH. Vacío usa la dirección desde la que se conectó.", Saved: "Guardado",
	Crossing: "Paso de una pantalla a otra", KeysSection: "Teclado y atajos",
	KeyboardLayout: "Distribución del teclado de esta máquina", KeyboardLayoutDetail: "Cómo tus teclas se vuelven caracteres en las demás máquinas. Automático sigue la ventana en uso.",
	DoubleTap: "Pasar con dos toques", DoubleTapDetail: "El ratón solo pasa cuando toca el borde dos veces seguidas.",
	WithCtrl: "Pasar solo con Ctrl", WithCtrlDetail: "Mantén Ctrl para llevar el ratón a otra pantalla.",
	LockTogether: "Bloquear todas juntas", LockTogetherDetail: "Cuando se bloquea esta máquina, las demás también.",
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
