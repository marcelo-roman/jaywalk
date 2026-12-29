package i18n

import "strings"

type Words struct {
	Screens, Connection, Settings string

	Open, Quit string

	Starting, Searching, Waiting, NotRunning string
	LinkedTo, LinkedToSome                   string
	OneMachine, ManyMachines                 string

	DragHint, ClientHint, NoServerYet     string
	ThisMachine, Online, Offline          string
	PointerHere, Remove                   string
	KeepTogether, OtherServer, CannotSave string

	RoleServer, RoleClient        string
	Address, AddressDetail        string
	Server, ServerFound           string
	Secret, SecretDetail          string
	Copy, Copied, CannotCopy      string
	StartWithSystem, StartDetail  string
	BringBack, BringBackDetail    string
	Folder, FolderDetail, OpenIt  string
	About, AboutDetail, On, Off   string
	CannotChange, NoAddress, None string
}

var english = Words{
	Screens: "Screens", Connection: "Connection", Settings: "Settings",

	Open: "Open Jaywalk", Quit: "Quit Jaywalk",

	Starting: "Starting", Searching: "Looking for the server", Waiting: "Waiting for the other machines", NotRunning: "Not running",
	LinkedTo: "Connected to %s", LinkedToSome: "Connected",
	OneMachine: "1 machine connected", ManyMachines: "%d machines connected",

	DragHint:    "Drag the screens into the positions they have on your desk.",
	ClientHint:  "The positions are chosen on the machine that has the mouse and keyboard.",
	NoServerYet: "The screens show up here when this machine finds the server.",
	ThisMachine: "This machine", Online: "Connected", Offline: "Disconnected",
	PointerHere: "Mouse here", Remove: "Remove %s",
	KeepTogether: "Every screen needs to touch another one, or the mouse cannot reach it.",
	OtherServer:  "There is another server on the network: %s",
	CannotSave:   "The positions could not be saved: %s",

	RoleServer: "It has the mouse and keyboard you are sharing", RoleClient: "It is controlled by the mouse and keyboard of another machine",
	Address: "Address of this machine", AddressDetail: "The others find it on their own. Use the address if one of them does not.",
	Server: "Server", ServerFound: "The machine that has the mouse and keyboard",
	Secret: "Secret of your machines", SecretDetail: "The installer asks for it on the other machines. Treat it like a password.",
	Copy: "Copy", Copied: "Copied", CannotCopy: "It could not be copied: %s",

	StartWithSystem: "Start with Windows", StartDetail: "It opens in the notification area, with no window.",
	BringBack: "Bring the mouse back", BringBackDetail: "The mouse returns to this machine, wherever it is.",
	Folder: "Settings folder", FolderDetail: "Positions, secret and log", OpenIt: "Open",
	About: "Jaywalk %s", AboutDetail: "Open source, MIT license", On: "On", Off: "Off",
	CannotChange: "It could not be changed: %s", NoAddress: "No network", None: "None",
}

var portuguese = Words{
	Screens: "Telas", Connection: "Conexão", Settings: "Configurações",

	Open: "Abrir o Jaywalk", Quit: "Sair do Jaywalk",

	Starting: "Iniciando", Searching: "Procurando o servidor", Waiting: "Esperando as outras máquinas", NotRunning: "Parado",
	LinkedTo: "Conectada a %s", LinkedToSome: "Conectada",
	OneMachine: "1 máquina conectada", ManyMachines: "%d máquinas conectadas",

	DragHint:    "Arraste as telas para as posições que elas têm na sua mesa.",
	ClientHint:  "As posições são escolhidas na máquina que tem o mouse e o teclado.",
	NoServerYet: "As telas aparecem aqui quando esta máquina encontrar o servidor.",
	ThisMachine: "Esta máquina", Online: "Conectada", Offline: "Desconectada",
	PointerHere: "Mouse aqui", Remove: "Remover %s",
	KeepTogether: "Toda tela precisa encostar em outra, senão o mouse não chega nela.",
	OtherServer:  "Há outro servidor na rede: %s",
	CannotSave:   "Não foi possível salvar as posições: %s",

	RoleServer: "Tem o mouse e o teclado que você compartilha", RoleClient: "É controlada pelo mouse e teclado de outra máquina",
	Address: "Endereço desta máquina", AddressDetail: "As outras encontram sozinhas. Use o endereço se alguma não encontrar.",
	Server: "Servidor", ServerFound: "A máquina que tem o mouse e o teclado",
	Secret: "Segredo das suas máquinas", SecretDetail: "O instalador pede por ele nas outras máquinas. Trate como uma senha.",
	Copy: "Copiar", Copied: "Copiado", CannotCopy: "Não foi possível copiar: %s",

	StartWithSystem: "Iniciar com o Windows", StartDetail: "Abre na área de notificação, sem janela.",
	BringBack: "Trazer o mouse de volta", BringBackDetail: "O mouse volta para esta máquina, onde quer que ele esteja.",
	Folder: "Pasta de configurações", FolderDetail: "Posições, segredo e registro", OpenIt: "Abrir",
	About: "Jaywalk %s", AboutDetail: "Código aberto, licença MIT", On: "Ligado", Off: "Desligado",
	CannotChange: "Não foi possível alterar: %s", NoAddress: "Sem rede", None: "Nenhum",
}

func For(tag string) *Words {
	if strings.HasPrefix(strings.ToLower(tag), "pt") {
		return &portuguese
	}
	return &english
}

func Current() *Words { return For(systemLanguage()) }
