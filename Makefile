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

.PHONY: deps release

deps:
	go mod tidy

# Usage: make release VERSION=v0.1.0
release:
	@if [ -z "$(VERSION)" ]; then echo "VERSION is required, e.g. make release VERSION=v0.1.0"; exit 1; fi
	git tag $(VERSION) -m "Release $(VERSION)"
	git push origin $(VERSION)
