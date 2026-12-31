# Values of this computer. See .env.example.
-include .env

BIN := jaywalk
DIST := dist

VERSION := $(shell date +%Y.%m.%d-%H%M)

.PHONY: build dev mac windows install install-windows install-windows-clean restore-windows host install-remote install-remote-clean restore-remote test vet lint check sbom dist clean

build:
	go build -o $(BIN) ./cmd/jaywalk

# Stamped with a version so two machines can be told apart at a glance, and
# built for the window subsystem so it does not flash a console. The installer
# comes from scripts/build-installer.ps1, on Windows.
WINRES := go run github.com/tc-hib/go-winres@v0.3.3
ARCH ?= amd64

windows:
	mkdir -p $(DIST)
	$(WINRES) simply --arch $(ARCH) --out cmd/jaywalk/rsrc --icon installer/jaywalk.ico --manifest gui --product-name Jaywalk --product-version $(VERSION)
	$(WINRES) make --arch $(ARCH) --in installer/input.winres.json --out cmd/jaywalk-input/rsrc
	GOOS=windows GOARCH=$(ARCH) go build -ldflags "-H=windowsgui -X main.stamped=$(VERSION)" -o $(DIST)/jaywalk.exe ./cmd/jaywalk
	GOOS=windows GOARCH=$(ARCH) go build -ldflags "-H=windowsgui" -o $(DIST)/jaywalk-input.exe ./cmd/jaywalk-input
	@echo "version $(VERSION)"

# Tests of a change without waiting for a release. See docs/development.md.
install:
	@case $$(uname -s) in Darwin) $(MAKE) mac ;; *) $(MAKE) build ;; esac
	mkdir -p $(HOME)/.local/bin
	cp $(BIN) $(HOME)/.local/bin/.$(BIN).new
	mv -f $(HOME)/.local/bin/.$(BIN).new $(HOME)/.local/bin/$(BIN)

# "clean" opens Jaywalk as on a new machine, and "restore" returns the settings.
HERE = powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$$(wslpath -w scripts/dev-install.ps1)" -From "$$(wslpath -w $(DIST))" -Settings
THERE = ssh $$host powershell -NoProfile -ExecutionPolicy Bypass -File dev-install.ps1 -Settings

install-windows: windows
	$(HERE) Keep

install-windows-clean: windows
	$(HERE) New

restore-windows:
	mkdir -p $(DIST)
	$(HERE) Back

host:
	@[ -n "$(HOST)" ] || { echo "HOST is missing: put it in .env, or run make $(MAKECMDGOALS) HOST=user@machine"; exit 2; }

install-remote: host windows
	@for host in $(HOST); do scp -q $(DIST)/jaywalk.exe $(DIST)/jaywalk-input.exe scripts/dev-install.ps1 $$host: && $(THERE) Keep || exit 1; done

install-remote-clean: host windows
	@for host in $(HOST); do scp -q $(DIST)/jaywalk.exe $(DIST)/jaywalk-input.exe scripts/dev-install.ps1 $$host: && $(THERE) New || exit 1; done

restore-remote: host
	@for host in $(HOST); do scp -q scripts/dev-install.ps1 $$host: && $(THERE) Back || exit 1; done

# The build VS Code attaches to. Two things matter and neither is the speed:
# the path is fixed, so the debugger never runs a throwaway binary out of the
# temp dir, and the signature comes from a named identity instead of ad-hoc.
# With `-s -` the requirement the system stores is the hash of the file, so
# every rebuild is a stranger and Accessibility has to be granted again. With a
# self-signed certificate the requirement is the identifier plus the leaf, and
# one grant lasts. Make the certificate once, in Keychain Access > Certificate
# Assistant > Create a Certificate, as a self-signed code signing certificate,
# then build with JAYWALK_SIGN set to its name.
JAYWALK_SIGN ?= -

dev:
	CGO_ENABLED=1 go build -gcflags "all=-N -l" -o jaywalk-dev ./cmd/jaywalk
	codesign -f -s "$(JAYWALK_SIGN)" --identifier com.criarch.jaywalk jaywalk-dev

# macOS needs cgo, so this one only runs on the Mac itself. The identifier is
# pinned because the Accessibility permission is bound to the signature: with a
# stable name the entry in System Settings at least stays recognisable, and a
# replaced binary always has to be granted again.
mac:
	CGO_ENABLED=1 go build -o $(BIN) ./cmd/jaywalk
	codesign -f -s - --identifier com.criarch.jaywalk $(BIN)
	@echo
	@echo "installed nothing yet. To finish:"
	@echo "  install -m 0755 $(BIN) /opt/homebrew/bin/jaywalk"
	@echo "  then in System Settings > Privacy & Security > Accessibility,"
	@echo "  remove the old Jaywalk entry and add /opt/homebrew/bin/jaywalk again."

test:
	go test -race ./...

# The two unsafe.Pointer reports on Windows are the documented way to read a
# hook argument the OS owns, so that one check is off there.
vet:
	go vet ./...
	GOOS=windows go vet -unsafeptr=false ./...

# The same checks as the CI. The tools come from:
#   go install honnef.co/go/tools/cmd/staticcheck@latest
#   go install golang.org/x/vuln/cmd/govulncheck@latest
#   go install github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@latest
lint:
	@left=$$(gofmt -l cmd internal); [ -z "$$left" ] || { echo "$$left"; exit 1; }
	for os in linux windows darwin; do GOOS=$$os CGO_ENABLED=0 staticcheck ./... || exit 1; done
	for os in linux windows darwin; do GOOS=$$os CGO_ENABLED=0 govulncheck ./... || exit 1; done

check: vet lint test

# What the program for Windows is made of, in CycloneDX.
sbom:
	mkdir -p $(DIST)
	GOOS=windows GOARCH=amd64 cyclonedx-gomod app -json -licenses -assert-licenses -std -main cmd/jaywalk -output $(DIST)/sbom.cdx.json .

dist:
	mkdir -p $(DIST)
	GOOS=windows GOARCH=amd64 go build -o $(DIST)/$(BIN)-windows-amd64.exe ./cmd/jaywalk
	GOOS=windows GOARCH=arm64 go build -o $(DIST)/$(BIN)-windows-arm64.exe ./cmd/jaywalk
	@echo "macOS needs cgo, so build it on the Mac itself:"
	@echo "  CGO_ENABLED=1 go build -o $(DIST)/$(BIN)-darwin ./cmd/jaywalk"

clean:
	rm -rf $(BIN) $(DIST)
