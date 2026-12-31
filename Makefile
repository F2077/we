.DEFAULT_GOAL := build

EXE :=
ifeq ($(OS),Windows_NT)
EXE := .exe
endif

.PHONY: build test vet bench cover validate clean

build:
	$(MAKE) -C cli build BIN=../plugins/we/bin/we$(EXE)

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

clean:
	$(MAKE) -C cli clean
	$(MAKE) -C conformance clean
	rm -f plugins/we/bin/we plugins/we/bin/we.exe
