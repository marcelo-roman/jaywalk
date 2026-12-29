package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
)

const usage = `Jaywalk shares one keyboard and mouse across several machines.

usage:
  jaywalk                   opens the window and stays in the tray
  jaywalk server [-c file] [-name screen] [-listen addr] [-log file] [-tray]
  jaywalk client [-c file] [-name screen] [-connect addr|auto] [-log file] [-tray]
  jaywalk config [-c file]
  jaywalk service install   (so it keeps working on the lock screen)
  jaywalk service remove
  jaywalk pair [-c file] [-connect addr]
  jaywalk discover
  jaywalk trust
  jaywalk keygen [-o file] [-f]
  jaywalk doctor [-c file]
  jaywalk version

The server is the machine whose keyboard and mouse everybody uses. Every other
machine runs a client. The window of the server adds a machine, and jaywalk pair
accepts it on a machine with no window. Only the server needs the layout.

The server puts itself on the network as _jaywalk._tcp, so a client with no
address of its own goes looking for one, and jaywalk discover shows what is
out there.
`

func main() {
	if len(os.Args) < 2 {
		if err := runApp(nil); err != nil {
			fmt.Fprintln(os.Stderr, "jaywalk:", err)
			os.Exit(1)
		}
		return
	}

	if strings.HasPrefix(os.Args[1], "-") {
		if err := runApp(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "jaywalk:", err)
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
	case "config", "configure", "ui":
		err = runConfig(os.Args[2:])
	case "service":
		err = runService(os.Args[2:])
	case "pair":
		err = runPair(os.Args[2:])
	case "discover":
		err = runDiscover(os.Args[2:])
	case "trust":
		err = runTrust()
	case "keygen":
		err = runKeygen(os.Args[2:])
	case "doctor":
		err = runDoctor(os.Args[2:])
	case "version":
		fmt.Println("jaywalk", version())
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "jaywalk: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "jaywalk:", err)
		os.Exit(1)
	}
}

func signals() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

var stamped = ""

func version() string {
	if stamped != "" {
		return stamped
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
