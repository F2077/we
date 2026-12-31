GO ?= go
EXE :=
ifeq ($(OS),Windows_NT)
EXE := .exe
endif
BIN ?= bin/we$(EXE)

.DEFAULT_GOAL := build

.PHONY: all build test vet bench cover clean

all: build

build:
	mkdir -p $(dir $(BIN))
	$(GO) build -o $(BIN) ./cmd/we

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

bench:
	$(GO) test -run '^$$' -bench . -benchmem ./...

cover:
	$(GO) test ./... -coverprofile=coverage.out -coverpkg=./... && $(GO) tool cover -func=coverage.out | tail -1

clean:
	rm -f $(BIN) coverage.out
