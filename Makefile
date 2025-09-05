.PHONY: fmt test build vet

GO ?= go

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test ./... -v

build:
	$(GO) build ./...
