BINARY      := lightlaunchpad
INSTALL_DIR := $(HOME)/.local/bin
GO          ?= go

VERSION      ?= $(shell git describe --tags --exact-match 2>/dev/null | sed 's/^v//')
VERSION_CODE ?= $(shell git rev-list --count HEAD 2>/dev/null)
LDFLAGS      := -s -w
ifneq ($(VERSION),)
LDFLAGS += -X lightlaunchpad/internal/version.VersionName=$(VERSION) -X lightlaunchpad/internal/version.VersionCode=$(VERSION_CODE)
endif

.PHONY: run build build-linux install dist release test clean

run:
	$(GO) run ./cmd/lightlaunchpad

build:
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/lightlaunchpad

build-linux:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY)-linux-amd64 ./cmd/lightlaunchpad

install:
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(INSTALL_DIR)/$(BINARY) ./cmd/lightlaunchpad

dist:
	scripts/build.sh

release:
	scripts/release.sh

test:
	$(GO) test ./...

clean:
	rm -rf bin dist
