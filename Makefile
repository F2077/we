.DEFAULT_GOAL := build

GO ?= go
HOST_OS := $(shell $(GO) env GOOS)
HOST_ARCH := $(shell $(GO) env GOARCH)
HOST_EXE := $(shell $(GO) env GOEXE)
HOST_PLATFORM := $(HOST_OS)/$(HOST_ARCH)
DEV_BIN := plugins/we/bin/we-$(HOST_OS)-$(HOST_ARCH)$(HOST_EXE)
PLATFORMS ?= linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64
SCOPE ?= user

.PHONY: build test vet bench cover validate dist install clean

build:
	$(MAKE) -C cli build BIN=../$(DEV_BIN)

test:
	$(MAKE) -C cli test
	$(MAKE) -C conformance test

vet:
	$(MAKE) -C cli vet
	$(MAKE) -C conformance vet

bench:
	$(MAKE) -C cli bench
	$(MAKE) -C conformance bench

cover:
	$(MAKE) -C cli cover

validate:
	claude plugin validate plugins/we
	claude plugin validate .

dist:
	rm -rf dist/we-plugin
	mkdir -p dist/we-plugin/bin
	cp -R plugins/we/.claude-plugin plugins/we/commands plugins/we/hooks plugins/we/skills plugins/we/workflows dist/we-plugin/
	cp .gitattributes dist/we-plugin/.gitattributes
	cp plugins/we/bin/we dist/we-plugin/bin/we
	chmod +x dist/we-plugin/bin/we
	@set -eu; \
	for platform in $(PLATFORMS); do \
	  os=$${platform%/*}; \
	  arch=$${platform#*/}; \
	  exe=; \
	  if [ "$$os" = windows ]; then exe=.exe; fi; \
	  echo "building dist/we-plugin/bin/we-$$os-$$arch$$exe"; \
	  ( cd cli && CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags "-s -w" -o "../dist/we-plugin/bin/we-$$os-$$arch$$exe" ./cmd/we ); \
	done

install:
	$(MAKE) dist PLATFORMS=$(HOST_PLATFORM)
	rm -rf dist/local
	mkdir -p dist/local/.claude-plugin dist/local/plugins
	cp -R dist/we-plugin dist/local/plugins/we
	cp scripts/local-marketplace.json dist/local/.claude-plugin/marketplace.json
	claude plugin install we --marketplace "$(CURDIR)/dist/local" --scope $(SCOPE) -y

clean:
	$(MAKE) -C cli clean
	$(MAKE) -C conformance clean
	rm -f plugins/we/bin/we-*
	rm -rf dist
