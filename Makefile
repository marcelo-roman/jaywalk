BIN := flit
DIST := dist

VERSION := $(shell date +%Y.%m.%d-%H%M)

.PHONY: build dev mac windows test vet check dist clean

build:
	go build -o $(BIN) ./cmd/flit

# The Windows pair: the program itself and its installer, both stamped with the
# same version so two machines can be told apart at a glance, and both built for
# the window subsystem so neither flashes a console.
windows:
	mkdir -p $(DIST)
	GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui -X main.stamped=$(VERSION)" -o $(DIST)/flit.exe ./cmd/flit
	GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui -X main.stamped=$(VERSION)" -o $(DIST)/flit-installer.exe ./cmd/flit-installer
	@echo "version $(VERSION)"

# The build VS Code attaches to. Two things matter and neither is the speed:
# the path is fixed, so the debugger never runs a throwaway binary out of the
# temp dir, and the signature comes from a named identity instead of ad-hoc.
# With `-s -` the requirement the system stores is the hash of the file, so
# every rebuild is a stranger and Accessibility has to be granted again. With a
# self-signed certificate the requirement is the identifier plus the leaf, and
# one grant lasts. Make the certificate once, in Keychain Access > Certificate
# Assistant > Create a Certificate, as a self-signed code signing certificate,
# then build with FLIT_SIGN set to its name.
FLIT_SIGN ?= -

dev:
	CGO_ENABLED=1 go build -gcflags "all=-N -l" -o flit-dev ./cmd/flit
	codesign -f -s "$(FLIT_SIGN)" --identifier com.criarch.flit flit-dev

# macOS needs cgo, so this one only runs on the Mac itself. The identifier is
# pinned because the Accessibility permission is bound to the signature: with a
# stable name the entry in System Settings at least stays recognisable, and a
# replaced binary always has to be granted again.
mac:
	CGO_ENABLED=1 go build -o $(BIN) ./cmd/flit
	codesign -f -s - --identifier com.criarch.flit $(BIN)
	@echo
	@echo "installed nothing yet. To finish:"
	@echo "  install -m 0755 $(BIN) /opt/homebrew/bin/flit"
	@echo "  then in System Settings > Privacy & Security > Accessibility,"
	@echo "  remove the old flit entry and add /opt/homebrew/bin/flit again."

test:
	go test -race ./...

# The two unsafe.Pointer reports on Windows are the documented way to read a
# hook argument the OS owns, so that one check is off there.
vet:
	go vet ./...
	GOOS=windows go vet -unsafeptr=false ./...

check: vet test

dist:
	mkdir -p $(DIST)
	GOOS=windows GOARCH=amd64 go build -o $(DIST)/$(BIN)-windows-amd64.exe ./cmd/flit
	GOOS=windows GOARCH=arm64 go build -o $(DIST)/$(BIN)-windows-arm64.exe ./cmd/flit
	@echo "macOS needs cgo, so build it on the Mac itself:"
	@echo "  CGO_ENABLED=1 go build -o $(DIST)/$(BIN)-darwin ./cmd/flit"

clean:
	rm -rf $(BIN) $(DIST)
