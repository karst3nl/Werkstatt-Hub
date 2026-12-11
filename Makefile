GO ?= go
BINARY ?= bin/werkstatt-hub
NODE ?= node

.DEFAULT_GOAL := help
.PHONY: help run test race vet check build build-arm64 screenshots clean

help:
	@printf '%s\n' \
		'make run          Server lokal starten' \
		'make test         Go-Tests' \
		'make race         Go-Tests mit Race-Detector' \
		'make vet          go vet' \
		'make check        Vet, Dokumentationslinks und JavaScript-Syntax' \
		'make build        AMD64-Binary nach bin/werkstatt-hub' \
		'make build-arm64  ARM64-Binary für Raspberry Pi' \
		'make screenshots  Hinweise zu Screenshots' \
		'make clean        Build-Artefakte entfernen'

run:
	$(GO) run .

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

check: vet
	bash scripts/check-docs.sh
	for file in web/js/*.js; do \
		$(NODE) --check "$$file"; \
	done

build:
	mkdir -p "$(dir $(BINARY))"
	CGO_ENABLED=0 $(GO) build -trimpath -o "$(BINARY)" .

build-arm64:
	mkdir -p "$(dir $(BINARY))"
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -o "$(BINARY)-linux-arm64" .

screenshots:
	@printf 'Screenshot-Anleitung: %s\n' 'docs/screenshots.md'

clean:
	rm -rf bin dist
