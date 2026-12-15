
.PHONY: all
all: format test build  ## Runs: Format, Test, and Build

.PHONY: format
format:  ## Format Go Code
		go fmt ./...

.PHONY: test
test:  ## Run Ginkgo tests
		go run github.com/onsi/ginkgo/v2/ginkgo -v -r --randomize-suites --randomize-all -race

.PHONY: ci
ci: test  ## Run CI tests

.PHONY: build
build: ## Build
		go build ./...

.PHONY: help
help:  ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)