//go:build windows

package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/edition"
	"github.com/marcelo-roman/jaywalk/internal/session"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceName = "jaywalk"

func runService(args []string) error {
	fs := flag.NewFlagSet("service", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file the worker will use")
	fs.Parse(args)

	command := "help"
	if fs.NArg() > 0 {
		command = fs.Arg(0)
	}

	if edition.Packaged() {
		return errors.New("Jaywalk from the Microsoft Store cannot be a service: use the installer")
	}
	switch command {
	case "install":
		return installService(*cfgPath)
	case "remove":
		return removeService()
	case "run":
		return svc.Run(serviceName, &service{config: *cfgPath})
	case "status":
		return serviceStatus()
	}
	fmt.Println("usage: jaywalk service install | remove | status")
	return nil
}

type service struct{ config string }

func (s *service) Execute(args []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	stop := make(chan struct{})
	go s.supervise(stop)
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	for r := range requests {
		switch r.Cmd {
		case svc.Interrogate:
			status <- r.CurrentStatus
		case svc.Stop, svc.Shutdown:
			close(stop)
			status <- svc.Status{State: svc.StopPending}
			return false, 0
		}
	}
	return false, 0
}

func (s *service) supervise(stop <-chan struct{}) {
	exe := session.Self()
	config := s.config
	if config == "" {
		config = filepath.Join(filepath.Dir(exe), "jaywalk.yaml")
	}
	var pid uint32
	var where uint32 = session.None

	for {
		select {
		case <-stop:
			session.Kill(pid)
			return
		case <-time.After(3 * time.Second):
		}

		now := session.Active()
		if now == session.None {
			continue
		}
		if pid != 0 && where == now && session.Alive(pid) {
			continue
		}
		if pid != 0 {
			session.Kill(pid)
		}
		fresh, err := session.Launch(exe, []string{"app", "-c", config, "-background"}, now, "Default")
		if err != nil {
			continue
		}
		pid, where = fresh, now
	}
}

func installService(config string) error {
	if !isAdministrator() {
		return rerunAsAdmin("service", "install", "-c", config)
	}
	exe := session.Self()
	if config == "" {
		config = filepath.Join(filepath.Dir(exe), "jaywalk.yaml")
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	if old, err := m.OpenService(serviceName); err == nil {
		old.Control(svc.Stop)
		old.Delete()
		old.Close()
		time.Sleep(time.Second)
	}
	fresh, err := m.CreateService(serviceName, exe, mgr.Config{
		DisplayName:      "Jaywalk",
		Description:      "Shares keyboard and mouse, lock screen included.",
		StartType:        mgr.StartAutomatic,
		ServiceStartName: "LocalSystem",
	}, "service", "run", "-c", config)
	if err != nil {
		return fmt.Errorf("creating the service: %w", err)
	}
	defer fresh.Close()
	if err := fresh.Start(); err != nil {
		return fmt.Errorf("starting the service: %w", err)
	}
	fmt.Println("service installed and running")
	return nil
}

func removeService() error {
	if !isAdministrator() {
		return rerunAsAdmin("service", "remove")
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		fmt.Println("the service is not installed")
		return nil
	}
	defer s.Close()
	s.Control(svc.Stop)
	time.Sleep(time.Second)
	if err := s.Delete(); err != nil {
		return err
	}
	fmt.Println("service removed")
	return nil
}

func serviceStatus() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		fmt.Println("service: not installed")
		return nil
	}
	defer s.Close()
	st, err := s.Query()
	if err != nil {
		return err
	}
	fmt.Printf("service: state %d, pid %d\n", st.State, st.ProcessId)
	return nil
}

func isAdministrator() bool {
	var sid *windows.SID
	if err := windows.AllocateAndInitializeSid(&windows.SECURITY_NT_AUTHORITY, 2,
		windows.SECURITY_BUILTIN_DOMAIN_RID, windows.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0, &sid); err != nil {
		return false
	}
	defer windows.FreeSid(sid)
	member, err := windows.Token(0).IsMember(sid)
	return err == nil && member
}

func rerunAsAdmin(args ...string) error {
	exe := session.Self()
	line := ""
	for _, a := range args {
		if a == "" {
			continue
		}
		if line != "" {
			line += " "
		}
		line += windows.EscapeArg(a)
	}
	err := windows.ShellExecute(0,
		windows.StringToUTF16Ptr("runas"),
		windows.StringToUTF16Ptr(exe),
		windows.StringToUTF16Ptr(line),
		nil, 0)
	if err != nil {
		return fmt.Errorf("this needs an administrator and asking for one failed: %w", err)
	}
	fmt.Println("administrator request sent")
	return nil
}
