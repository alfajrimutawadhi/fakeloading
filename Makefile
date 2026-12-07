BINARY := fakeloading
BIN_DIR := bin

# Windows-aware naming and cleanup (works with GNU make under cmd or sh).
ifeq ($(OS),Windows_NT)
EXE_EXT   := .exe
CLEAN_CMD := cmd /c "rd /s /q $(BIN_DIR)"
else
EXE_EXT   :=
CLEAN_CMD := rm -rf $(BIN_DIR)
endif

# Version from git tags (falls back to the short commit hash, then "dev").
# The 2>&1 capture keeps git errors off the console; firstword keeps only the
# version token so error messages ("fatal: ...") are detected and discarded.
ifneq ($(wildcard .git),)
GIT_VERSION := $(firstword $(shell git describe --tags --abbrev=0 --always 2>&1))
else
GIT_VERSION := fatal:
endif
ifneq ($(findstring fatal:,$(GIT_VERSION)),)
VERSION ?= dev
else
VERSION ?= $(patsubst v%,%,$(GIT_VERSION))
endif
VERSION := $(patsubst v%,%,$(VERSION))

LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build build-one test vet clean build-all \
        build-darwin-amd64 build-darwin-arm64 \
        build-linux-amd64 build-linux-arm64 \
        build-windows-amd64 build-windows-arm64

all: build

build:
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY)$(EXE_EXT) .

# One cross-compile target. GOOS/GOARCH are passed as command-line variables to
# a recursive make invocation, which exports them into the go build environment.
# This avoids the "GOOS=x go build" env-prefix syntax, which only works in a
# POSIX shell (it fails under cmd.exe).
build-one:
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(NAME) .

build-all: build-darwin-amd64 build-darwin-arm64 build-linux-amd64 build-linux-arm64 build-windows-amd64 build-windows-arm64

build-darwin-amd64:
	$(MAKE) --no-print-directory build-one GOOS=darwin  GOARCH=amd64 NAME=$(BINARY)-darwin-amd64

build-darwin-arm64:
	$(MAKE) --no-print-directory build-one GOOS=darwin  GOARCH=arm64 NAME=$(BINARY)-darwin-arm64

build-linux-amd64:
	$(MAKE) --no-print-directory build-one GOOS=linux   GOARCH=amd64 NAME=$(BINARY)-linux-amd64

build-linux-arm64:
	$(MAKE) --no-print-directory build-one GOOS=linux   GOARCH=arm64 NAME=$(BINARY)-linux-arm64

build-windows-amd64:
	$(MAKE) --no-print-directory build-one GOOS=windows GOARCH=amd64 NAME=$(BINARY)-windows-amd64.exe

build-windows-arm64:
	$(MAKE) --no-print-directory build-one GOOS=windows GOARCH=arm64 NAME=$(BINARY)-windows-arm64.exe

test:
	go test ./...

vet:
	go vet ./...

clean:
	-$(CLEAN_CMD)
