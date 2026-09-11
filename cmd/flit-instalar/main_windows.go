//go:build windows

// Command flit-instalar installs flit on this machine and opens it. It shows a
// window with one button: what this machine does, and where the other screens
// sit, is decided afterwards in flit's own window.
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type assistente struct {
	hwnd     windows.Handle
	destino  string
	status   windows.Handle
	instalar windows.Handle
	fechar   windows.Handle
	fonte    windows.Handle
	escala   float64
	pronto   bool
}

// versao is stamped at build time, and shown so two machines can be compared.
var versao = "dev"

var app = &assistente{escala: 1}

func main() {
	perfil := os.Getenv("USERPROFILE")
	if perfil == "" {
		caixa("Isto é um instalador para Windows.")
		return
	}
	app.destino = filepath.Join(perfil, "flit")

	// Without a window, for installing from a script or over a remote shell.
	for _, a := range os.Args[1:] {
		if a == "-quieto" || a == "/S" {
			anotar("instalação silenciosa, versão " + versao)
			if err := instalar(app.destino); err != nil {
				anotar("FALHOU: " + err.Error())
				os.Exit(1)
			}
			anotar("instalado em " + app.destino)
			app.abrirFlit()
			return
		}
	}

	inst, _, _ := procGetModuleHandle.Call(0)
	cursor, _, _ := procLoadCursor.Call(0, idcArrow)
	fundo, _, _ := procGetSysColorBrush.Call(colorBtnFace)
	classe := utf16("flitInstalador")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProc,
		hInstance:     windows.Handle(inst),
		hCursor:       windows.Handle(cursor),
		hbrBackground: windows.Handle(fundo),
		lpszClassName: classe,
	}
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(classe)),
		uintptr(unsafe.Pointer(utf16("Instalar o flit "+versao))),
		wsFixed|wsVisible,
		0x80000000, 0x80000000, 620, 380,
		0, 0, inst, 0)
	if hwnd == 0 {
		caixa("Não consegui abrir a janela do instalador.")
		return
	}
	app.hwnd = windows.Handle(hwnd)
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	var m msg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

var wndProc = windows.NewCallback(func(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmCreate:
		app.hwnd = hwnd
		app.montar()
		return 0
	case wmCommand:
		switch loWord(wParam) {
		case idInstalar:
			if app.pronto {
				app.abrirFlit()
				procDestroyWindow.Call(uintptr(hwnd))
				return 0
			}
			app.instalarAgora()
		case idFechar:
			procDestroyWindow.Call(uintptr(hwnd))
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(uintptr(hwnd))
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
	return r
})

func (a *assistente) px(v int) uintptr { return uintptr(int32(float64(v) * a.escala)) }

func (a *assistente) montar() {
	if dpi, _, _ := procGetDpiForWindow.Call(uintptr(a.hwnd)); dpi > 0 {
		a.escala = float64(dpi) / 96
	}
	f, _, _ := procCreateFont.Call(uintptr(-int32(12*a.escala)), 0, 0, 0, fwNormal, 0, 0, 0,
		defaultCharSet, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	a.fonte = windows.Handle(f)

	// The window was created in raw pixels; on a scaled screen it has to grow
	// or everything inside falls outside it.
	var r rect
	procGetWindowRect.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&r)))
	procMoveWindow.Call(uintptr(a.hwnd), uintptr(r.Left), uintptr(r.Top),
		a.px(620), a.px(380), 1)

	a.texto("O flit compartilha um teclado e um mouse entre várias máquinas.", 20, 20, 560, 20)
	a.texto("Este instalador copia o programa para esta máquina, cria os atalhos", 20, 48, 560, 20)
	a.texto("e deixa o flit subindo junto com o Windows.", 20, 68, 560, 20)
	a.texto("Versão:   "+versao, 20, 104, 560, 20)
	a.texto("Destino:  "+a.destino, 20, 124, 560, 20)
	a.texto("Depois de instalar, o flit abre sozinho. É na janela dele que se diz", 20, 156, 560, 20)
	a.texto("se esta máquina manda ou recebe, e onde ela fica na mesa.", 20, 176, 560, 20)

	a.status = a.controle("STATIC", "", ssLeft, 20, 212, 560, 22, 0)
	a.instalar = a.controle("BUTTON", "Instalar", bsDefPush|wsTabStop, 20, 250, 150, 34, idInstalar)
	a.fechar = a.controle("BUTTON", "Fechar", bsPushButton|wsTabStop, 180, 250, 120, 34, idFechar)
}

func (a *assistente) texto(s string, x, y, w, h int) {
	a.controle("STATIC", s, ssLeft, x, y, w, h, 0)
}

func (a *assistente) controle(classe, texto string, estilo uintptr, x, y, w, h, id int) windows.Handle {
	hwnd, _, _ := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(utf16(classe))),
		uintptr(unsafe.Pointer(utf16(texto))),
		wsChild|wsVisible|estilo,
		a.px(x), a.px(y), a.px(w), a.px(h),
		uintptr(a.hwnd), uintptr(id), 0, 0)
	procSendMessage.Call(hwnd, wmSetFont, uintptr(a.fonte), 1)
	return windows.Handle(hwnd)
}

func (a *assistente) diz(s string) { setText(a.status, s) }

func (a *assistente) instalarAgora() {
	procEnableWindow.Call(uintptr(a.instalar), 0)
	a.diz("Instalando...")
	if err := instalar(a.destino); err != nil {
		anotar("FALHOU: " + err.Error())
		a.diz("Não deu certo.")
		caixa("Não deu certo:\n\n" + err.Error())
		procEnableWindow.Call(uintptr(a.instalar), 1)
		return
	}
	anotar("instalado em " + a.destino)
	a.pronto = true
	a.diz("Instalado. O flit já está aberto e na área de notificação.")
	setText(a.instalar, "Abrir o flit")
	procEnableWindow.Call(uintptr(a.instalar), 1)
	a.abrirFlit()
}

func (a *assistente) abrirFlit() {
	cmd := exec.Command(filepath.Join(a.destino, "flit.exe"))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Start()
}

// instalar copies what is needed and leaves flit ready to run at every logon.
func instalar(destino string) error {
	origem, err := payload()
	if err != nil {
		return err
	}
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return fmt.Errorf("não achei a pasta de configuração do usuário")
	}
	config := filepath.Join(appdata, "flit")
	if err := os.MkdirAll(destino, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(config, 0o700); err != nil {
		return err
	}

	exe := filepath.Join(destino, "flit.exe")
	if err := trocarPrograma(filepath.Join(origem, "flit.exe"), exe); err != nil {
		return fmt.Errorf("trocando o programa: %w", err)
	}
	if err := copiar(filepath.Join(origem, "secret"), filepath.Join(config, "secret")); err != nil {
		return fmt.Errorf("copiando o segredo: %w", err)
	}

	// Uma configuracao que viaja com o instalador foi escolhida de proposito
	// por quem montou o pacote, e vale mais do que a que estiver na maquina.
	// Sem ela, o que ja existe fica, e uma maquina nova nasce cliente.
	arquivo := filepath.Join(config, "flit.yaml")
	modelo := filepath.Join(origem, "flit.yaml")
	switch {
	case existe(modelo):
		if err := copiar(modelo, arquivo); err != nil {
			return fmt.Errorf("copiando a configuração: %w", err)
		}
		anotar("configuração veio no pacote")
	case !existe(arquivo):
		nome := strings.ToLower(os.Getenv("COMPUTERNAME"))
		inicial := fmt.Sprintf("name: %s\n\nclient:\n  connect: auto\n  reconnect: 2s\n", nome)
		if err := os.WriteFile(arquivo, []byte(inicial), 0o600); err != nil {
			return fmt.Errorf("escrevendo a configuração: %w", err)
		}
	}

	limparAntigos(destino, appdata)
	atalhos(exe, destino)
	if err := liberarFirewall(exe); err != nil {
		anotar("firewall: " + err.Error())
	}
	return autostart(exe)
}

// trocarPrograma replaces the installed binary even when it is the one
// running, which is the ordinary case for an update. Windows will not let a
// running file be overwritten, but it will let it be renamed: the old one is
// moved aside, the new one takes its place, and the leftover goes whenever it
// is no longer held.
func trocarPrograma(de, para string) error {
	parar()
	esperarSumir(5 * time.Second)

	if err := copiar(de, para); err == nil {
		limparRestos(para)
		return nil
	}

	velho := para + ".antigo"
	os.Remove(velho)
	if err := os.Rename(para, velho); err != nil && existe(para) {
		// Not even a rename: give the machine a few more chances, an
		// antivirus reading the file is usually gone in a moment.
		var ultimo error
		for i := 0; i < 6; i++ {
			time.Sleep(500 * time.Millisecond)
			if ultimo = copiar(de, para); ultimo == nil {
				return nil
			}
		}
		return ultimo
	}
	if err := copiar(de, para); err != nil {
		os.Rename(velho, para) // put back what was working
		return err
	}
	os.Remove(velho)
	return nil
}

// esperarSumir waits for flit to actually be gone, because taskkill returns
// before the process does.
func esperarSumir(limite time.Duration) {
	fim := time.Now().Add(limite)
	for time.Now().Before(fim) {
		cmd := exec.Command("tasklist", "/fi", "imagename eq flit.exe", "/nh")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		saida, err := cmd.Output()
		if err != nil || !strings.Contains(strings.ToLower(string(saida)), "flit.exe") {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// limparRestos throws away binaries left behind by an earlier update.
func limparRestos(exe string) {
	os.Remove(exe + ".antigo")
	os.Remove(exe + ".old")
}

// limparAntigos throws away the launchers earlier versions left behind, now
// that starting up is a registry entry and the program is a program.
func limparAntigos(destino, appdata string) {
	inicio := filepath.Join(appdata, "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
	for _, f := range []string{
		filepath.Join(destino, "flit.vbs"),
		filepath.Join(destino, "flit-cliente.vbs"),
		filepath.Join(destino, "run-server.cmd"),
		filepath.Join(inicio, "flit.vbs"),
		filepath.Join(inicio, "flit-cliente.vbs"),
		filepath.Join(inicio, "flit servidor.lnk"),
	} {
		os.Remove(f)
	}
}

// liberarFirewall asks Windows to let flit be reached. A rule belongs to the
// path of the program, so moving the binary leaves the old rule behind and the
// new one silently unreachable: this is what makes a server nobody can find.
// It needs administrator, so it asks for it once.
func liberarFirewall(exe string) error {
	regras := strings.Join([]string{
		`netsh advfirewall firewall delete rule name="flit" | Out-Null`,
		`netsh advfirewall firewall delete rule name="flit mdns" | Out-Null`,
		fmt.Sprintf(`netsh advfirewall firewall add rule name="flit" dir=in action=allow program="%s" enable=yes profile=any | Out-Null`, exe),
		fmt.Sprintf(`netsh advfirewall firewall add rule name="flit mdns" dir=in action=allow protocol=UDP localport=5353 program="%s" enable=yes profile=any | Out-Null`, exe),
	}, "; ")

	verbo := utf16("runas")
	arquivo := utf16("powershell.exe")
	args := utf16(`-NoProfile -NonInteractive -WindowStyle Hidden -Command "` + regras + `"`)
	if err := windows.ShellExecute(0, verbo, arquivo, args, nil, 0); err != nil {
		return fmt.Errorf("não consegui liberar o firewall: %w", err)
	}
	anotar("firewall liberado para " + exe)
	return nil
}

// atalhos leaves a real shortcut on the desktop and in the start menu.
func atalhos(exe, dir string) {
	appdata := os.Getenv("APPDATA")
	lugares := []string{
		filepath.Join(os.Getenv("USERPROFILE"), "Desktop", "flit.lnk"),
		filepath.Join(appdata, "Microsoft", "Windows", "Start Menu", "Programs", "flit.lnk"),
	}
	for _, lnk := range lugares {
		os.MkdirAll(filepath.Dir(lnk), 0o755)
		script := fmt.Sprintf(
			`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.WorkingDirectory='%s';$s.Description='flit';$s.Save()`,
			lnk, exe, dir)
		cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Run(); err != nil {
			anotar("atalho " + lnk + ": " + err.Error())
		}
	}
}

// autostart asks Windows to start flit at logon, quietly and with no window.
func autostart(exe string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("registrando o início automático: %w", err)
	}
	defer k.Close()
	return k.SetStringValue("flit", `"`+exe+`" -background`)
}

func parar() {
	cmd := exec.Command("taskkill", "/f", "/im", "flit.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Run()
}

// payload finds what to install, which travels in a flit folder next to this
// program.
func payload() (string, error) {
	eu, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(filepath.Dir(eu), "flit")
	for _, f := range []string{"flit.exe", "secret"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			return "", fmt.Errorf("não achei %s ao lado do instalador.\nEle precisa ficar junto da pasta flit.", f)
		}
	}
	return dir, nil
}

func existe(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func copiar(de, para string) error {
	entrada, err := os.Open(de)
	if err != nil {
		return err
	}
	defer entrada.Close()
	saida, err := os.Create(para)
	if err != nil {
		return err
	}
	defer saida.Close()
	if _, err := io.Copy(saida, entrada); err != nil {
		return err
	}
	return saida.Close()
}

// anotar leaves a trail next to the installer, because a window that closes
// itself takes its reason with it.
func anotar(linha string) {
	eu, err := os.Executable()
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(filepath.Dir(eu), "instalar.log"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s  %s\r\n", time.Now().Format("2006-01-02 15:04:05"), os.Getenv("USERNAME"), linha)
}

func caixa(texto string) {
	procMessageBox.Call(0,
		uintptr(unsafe.Pointer(utf16(texto))),
		uintptr(unsafe.Pointer(utf16("flit"))), 0x40)
}
