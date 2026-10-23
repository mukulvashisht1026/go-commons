GO ?= go
.PHONY: run check build docker-build docker-run
run:
	$(GO) run ./cmd/example
check:
	$(GO) test ./...
build:
	$(GO) build -o bin/example ./cmd/example
docker-build:
	docker build -t go-commons-example .
docker-run:
	docker run --rm go-commons-example
