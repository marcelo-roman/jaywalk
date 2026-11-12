//go:build windows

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

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func install(dest string) error {
	source, err := payload()
	if err != nil {
		return err
	}
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return fmt.Errorf("cannot find the user config folder")
	}
	config := filepath.Join(appdata, "flit")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(config, 0o700); err != nil {
		return err
	}

	exe := filepath.Join(dest, "flit.exe")
	if err := swapProgram(filepath.Join(source, "flit.exe"), exe); err != nil {
		return fmt.Errorf("swapping the program: %w", err)
	}
	if err := duplicate(filepath.Join(source, "secret"), filepath.Join(config, "secret")); err != nil {
		return fmt.Errorf("duplicating o secret: %w", err)
	}

	file := filepath.Join(config, "flit.yaml")
	model := filepath.Join(source, "flit.yaml")
	switch {
	case exists(model):
		if err := duplicate(model, file); err != nil {
			return fmt.Errorf("copying the configuration: %w", err)
		}
		note("configuration came with the package")
	case !exists(file):
		name := strings.ToLower(os.Getenv("COMPUTERNAME"))
		initial := fmt.Sprintf("name: %s\n\nclient:\n  connect: auto\n  reconnect: 2s\n", name)
		if err := os.WriteFile(file, []byte(initial), 0o600); err != nil {
			return fmt.Errorf("writing the configuration: %w", err)
		}
	}

	pruneOld(dest, appdata)
	shortcuts(exe, dest)
	if err := allowFirewall(exe); err != nil {
		note("firewall: " + err.Error())
	}
	return autostart(exe)
}

func swapProgram(from, to string) error {
	stop()
	waitGone(5 * time.Second)

	if err := duplicate(from, to); err == nil {
		pruneLeftovers(to)
		return nil
	}

	old := to + ".old"
	os.Remove(old)
	if err := os.Rename(to, old); err != nil && exists(to) {

		var last error
		for i := 0; i < 6; i++ {
			time.Sleep(500 * time.Millisecond)
			if last = duplicate(from, to); last == nil {
				return nil
			}
		}
		return last
	}
	if err := duplicate(from, to); err != nil {
		os.Rename(old, to)
		return err
	}
	os.Remove(old)
	return nil
}

func waitGone(limit time.Duration) {
	end := time.Now().Add(limit)
	for time.Now().Before(end) {
		cmd := exec.Command("tasklist", "/fi", "imagename eq flit.exe", "/nh")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		out, err := cmd.Output()
		if err != nil || !strings.Contains(strings.ToLower(string(out)), "flit.exe") {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func pruneLeftovers(exe string) {
	os.Remove(exe + ".antigo")
	os.Remove(exe + ".old")
}

func pruneOld(dest, appdata string) {
	startup := filepath.Join(appdata, "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
	for _, f := range []string{
		filepath.Join(dest, "flit.vbs"),
		filepath.Join(dest, "flit-cliente.vbs"),
		filepath.Join(dest, "run-server.cmd"),
		filepath.Join(startup, "flit.vbs"),
		filepath.Join(startup, "flit-cliente.vbs"),
		filepath.Join(startup, "flit servidor.lnk"),
	} {
		os.Remove(f)
	}
}

func allowFirewall(exe string) error {
	rules := strings.Join([]string{
		`netsh advfirewall firewall delete rule name="flit" | Out-Null`,
		`netsh advfirewall firewall delete rule name="flit mdns" | Out-Null`,
		fmt.Sprintf(`netsh advfirewall firewall add rule name="flit" dir=in action=allow program="%s" enable=yes profile=any | Out-Null`, exe),
		fmt.Sprintf(`netsh advfirewall firewall add rule name="flit mdns" dir=in action=allow protocol=UDP localport=5353 program="%s" enable=yes profile=any | Out-Null`, exe),
	}, "; ")

	verb := utf16("runas")
	file := utf16("powershell.exe")
	args := utf16(`-NoProfile -NonInteractive -WindowStyle Hidden -Command "` + rules + `"`)
	if err := windows.ShellExecute(0, verb, file, args, nil, 0); err != nil {
		return fmt.Errorf("cannot open the firewall: %w", err)
	}
	note("firewall opened for " + exe)
	return nil
}

func shortcuts(exe, dir string) {
	appdata := os.Getenv("APPDATA")
	places := []string{
		filepath.Join(os.Getenv("USERPROFILE"), "Desktop", "flit.lnk"),
		filepath.Join(appdata, "Microsoft", "Windows", "Start Menu", "Programs", "flit.lnk"),
	}
	for _, lnk := range places {
		os.MkdirAll(filepath.Dir(lnk), 0o755)
		script := fmt.Sprintf(
			`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.WorkingDirectory='%s';$s.Description='flit';$s.Save()`,
			lnk, exe, dir)
		cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Run(); err != nil {
			note("shortcut " + lnk + ": " + err.Error())
		}
	}
}

func autostart(exe string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("registering the automatic start: %w", err)
	}
	defer k.Close()
	return k.SetStringValue("flit", `"`+exe+`" -background`)
}

func stop() {
	cmd := exec.Command("taskkill", "/f", "/im", "flit.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Run()
}

func payload() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(filepath.Dir(self), "flit")
	for _, f := range []string{"flit.exe", "secret"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			return "", fmt.Errorf("cannot find %s beside the installer.\nIt has to sit next to the flit folder.", f)
		}
	}
	return dir, nil
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func duplicate(from, to string) error {
	input, err := os.Open(from)
	if err != nil {
		return err
	}
	defer input.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, input); err != nil {
		return err
	}
	return out.Close()
}
