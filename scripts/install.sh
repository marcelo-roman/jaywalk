#!/bin/sh
# Installs Jaywalk on macOS and Linux. Run it again to update.
#
#   curl -fsSL https://marceloroman.com.br/jaywalk/install.sh | sh
#
# Settings, as variables of sh:
#   JAYWALK_VERSION   a version, such as 1.0.1. Default: the latest
#   JAYWALK_FOLDER    where the program goes. Default: ~/.local/bin
set -eu

releases=${JAYWALK_RELEASES:-https://github.com/marcelo-roman/jaywalk/releases}
docs=https://github.com/marcelo-roman/jaywalk/blob/main/docs
folder=${JAYWALK_FOLDER:-$HOME/.local/bin}

fail() {
	echo "jaywalk: $*" >&2
	exit 1
}

has() { command -v "$1" >/dev/null 2>&1; }

get() { curl -fsSL --proto '=https,file' --retry 2 "$@"; }

system() {
	case $(uname -s) in
	Darwin) echo macos ;;
	Linux) echo linux ;;
	*) fail "there is no version for $(uname -s). On Windows, use install.ps1" ;;
	esac
}

processor() {
	# A shell under Rosetta says x86_64 on an Apple processor.
	if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" = 1 ]; then
		echo arm64
		return
	fi
	case $(uname -m) in
	x86_64 | amd64) echo x64 ;;
	arm64 | aarch64) echo arm64 ;;
	*) fail "there is no version for the processor $(uname -m)" ;;
	esac
}

latest() {
	page=$(get -I -o /dev/null -w '%{url_effective}' "$releases/latest") || fail "GitHub did not answer"
	echo "${page##*/v}"
}

hash_of() {
	if has sha256sum; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d ' ' -f 1
}

# Linux only lets root create the virtual mouse and keyboard.
allow_input() {
	[ ! -w /dev/uinput ] || return 0
	echo
	echo "Jaywalk needs access to /dev/uinput to control the mouse and the keyboard."
	answer=
	if has sudo && has udevadm && (: </dev/tty) 2>/dev/null; then
		echo "A udev rule gives this access to all programs of the user of the session."
		printf 'Create the rule now, with sudo? [y/N] '
		read -r answer </dev/tty || answer=
	fi
	case $answer in
	[Yy]*)
		echo 'KERNEL=="uinput", SUBSYSTEM=="misc", OPTIONS+="static_node=uinput", TAG+="uaccess"' |
			sudo tee /etc/udev/rules.d/60-jaywalk.rules >/dev/null &&
			sudo udevadm control --reload && sudo udevadm trigger --name-match=uinput ||
			echo "The rule was not created. See $docs/permissions.md#linux"
		;;
	*) echo "To give it: $docs/permissions.md#linux" ;;
	esac
}

main() {
	has curl || fail "curl is missing"
	has tar || fail "tar is missing"
	has sha256sum || has shasum || fail "sha256sum is missing"

	system=$(system)
	processor=$(processor)
	version=${JAYWALK_VERSION:-$(latest)}
	version=${version#v}
	case $version in
	[0-9]*.[0-9]*.[0-9]*) ;;
	*) fail "the latest version was not found" ;;
	esac
	file=Jaywalk-$version-$system-$processor.tar.gz

	work=$(mktemp -d)
	trap 'rm -rf "$work"' EXIT
	trap 'exit 1' HUP INT TERM

	echo "Downloading Jaywalk $version for $system $processor"
	get -o "$work/$file" "$releases/download/v$version/$file" || fail "version $version has no file for $system $processor. Other ways to install: https://github.com/marcelo-roman/jaywalk#install"
	get -o "$work/sums" "$releases/download/v$version/install-sh.sha256" || fail "the hashes of version $version were not found"
	expected=$(awk -v file="$file" '$2 == file { print $1 }' "$work/sums")
	if [ -z "$expected" ] || [ "$(hash_of "$work/$file")" != "$expected" ]; then
		fail "the file is damaged: its hash is not the published one"
	fi

	tar -xzf "$work/$file" -C "$work" jaywalk
	mkdir -p "$folder"
	# A program that is running can be replaced by another file, but not written over.
	cp "$work/jaywalk" "$folder/.jaywalk.new"
	chmod 755 "$folder/.jaywalk.new"
	updated=
	[ ! -e "$folder/jaywalk" ] || updated=yes
	mv -f "$folder/.jaywalk.new" "$folder/jaywalk"
	echo "Installed: $folder/jaywalk"

	case :$PATH: in
	*:"$folder":*)
		found=$(command -v jaywalk || true)
		[ "$found" = "$folder/jaywalk" ] || echo "Another Jaywalk comes first in the PATH: $found. Remove it."
		;;
	*)
		case ${SHELL:-} in
		*/zsh) profile="$HOME/.zshrc" ;;
		*/bash) profile="$HOME/.bashrc" ;;
		*) profile="$HOME/.profile" ;;
		esac
		echo
		echo "$folder is not in the PATH. Run this and open another terminal:"
		echo "  echo 'export PATH=\"$folder:\$PATH\"' >> $profile"
		;;
	esac

	if [ "$system" = linux ]; then
		allow_input
	else
		echo
		echo "macOS asks for a permission: System Settings > Privacy & Security > Accessibility."
		[ -z "$updated" ] || echo "After an update, remove Jaywalk from that list and add it again."
	fi

	if [ -n "$updated" ]; then
		echo
		echo "If Jaywalk is running, stop it and start it again."
		return
	fi
	echo
	echo "Next:"
	echo "  jaywalk doctor    # shows what is missing"
	echo "  jaywalk pair      # shows the code, to add this machine on the server"
	echo "  jaywalk client    # connects"
}

# On the last line, so a download that stops halfway runs nothing.
main
