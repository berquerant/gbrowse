GOMOD = go mod
GOBUILD = go build -trimpath -race -v
GOTEST = go test -cover -race

ROOT = $(shell git rev-parse --show-toplevel)
BIN = dist/gbrowse
CMD = ./cmd/gbrowse

.PHONY: $(BIN)
$(BIN):
	$(GOBUILD) -o $@ $(CMD)

.PHONY: test
test:
	$(GOTEST) ./...

.PHONY: init
init:
	$(GOMOD) tidy

.PHONY: vuln
vuln:
	go tool govulncheck ./...

.PHONY: vet
vet:
	go vet ./...
