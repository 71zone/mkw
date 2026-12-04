PREFIX ?= $(HOME)/.local

.PHONY: build test install
build:
	go build -o bin/mkw ./cmd/mkw

test:
	go vet ./... && go test ./...

install:
	PREFIX=$(PREFIX) ./install.sh
