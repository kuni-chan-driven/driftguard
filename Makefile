BINARY    := driftguard
MODULE    := github.com/driven-solutions/driftguard
VERSION   := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS   := -ldflags "-s -w -X $(MODULE)/cmd.version=$(VERSION)"
BUILD_DIR := dist

.PHONY: build test clean release lint

## build: Compile the binary to ./driftguard
build:
	go build $(LDFLAGS) -o $(BINARY) .

## test: Run unit tests
test:
	go test ./... -v -race

## lint: Run go vet
lint:
	go vet ./...

## clean: Remove build artifacts
clean:
	rm -f $(BINARY)
	rm -rf $(BUILD_DIR)

## tidy: Tidy go modules
tidy:
	go mod tidy

## release: Cross-compile for all platforms and create tarballs
release: clean
	mkdir -p $(BUILD_DIR)
	@for GOOS in linux darwin windows; do \
		for GOARCH in amd64 arm64; do \
			EXT=""; \
			if [ "$$GOOS" = "windows" ]; then EXT=".exe"; fi; \
			TARGET="$(BUILD_DIR)/$(BINARY)-$$GOOS-$$GOARCH$$EXT"; \
			echo "Building $$TARGET ..."; \
			GOOS=$$GOOS GOARCH=$$GOARCH go build $(LDFLAGS) -o $$TARGET . || exit 1; \
			ARCHIVE="$(BUILD_DIR)/$(BINARY)-$(VERSION)-$$GOOS-$$GOARCH.tar.gz"; \
			tar -czf $$ARCHIVE -C $(BUILD_DIR) $$(basename $$TARGET); \
			echo "  → $$ARCHIVE"; \
		done; \
	done
	@echo ""
	@echo "Release artifacts:"
	@ls -lh $(BUILD_DIR)/*.tar.gz

## help: Show this help
help:
	@grep -h "##" $(MAKEFILE_LIST) | grep -v "grep" | sed 's/## //'
