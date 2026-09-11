#!/bin/sh
# Builds flit on this Mac, installs it, and leaves a client config behind.
#
#   ./scripts/install-mac.sh -n mac                       # acha o servidor sozinho
#   ./scripts/install-mac.sh -n mac -s 192.168.0.50      # endereço na mão
#   ./scripts/install-mac.sh -n mac --launchd
set -e

server="auto"
name="$(hostname -s | tr '[:upper:]' '[:lower:]')"
launchd=no
prefix="/usr/local/bin"
appsup="$HOME/Library/Application Support/flit"

while [ $# -gt 0 ]; do
	case "$1" in
	-s) server="$2"; shift 2 ;;
	-n) name="$2"; shift 2 ;;
	--launchd) launchd=yes; shift ;;
	-h|--help) sed -n '2,6p' "$0"; exit 0 ;;
	*) echo "flit: opção desconhecida $1" >&2; exit 2 ;;
	esac
done

echo "==> conferindo o que precisa estar aqui"
if ! xcode-select -p >/dev/null 2>&1; then
	echo "faltam as ferramentas de linha de comando da Apple. Rode:"
	echo "  xcode-select --install"
	exit 1
fi
if ! command -v go >/dev/null 2>&1; then
	echo "falta o Go. Instale com:"
	echo "  brew install go"
	exit 1
fi

echo "==> compilando (cgo, precisa ser aqui mesmo)"
CGO_ENABLED=1 go build -o ./flit ./cmd/flit

echo "==> instalando em $prefix"
sudo install -m 0755 ./flit "$prefix/flit"

mkdir -p "$appsup"
chmod 700 "$appsup"

if [ ! -f "$appsup/flit.yaml" ]; then
	echo "==> escrevendo $appsup/flit.yaml"
	cat > "$appsup/flit.yaml" <<YAML
name: $name

client:
  connect: $server
  reconnect: 2s

  # Teclado de Mac mandando em Windows: o command vira ctrl e o ctrl vira
  # command. Comente as duas linhas se preferir as teclas como estão.
  swap_keys:
    meta: ctrl
    ctrl: meta
YAML
else
	echo "==> $appsup/flit.yaml já existe, deixei como está"
fi

if [ ! -f "$appsup/secret" ]; then
	echo
	echo "!! falta o segredo. Copie o arquivo do servidor para:"
	echo "   $appsup/secret"
	echo "   e depois: chmod 600 '$appsup/secret'"
fi

if [ "$launchd" = yes ]; then
	plist="$HOME/Library/LaunchAgents/com.flit.client.plist"
	mkdir -p "$HOME/Library/LaunchAgents"
	cat > "$plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>com.flit.client</string>
	<key>ProgramArguments</key>
	<array>
		<string>$prefix/flit</string>
		<string>client</string>
	</array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><true/>
	<key>StandardOutPath</key><string>$HOME/Library/Logs/flit.log</string>
	<key>StandardErrorPath</key><string>$HOME/Library/Logs/flit.log</string>
</dict>
</plist>
PLIST
	launchctl unload "$plist" 2>/dev/null || true
	launchctl load "$plist"
	echo "==> agente carregado, log em ~/Library/Logs/flit.log"
fi

echo
echo "==> pronto. Falta a permissão de Acessibilidade:"
echo "   Ajustes do Sistema > Privacidade e Segurança > Acessibilidade"
echo "   e marque $prefix/flit (arraste o binário para a lista)."
echo
echo "   flit doctor      # confere config, segredo e permissão"
if [ "$server" = auto ]; then
	echo "   flit discover    # mostra os servidores que responderam na rede"
	echo "   flit client      # acha o servidor sozinho"
else
	echo "   flit client      # conecta em $server"
fi
