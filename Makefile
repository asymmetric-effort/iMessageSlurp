.PHONY: all clean lint test build e2e coverage-html setup

VERSION := $(shell cat VERSION 2>/dev/null || echo "0.0.0")
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS := -X main.Version=$(VERSION) -X main.CommitHash=$(COMMIT)
MIN_COVERAGE := 99

all: clean lint test build

clean:
	rm -rf build/ coverage.out coverage.html coverage.filtered.out

lint:
	go vet ./...
	markdownlint-cli2 "**/*.md" "#node_modules"
	checkmake --config=.checkmake.ini Makefile

test:
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	@grep -v "^github.com/asymmetric-effort/iMessageSlurp/main.go" coverage.out > coverage.filtered.out || true
	@COVERAGE=$$(go tool cover -func=coverage.filtered.out | grep total | awk '{print $$3}' | tr -d '%'); \
	echo "Total coverage: $${COVERAGE}%"; \
	COVERAGE_INT=$$(echo "$${COVERAGE}" | cut -d. -f1); \
	if [ "$${COVERAGE_INT}" -lt "$(MIN_COVERAGE)" ]; then \
		echo "FAIL: coverage $${COVERAGE}% is below minimum $(MIN_COVERAGE)%"; \
		exit 1; \
	fi
	@rm -f coverage.filtered.out

build:
	mkdir -p build/darwin,arm64
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o build/darwin,arm64/iMessageSlurp .

e2e:
	go test -v -tags=e2e ./tests/e2e/...

coverage-html:
	go tool cover -html=coverage.out -o coverage.html

setup:
	git config core.hooksPath .githooks
	@echo "Git hooks configured to use .githooks/"
