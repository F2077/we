GO ?= go

.DEFAULT_GOAL := test

.PHONY: all test vet bench clean

all: test

test:
	$(GO) test -count=1 ./...

vet:
	$(GO) vet ./...

bench:
	$(GO) test -run '^$$' -bench . -benchmem ./...

clean:
	rm -f coverage.out
