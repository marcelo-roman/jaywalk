//go:build windows

package setup

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func Restart(role string) error {
	command := "client"
	if role == "server" {
		command = "server"
	}
	home := os.Getenv("USERPROFILE")
	if home == "" {
		return fmt.Errorf("cannot find the user folder")
	}
	dir := filepath.Join(home, "flit")
	exe := filepath.Join(dir, "flit.exe")
	if _, err := os.Stat(exe); err != nil {
		return fmt.Errorf("flit is not installed at %s", dir)
	}
	log := filepath.Join(dir, role+".log")
	vbs := filepath.Join(dir, "flit.vbs")
	script := fmt.Sprintf("CreateObject(\"WScript.Shell\").Run \"\"\"%s\"\" %s -tray -log \"\"%s\"\"\", 0, False\r\n",
		exe, command, log)
	if err := os.WriteFile(vbs, []byte(script), 0o644); err != nil {
		return err
	}
	if appdata := os.Getenv("APPDATA"); appdata != "" {
		startup := filepath.Join(appdata, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "flit.vbs")
		os.WriteFile(startup, []byte(script), 0o644)
	}
	exec.Command("taskkill", "/f", "/im", "flit.exe").Run()
	return exec.Command("wscript.exe", vbs).Start()
}
