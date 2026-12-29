PREFIX := $(HOME)/.local
BINDIR := $(PREFIX)/bin
BINARY := ate
DISTDIR := dist
RELEASE := $(DISTDIR)/ate-linux-amd64

.PHONY: build install release checksums test

build:
	go build -o $(BINARY) .

install: build
	mkdir -p $(BINDIR)
	install -m 0755 $(BINARY) $(BINDIR)/$(BINARY)

release:
	mkdir -p $(DISTDIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(RELEASE) .
	cp LICENSE $(DISTDIR)/LICENSE
	cp NOTICE $(DISTDIR)/NOTICE
	cd $(DISTDIR) && sha256sum ate-linux-amd64 LICENSE NOTICE > ate-linux-amd64.sha256

checksums: release
	cd $(DISTDIR) && sha256sum -c ate-linux-amd64.sha256

test:
	go test ./...
