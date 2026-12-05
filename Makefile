BINARY_NAME=pdf-fts
BINARY_PATH=bin/$(BINARY_NAME)
BUILD_TAGS=sqlite_fts5

.PHONY: build
build:
	mkdir -p $(dir $(BINARY_PATH))
	go build -tags $(BUILD_TAGS) -o $(BINARY_PATH) ./cmd/pdf-fts

.PHONY: install
install:
	CGO_ENABLED=1 go install -tags $(BUILD_TAGS) ./cmd/pdf-fts

.PHONY: clean
clean:
	rm -f $(BINARY_PATH)
	go clean

.PHONY: test
test:
	go test -tags $(BUILD_TAGS) ./...

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build      - Build $(BINARY_PATH) with debug info"
	@echo "  clean      - Clean build artifacts"
	@echo "  test       - Run tests"
	@echo "  help       - Show this help message"
