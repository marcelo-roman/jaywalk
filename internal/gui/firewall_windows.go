package gui

import (
	"os"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/marcelo-roman/jaywalk/internal/edition"
)

const (
	policyKey    = `SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\`
	firewallRule = "Jaywalk on the local network"
)

func Firewall() Wall {
	program, err := os.Executable()
	if err != nil || edition.Packaged() {
		return WallUnknown
	}
	if firewallIsOff() {
		return WallOpen
	}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, policyKey+"FirewallRules", registry.QUERY_VALUE)
	if err != nil {
		return WallUnknown
	}
	defer k.Close()
	names, err := k.ReadValueNames(0)
	if err != nil {
		return WallUnknown
	}
	var rules []string
	for _, name := range names {
		if text, _, err := k.GetStringValue(name); err == nil {
			rules = append(rules, text)
		}
	}
	return wallOf(rules, program)
}

func firewallIsOff() bool {
	for _, profile := range []string{"DomainProfile", "PublicProfile", "StandardProfile"} {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, policyKey+profile, registry.QUERY_VALUE)
		if err != nil {
			return false
		}
		on, _, err := k.GetIntegerValue("EnableFirewall")
		k.Close()
		if err != nil || on != 0 {
			return false
		}
	}
	return true
}

func allowInFirewall() error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	forget := `netsh advfirewall firewall delete rule name=all program="` + program + `"`
	allow := `netsh advfirewall firewall add rule name="` + firewallRule + `" dir=in action=allow enable=yes profile=any remoteip=localsubnet program="` + program + `"`
	return windows.ShellExecute(0, utf16("runas"), utf16("cmd.exe"), utf16(`/s /c "`+forget+` & `+allow+`"`), nil, windows.SW_HIDE)
}

func Address() string { return address() }
