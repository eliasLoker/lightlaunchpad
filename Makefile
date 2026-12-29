BINARY      := lightlaunchpad
INSTALL_DIR := $(HOME)/.local/bin
GO          ?= go

.PHONY: run build install clean

run:
	$(GO) run ./cmd/lightlaunchpad

build:
	$(GO) build -o bin/$(BINARY) ./cmd/lightlaunchpad

install:
	$(GO) build -o $(INSTALL_DIR)/$(BINARY) ./cmd/lightlaunchpad

clean:
	rm -rf bin
