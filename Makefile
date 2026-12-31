.PHONY: build test vet bench cover

build:
	cd cli && go build -o ../plugins/we/bin/we ./cmd/we

test:
	cd cli && go test ./...

vet:
	cd cli && go vet ./...

bench:
	cd cli && go test -run '^$$' -bench . -benchmem ./...

cover:
	cd cli && go test ./... -coverprofile=coverage.out -coverpkg=./... && go tool cover -func=coverage.out | tail -1
