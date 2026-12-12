GO := go
BIN_DIR := bin
COVERAGE := coverage.out

.DEFAULT_GOAL := check

.PHONY: fmt vet test build check coverage clean

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test -race ./...

build:
	mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN_DIR)/meshshare ./cmd/meshshare
	$(GO) build -o $(BIN_DIR)/tracker ./cmd/tracker

check: vet test build

coverage:
	$(GO) test -race -coverprofile=$(COVERAGE) ./...
	$(GO) tool cover -func=$(COVERAGE)
	$(GO) tool cover -html=$(COVERAGE) -o coverage.html

clean:
	rm -rf $(BIN_DIR)
	rm -f $(COVERAGE) coverage.html