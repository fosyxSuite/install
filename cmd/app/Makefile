# Bouwt de installer als statische binary voor linux, darwin en windows.
# Gebruik: make -C cmd/app build-all [VERSION=1.2.3]
VERSION ?= 0.1.0-dev
OUT ?= ../../dist
LDFLAGS = -s -w -X main.version=$(VERSION)

TARGETS = linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64 windows-arm64

.PHONY: build-all build $(TARGETS)

build-all: $(TARGETS)

# Bouwt voor het eigen systeem.
build:
	mkdir -p $(OUT)
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUT)/app .

$(TARGETS):
	mkdir -p $(OUT)
	CGO_ENABLED=0 GOOS=$(word 1,$(subst -, ,$@)) GOARCH=$(word 2,$(subst -, ,$@)) \
		go build -trimpath -ldflags "$(LDFLAGS)" \
		-o $(OUT)/app-$@$(if $(filter windows-%,$@),.exe,) .
