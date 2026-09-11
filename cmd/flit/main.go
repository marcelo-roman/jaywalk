// Command flit shares one keyboard and mouse across several machines.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"flit/internal/client"
	"flit/internal/config"
	"flit/internal/gui"
	"flit/internal/mdns"
	"flit/internal/platform"
	"flit/internal/server"
	"flit/internal/tray"
)

const usage = `flit shares one keyboard and mouse across several machines.

usage:
  flit                       abre a janela e deixa o flit rodando na bandeja
  flit server [-c file] [-name screen] [-listen addr] [-log file] [-tray]
  flit client [-c file] [-name screen] [-connect addr|auto] [-log file] [-tray]
  flit config [-c file]
  flit servico instalar     (para funcionar na tela de bloqueio)
  flit servico remover
  flit discover
  flit trust
  flit keygen [-o file] [-f]
  flit doctor [-c file]
  flit version

The server is the machine whose keyboard and mouse everybody uses. Every other
machine runs a client. All of them share one secret file, and only the server
needs the layout.

The server puts itself on the network as _flit._tcp, so a client with no
address of its own goes looking for one, and flit discover shows what is
out there.
`

func main() {
	if len(os.Args) < 2 {
		if err := runApp(nil); err != nil {
			fmt.Fprintln(os.Stderr, "flit:", err)
			os.Exit(1)
		}
		return
	}
	// Uma opcao no lugar do comando quer dizer o programa em si: "flit -c x"
	// e o mesmo que "flit app -c x", e nao um comando que nao existe.
	if strings.HasPrefix(os.Args[1], "-") {
		if err := runApp(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "flit:", err)
			os.Exit(1)
		}
		return
	}

	var err error
	switch os.Args[1] {
	case "app":
		err = runApp(os.Args[2:])
	case "server":
		err = runServer(os.Args[2:])
	case "client":
		err = runClient(os.Args[2:])
	case "config", "configurar", "ui":
		err = runConfig(os.Args[2:])
	case "servico", "service":
		err = runServico(os.Args[2:])
	case "discover":
		err = runDiscover(os.Args[2:])
	case "trust":
		err = runTrust()
	case "keygen":
		err = runKeygen(os.Args[2:])
	case "doctor":
		err = runDoctor(os.Args[2:])
	case "version":
		fmt.Println("flit", version())
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "flit: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "flit:", err)
		os.Exit(1)
	}
}

func runServer(args []string) error {
	fs := flag.NewFlagSet("server", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file (default: ./flit.yaml, then the user config dir)")
	name := fs.String("name", "", "name of this screen in the layout (default: the hostname)")
	listen := fs.String("listen", "", "address to listen on (default: :"+config.DefaultPort+")")
	edge := fs.Duration("edge-delay", -1, "how long the pointer must rest against an edge before it crosses")
	logTo := fs.String("log", "", "append the log to this file instead of the terminal")
	inTray := fs.Bool("tray", false, "sit in the notification area, with a menu to quit")
	verbose := fs.Bool("v", false, "log every crossing in detail")
	fs.Parse(args)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	if *name != "" {
		cfg.Name = *name
	}
	secret, err := cfg.ResolveSecret()
	if err != nil {
		return err
	}
	screen := cfg.ScreenName()
	l, err := cfg.Layout(screen)
	if err != nil {
		return err
	}
	if len(l.Names()) < 2 {
		return errors.New("the layout has only this machine in it: describe the neighbours under server.screens")
	}

	lock, err := config.ParseHotkey(cfg.Server.LockHotkey)
	if err != nil {
		return err
	}
	// The way back from a client that froze, so an unset value still has one.
	homeKeys := cfg.Server.HomeHotkey
	if homeKeys == "" {
		homeKeys = "ctrl+alt+f12"
	}
	home, err := config.ParseHotkey(homeKeys)
	if err != nil {
		return err
	}

	logger, closeLog, err := newLogger(*verbose, *logTo)
	if err != nil {
		return err
	}
	defer closeLog()

	opts := server.Options{
		Name:            screen,
		Listen:          listenAddr(*listen, cfg.Server.Listen),
		Secret:          secret,
		EdgeDelay:       cfg.Server.EdgeDelay.Or(0),
		SwitchWhileHeld: cfg.Server.SwitchWhileHeld,
		LockHotkey:      lock,
		HomeHotkey:      home,
		Advertise:       cfg.Server.Advertises(),
		Version:         version(),
		Log:             logger,
	}
	if *edge >= 0 {
		opts.EdgeDelay = *edge
	}
	srv, err := server.New(l, opts)
	if err != nil {
		return err
	}
	ctx, stop := signals()
	defer stop()
	if *inTray {
		return withTray(ctx, "flit servidor: "+screen, *cfgPath, srv.Run)
	}
	return srv.Run(ctx)
}

func runClient(args []string) error {
	fs := flag.NewFlagSet("client", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file (default: ./flit.yaml, then the user config dir)")
	name := fs.String("name", "", "name of this screen in the layout (default: the hostname)")
	connect := fs.String("connect", "", "address of the server, host or host:port, or auto to look on the network")
	from := fs.String("server", "", "name of the server to look for, when several answer")
	logTo := fs.String("log", "", "append the log to this file instead of the terminal")
	inTray := fs.Bool("tray", false, "sit in the notification area, with a menu to quit")
	verbose := fs.Bool("v", false, "log every message in detail")
	fs.Parse(args)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	if *name != "" {
		cfg.Name = *name
	}
	addr := *connect
	if addr == "" {
		addr = cfg.Client.Connect
	}
	server := *from
	if server == "" {
		server = cfg.Client.Server
	}
	secret, err := cfg.ResolveSecret()
	if err != nil {
		return err
	}
	swaps, err := cfg.Client.Swaps()
	if err != nil {
		return err
	}
	logger, closeLog, err := newLogger(*verbose, *logTo)
	if err != nil {
		return err
	}
	defer closeLog()

	c, err := client.New(client.Options{
		Name:      cfg.ScreenName(),
		Connect:   dialAddr(addr),
		Server:    server,
		Secret:    secret,
		Reconnect: cfg.Client.Reconnect.Or(2 * time.Second),
		Swaps:     swaps,
		Version:   version(),
		Log:       logger,
	})
	if err != nil {
		return err
	}
	ctx, stop := signals()
	defer stop()
	if *inTray {
		return withTray(ctx, "flit cliente: "+cfg.ScreenName(), *cfgPath, c.Run)
	}
	return c.Run(ctx)
}

// app is flit running as a program rather than as a command: it keeps the
// keyboard working in the background and lets the window come and go.
type app struct {
	path string
	log  *slog.Logger
	ctx  context.Context

	mu    sync.Mutex
	stop  context.CancelFunc
	cli   *client.Client
	srv   *server.Server
	aviso atomic.Value
}

// avisoAtual is what is wrong that the person should know about.
func (a *app) avisoAtual() string {
	if v, ok := a.aviso.Load().(string); ok {
		return v
	}
	return ""
}

// vigiarOutrosServidores keeps an eye out for a second server on the network.
// Two of them means two machines each think they own the keyboard, and the
// clients will follow whichever they found first.
func (a *app) vigiarOutrosServidores(ctx context.Context, eu string) {
	for {
		outros, _ := mdns.Browse(ctx, 2*time.Second, nil)
		var nomes []string
		for _, s := range outros {
			if s.Instance != eu {
				nomes = append(nomes, s.Instance+" ("+s.Addr()+")")
			}
		}
		if len(nomes) > 0 {
			a.aviso.Store("Já existe outro servidor na rede: " + strings.Join(nomes, ", "))
		} else {
			a.aviso.Store("")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Second):
		}
	}
}

// arranjo is what a client knows of the layout: whatever the server told it.
func (a *app) arranjo() string {
	a.mu.Lock()
	cli := a.cli
	a.mu.Unlock()
	if cli == nil {
		return ""
	}
	return cli.Arranjo()
}

func (a *app) conectadas() []string {
	a.mu.Lock()
	srv := a.srv
	a.mu.Unlock()
	if srv == nil {
		return nil
	}
	return srv.Conectadas()
}

// estado is the line the window shows about what is going on.
func (a *app) estado() string {
	a.mu.Lock()
	cli, srv := a.cli, a.srv
	a.mu.Unlock()
	switch {
	case srv != nil:
		return srv.Status()
	case cli != nil:
		return cli.Status()
	}
	return "iniciando"
}

// restart reads the settings again and swaps whatever was running for what
// they now say. Saving in the window is all it takes.
func (a *app) restart() {
	a.mu.Lock()
	if a.stop != nil {
		a.stop()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.stop = cancel
	a.mu.Unlock()
	go func() {
		if err := a.run(ctx); err != nil && ctx.Err() == nil {
			a.log.Error("parou", "err", err)
		}
	}()
}

func (a *app) run(ctx context.Context) error {
	cfg, err := config.Load(a.path)
	if err != nil {
		return err
	}
	secret, err := cfg.ResolveSecret()
	if err != nil {
		return err
	}
	screen := cfg.ScreenName()
	if cfg.EhServidor() {
		l, err := cfg.Layout(screen)
		if err != nil {
			return err
		}
		lock, err := config.ParseHotkey(cfg.Server.LockHotkey)
		if err != nil {
			return err
		}
		home, err := config.ParseHotkey(orElse(cfg.Server.HomeHotkey, "ctrl+alt+f12"))
		if err != nil {
			return err
		}
		srv, err := server.New(l, server.Options{
			Name:            screen,
			Listen:          listenAddr("", cfg.Server.Listen),
			Secret:          secret,
			EdgeDelay:       cfg.Server.EdgeDelay.Or(0),
			SwitchWhileHeld: cfg.Server.SwitchWhileHeld,
			LockHotkey:      lock,
			HomeHotkey:      home,
			Advertise:       cfg.Server.Advertises(),
			Version:         version(),
			Log:             a.log,
			OnLayout:        a.guardarArranjo,
		})
		if err != nil {
			return err
		}
		a.mu.Lock()
		a.srv, a.cli = srv, nil
		a.mu.Unlock()
		go a.vigiarOutrosServidores(ctx, screen)
		return srv.Run(ctx)
	}

	swaps, err := cfg.Client.Swaps()
	if err != nil {
		return err
	}
	c, err := client.New(client.Options{
		Name:      screen,
		Connect:   dialAddr(cfg.Client.Connect),
		Server:    cfg.Client.Server,
		Secret:    secret,
		Reconnect: cfg.Client.Reconnect.Or(2 * time.Second),
		Swaps:     swaps,
		Version:   version(),
		Log:       a.log,
	})
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.cli, a.srv = c, nil
	a.mu.Unlock()
	return c.Run(ctx)
}

// guardarArranjo writes down a place given to a machine that turned up on its
// own, so it is still there next time.
func (a *app) guardarArranjo(telas map[string]map[string]string) {
	cfg, err := config.Load(a.path)
	if err != nil {
		a.log.Error("não consegui reler a configuração", "err", err)
		return
	}
	cfg.Server.Screens = telas
	if err := cfg.Save(a.path); err != nil {
		a.log.Error("não consegui guardar o arranjo", "err", err)
	}
}

func orElse(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

// runApp is what a double click does: the window opens, the icon sits in the
// notification area, and the keyboard starts working.
func runApp(args []string) error {
	fs := flag.NewFlagSet("app", flag.ExitOnError)
	cfgPath := fs.String("c", "", "arquivo de configuração")
	quieto := fs.Bool("background", false, "subir sem abrir a janela")
	fs.Parse(args)

	path := *cfgPath
	if path == "" {
		path = config.Find()
	}
	destinoLog := filepath.Join(filepath.Dir(config.Expand(path)), "flit.log")
	if cfg, err := config.Load(path); err == nil {
		destinoLog = cfg.LogPath()
	}
	log, closeLog, err := newLogger(false, destinoLog)
	if err != nil {
		return err
	}
	defer closeLog()

	ctx, stop := signals()
	defer stop()

	// Um flit por maquina. Um flit aberto com a configuracao que estava ao
	// lado dele assume o lugar do que ja estava rodando; um aberto sem nada
	// so pede ao outro que mostre a janela.
	if len(args) > 0 || path != config.DefaultConfigFile() {
		tray.PedirSaida(5 * time.Second)
	} else if tray.JaExiste() {
		return nil
	}

	gui.Versao = version()
	a := &app{path: path, log: log, ctx: ctx}
	gui.Estado = a.estado
	gui.Arranjo = a.arranjo
	gui.Conectadas = a.conectadas
	gui.Aviso = a.avisoAtual
	a.restart()

	abrir := func() {
		if err := gui.Open(ctx, path, a.restart); err != nil {
			log.Error("janela", "err", err)
		}
	}
	if !*quieto {
		go abrir()
	}
	return tray.Run(ctx, "flit", tray.Item{Label: "Configurar as telas", Do: abrir})
}

// runConfig opens the window where the screens are arranged.
func runConfig(args []string) error {
	fs := flag.NewFlagSet("config", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file to edit (default: the usual places)")
	fs.Parse(args)

	gui.Versao = version()
	ctx, stop := signals()
	defer stop()
	return gui.Open(ctx, *cfgPath, nil)
}

// withTray keeps the work running in the background while an icon sits in the
// notification area. Choosing to quit there stops the work; the work ending on
// its own takes the icon down.
func withTray(ctx context.Context, tip, cfgPath string, work func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errc := make(chan error, 1)
	go func() {
		errc <- work(ctx)
		cancel()
	}()

	configurar := tray.Item{Label: "Configurar as telas", Do: func() {
		if err := gui.Open(ctx, cfgPath, nil); err != nil {
			fmt.Fprintln(os.Stderr, "flit:", err)
		}
	}}
	if err := tray.Run(ctx, tip, configurar); err != nil {
		fmt.Fprintln(os.Stderr, "flit:", err)
		return <-errc
	}
	cancel()
	select {
	case err := <-errc:
		return err
	case <-time.After(3 * time.Second):
		return nil
	}
}

func runDiscover(args []string) error {
	fs := flag.NewFlagSet("discover", flag.ExitOnError)
	wait := fs.Duration("wait", 2*time.Second, "how long to listen for answers")
	verbose := fs.Bool("v", false, "say which interfaces the question went out of")
	fs.Parse(args)

	ctx, stop := signals()
	defer stop()

	log, _, err := newLogger(*verbose, "")
	if err != nil {
		return err
	}
	found, err := mdns.Browse(ctx, *wait, log)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		fmt.Println("no flit server answered on this network")
		return nil
	}
	for _, s := range found {
		fmt.Printf("%-16s %-22s %s\n", s.Instance, s.Addr(), s.Text["screens"])
	}
	return nil
}

// runTrust asks the operating system for permission to read and post input,
// raising its dialog even with nobody at a terminal. That is what lets the
// question be put on screen from an install running somewhere else.
func runTrust() error {
	if platform.Trusted(true) {
		fmt.Println("flit is already trusted to read and post input")
		return nil
	}
	fmt.Println("asked for permission. Allow flit under System Settings >")
	fmt.Println("Privacy & Security > Accessibility, and it starts working on its own.")
	return nil
}

func runKeygen(args []string) error {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	out := fs.String("o", config.DefaultSecretFile(), "where to write the secret")
	force := fs.Bool("f", false, "overwrite a secret that is already there")
	fs.Parse(args)

	path := config.Expand(*out)
	if _, err := os.Stat(path); err == nil && !*force {
		return fmt.Errorf("%s already exists, pass -f to replace it", path)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	secret := base64.RawStdEncoding.EncodeToString(key) + "\n"
	if err := os.WriteFile(path, []byte(secret), 0o600); err != nil {
		return err
	}
	fmt.Printf("wrote %s\ncopy this same file to every machine, or export it as FLIT_SECRET\n", path)
	return nil
}

func runDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file")
	fs.Parse(args)

	fmt.Printf("flit    %s on %s/%s\n", version(), runtime.GOOS, runtime.GOARCH)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Println("config  BROKEN:", err)
		return nil
	}
	fmt.Println("screen ", cfg.ScreenName())

	if _, err := cfg.ResolveSecret(); err != nil {
		fmt.Println("secret  MISSING:", err)
	} else {
		fmt.Println("secret  found")
	}

	if len(cfg.Server.Screens) > 0 {
		if l, err := cfg.Layout(cfg.ScreenName()); err != nil {
			fmt.Println("layout  BROKEN:", err)
		} else {
			fmt.Println("layout ", strings.Join(l.Names(), " "))
			for _, n := range l.Names() {
				for side, to := range l.Links(n) {
					fmt.Printf("        %s %s of %s\n", to, side, n)
				}
			}
		}
	}

	// Asking here is on purpose: doctor is the command a person runs when
	// something is wrong, so this is where the dialog belongs.
	if !platform.Trusted(platform.Interactive()) {
		fmt.Println("input   NOT ALLOWED: open System Settings > Privacy & Security >")
		fmt.Println("        Accessibility, remove any older flit entry with the minus")
		fmt.Println("        button, then add this binary and switch it on")
		return nil
	}
	in, err := platform.NewInjector()
	if err != nil {
		fmt.Println("input   BROKEN:", err)
		return nil
	}
	defer in.Close()
	b := in.Bounds()
	fmt.Printf("desktop %dx%d at %d,%d\n", b.W, b.H, b.X, b.Y)
	for i, t := range platform.Monitors() {
		fmt.Printf("monitor %d: %dx%d em %d,%d\n", i+1, t.W, t.H, t.X, t.Y)
	}
	if caixa, preso := platform.Confinamento(); preso {
		fmt.Printf("cursor  PRESO por outro programa em %dx%d a partir de %d,%d\n",
			caixa.W, caixa.H, caixa.X, caixa.Y)
		fmt.Println("        enquanto isso durar, mover o ponteiro daqui não vai adiantar:")
		fmt.Println("        o sistema aceita o comando e prende o cursor mesmo assim.")
		fmt.Println("        Synergy, Barrier e afins fazem isso. Encerre o serviço deles.")
	}
	fmt.Println("input   ok")

	ctx, stop := signals()
	defer stop()
	if found, err := mdns.Browse(ctx, 2*time.Second, nil); err == nil && len(found) > 0 {
		for i, s := range found {
			label := "network"
			if i > 0 {
				label = ""
			}
			fmt.Printf("%-7s %s\n", label, s.String())
		}
	} else {
		fmt.Println("network no flit server answered")
	}
	return nil
}

func listenAddr(flagValue, cfgValue string) string {
	if flagValue != "" {
		return withPort(flagValue)
	}
	if cfgValue != "" {
		return withPort(cfgValue)
	}
	return ":" + config.DefaultPort
}

// dialAddr leaves an empty address, and the word auto, alone: both mean the
// client should look for a server on the network.
func dialAddr(addr string) string {
	if addr == "" || strings.EqualFold(addr, "auto") {
		return addr
	}
	return withPort(addr)
}

// withPort appends the default port to a bare host.
func withPort(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return addr
	}
	if strings.Count(addr, ":") == 0 {
		return addr + ":" + config.DefaultPort
	}
	return addr
}

// newLogger writes to the terminal, or to a file when one is named. Running
// with no window of its own is the normal way for this to live, and then a
// file is the only place a log can go.
func newLogger(verbose bool, path string) (*slog.Logger, func(), error) {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	var w io.Writer = os.Stderr
	closeLog := func() {}
	if path != "" {
		if dir := filepath.Dir(path); dir != "" {
			os.MkdirAll(dir, 0o755)
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return nil, nil, fmt.Errorf("cannot write the log: %w", err)
		}
		w = f
		closeLog = func() { f.Close() }
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})), closeLog, nil
}

func signals() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// versao is stamped at build time. Two machines that disagree about it are
// two machines that will disagree about other things.
var versao = ""

func version() string {
	if versao != "" {
		return versao
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
