//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceName = "jaywalk"

var errNoService = errors.New("the service is not part of this version: it ran the whole program as the system, from a folder that the person can write to. An old one goes away with: jaywalk service remove")

func runService(args []string) error {
	command := ""
	if len(args) > 0 {
		command = args[0]
	}
	switch command {
	case "install", "run":
		return errNoService
	case "remove":
		return removeService()
	case "status":
		return serviceStatus()
	}
	fmt.Println("usage: jaywalk service remove | status")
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
	exe, err := os.Executable()
	if err != nil {
		return err
	}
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
	err = windows.ShellExecute(0,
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
