.PHONY: build mkbin build-server build-ui serve run-ui lint fmt-check fmt-write test-load \
	test-unit clean help

build: build-server build-ui

mkbin:
	@mkdir -p bin
	@echo created bin directory in project root

build-server: mkbin
	@echo building server binary...
	@go build -ldflags="-s -w" -o bin/server .
	@echo finished building server binary

build-ui: mkbin
	@echo building ui binary...
	@go build -ldflags="-s -w" -o bin/ui ./cmd/ui
	@echo finished building ui binary

serve: build-server
	@./bin/server

run-ui: build-ui
	@./bin/ui

lint:
	@golangci-lint run

fmt-check:
	@gofumpt -l -extra .

fmt-write:
	@gofumpt -l -extra -w .

test-load:
	@go test -race -run TestLoad

test-unit:
	@go test ./... -count=1 -short

clean:
	@go clean
	@rm -r bin
	@echo removed bin directory

help:
	@echo ""
	@echo "  Setup:"
	@echo "    make install-deps   — Install project dependencies"
	@echo ""
	@echo "  Local Development:"
	@echo "    make serve          — Run server"
	@echo "    make run-ui         — Run UI"
	@echo "    make lint           — Run linter"
	@echo "    make fmt-check      — Check the codebases formatting"
	@echo "    make fmt-write      — Fix formatting issues"
	@echo ""
	@echo "  Builds:"
	@echo "    make build          — build the server and ui binary in bin/*"
	@echo "    make build-server   — build the server binary in bin/*"
	@echo "    make build-ui       — build the ui binary in bin/*"
	@echo "    make clean          — Remove clear cache, remove binary from $GOPATH/bin/ & $(BINDIR)"
	@echo ""
	@echo "  Tests:"
	@echo "    make test-load      — run load test"
	@echo "    make test-unit      — run unit tests"
	@echo ""
