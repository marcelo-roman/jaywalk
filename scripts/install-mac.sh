#!/bin/sh
# Builds Jaywalk on this Mac, installs it, and leaves a client config behind.
#
#   ./scripts/install-mac.sh -n mac                  # finds the server on its own
#   ./scripts/install-mac.sh -n mac -s 192.168.0.50  # address by hand
#   ./scripts/install-mac.sh -n mac --launchd
set -e

server="auto"
name="$(hostname -s | tr '[:upper:]' '[:lower:]')"
launchd=no
prefix="/usr/local/bin"
appsup="$HOME/Library/Application Support/jaywalk"

while [ $# -gt 0 ]; do
	case "$1" in
	-s) server="$2"; shift 2 ;;
	-n) name="$2"; shift 2 ;;
	--launchd) launchd=yes; shift ;;
	-h|--help) sed -n '2,6p' "$0"; exit 0 ;;
	*) echo "jaywalk: unknown option $1" >&2; exit 2 ;;
	esac
done

echo "==> checking what has to be here"
if ! xcode-select -p >/dev/null 2>&1; then
	echo "the Apple command line tools are missing. Run:"
	echo "  xcode-select --install"
	exit 1
fi
if ! command -v go >/dev/null 2>&1; then
	echo "Go is missing. Install it with:"
	echo "  brew install go"
	exit 1
fi

echo "==> building (cgo, so it has to happen here)"
CGO_ENABLED=1 go build -o ./jaywalk ./cmd/jaywalk

echo "==> installing into $prefix"
sudo install -m 0755 ./jaywalk "$prefix/jaywalk"

# It was called flit until December 2026. Two of them would fight over the input.
flit="$HOME/Library/Application Support/flit"
flit_agent="$HOME/Library/LaunchAgents/com.flit.client.plist"
if [ -f "$flit_agent" ]; then
	echo "==> stopping flit, the former name"
	launchctl unload "$flit_agent" 2>/dev/null || true
	rm "$flit_agent"
fi
if [ -d "$flit" ] && [ ! -d "$appsup" ]; then
	echo "==> copying the settings of flit"
	cp -Rp "$flit" "$appsup"
	[ ! -f "$appsup/flit.yaml" ] || mv "$appsup/flit.yaml" "$appsup/jaywalk.yaml"
fi

mkdir -p "$appsup"
chmod 700 "$appsup"

if [ ! -f "$appsup/jaywalk.yaml" ]; then
	echo "==> writing $appsup/jaywalk.yaml"
	cat > "$appsup/jaywalk.yaml" <<YAML
name: $name

client:
  connect: $server
  reconnect: 2s

  # A Mac keyboard driving Windows: command becomes ctrl and ctrl becomes
  # command. Comment both lines out to keep the keys as they are.
  swap_keys:
    meta: ctrl
    ctrl: meta
YAML
else
	echo "==> $appsup/jaywalk.yaml already exists, left alone"
fi

if [ ! -f "$appsup/secret" ]; then
	echo
	echo "!! the secret is missing. Copy the file from the server to:"
	echo "   $appsup/secret"
	echo "   then: chmod 600 '$appsup/secret'"
fi

if [ "$launchd" = yes ]; then
	plist="$HOME/Library/LaunchAgents/com.jaywalk.client.plist"
	mkdir -p "$HOME/Library/LaunchAgents"
	cat > "$plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>com.jaywalk.client</string>
	<key>ProgramArguments</key>
	<array>
		<string>$prefix/jaywalk</string>
		<string>client</string>
	</array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><true/>
	<key>StandardOutPath</key><string>$HOME/Library/Logs/jaywalk.log</string>
	<key>StandardErrorPath</key><string>$HOME/Library/Logs/jaywalk.log</string>
</dict>
</plist>
PLIST
	launchctl unload "$plist" 2>/dev/null || true
	launchctl load "$plist"
	echo "==> agent loaded, log at ~/Library/Logs/jaywalk.log"
fi

echo
echo "==> done. Accessibility is still missing:"
echo "   System Settings > Privacy & Security > Accessibility"
echo "   and switch $prefix/jaywalk on (drag the binary into the list)."
echo
echo "   jaywalk doctor      # checks config, secret and permission"
if [ "$server" = auto ]; then
	echo "   jaywalk discover    # servers that answered on the network"
	echo "   jaywalk client      # finds the server on its own"
else
	echo "   jaywalk client      # connects to $server"
fi
