PLATFORM=$(shell uname -s | tr '[:upper:]' '[:lower:]')
ifndef VERSION
	VERSION := $(shell git describe --tags --abbrev=0 2>/dev/null || echo dev)
endif

.PHONY: build build-server docker release check

build:
	CGO_ENABLED=0 go build -ldflags "-X github.com/moov-io/fincen.Version=$(VERSION)" -o ./bin/server github.com/moov-io/fincen/cmd/server

GOROOT_PATH=$(shell go env GOROOT)
WASM_124=$(GOROOT_PATH)/lib/wasm/wasm_exec.js
WASM_123=$(GOROOT_PATH)/misc/wasm/wasm_exec.js
TARGET_DIR=./docs/webui/assets

build-webui:
	@if [ -f "$(WASM_124)" ]; then \
		cp "$(WASM_124)" "$(TARGET_DIR)/wasm_exec.js"; \
	else \
		cp "$(WASM_123)" "$(TARGET_DIR)/wasm_exec.js"; \
	fi
	GOOS=js GOARCH=wasm go build -ldflags "-X github.com/moov-io/fincen.Version=$(VERSION)" -o $(TARGET_DIR)/fincen.wasm github.com/moov-io/fincen/docs/webui/

.PHONY: check
check:
ifeq ($(OS),Windows_NT)
	go test ./...
else
	@wget -O lint-project.sh https://raw.githubusercontent.com/moov-io/infra/master/go/lint-project.sh
	@chmod +x ./lint-project.sh
	GOOS=js GOARCH=wasm GOCYCLO_LIMIT=115 COVER_THRESHOLD=40.0 SET_GOLANGCI_LINTERS=asciicheck,bidichk,bodyclose,durationcheck,gosec,misspell,nolintlint,rowserrcheck,sqlclosecheck,unused time ./lint-project.sh
endif

.PHONY: client
client:
# Versions from https://github.com/OpenAPITools/openapi-generator/releases
	@chmod +x ./openapi-generator
	@rm -rf ./client
	OPENAPI_GENERATOR_VERSION=4.2.0 ./openapi-generator generate -i openapi.yaml -g go -o ./client
	rm -f client/go.mod client/go.sum ./client/.travis.yml
	go fmt ./...
	go build github.com/moov-io/fincen/client
	go test ./client

.PHONY: clean
clean:
	@rm -rf ./bin/ ./tmp/ coverage.txt misspell* staticcheck lint-project.sh

.PHONY: build-cli
build-cli:
	CGO_ENABLED=0 go build -ldflags "-X github.com/moov-io/fincen.Version=$(VERSION)" -o ./bin/fincen github.com/moov-io/fincen/cmd/fincen

dist: clean build build-cli
ifeq ($(OS),Windows_NT)
	CGO_ENABLED=1 GOOS=windows go build -ldflags "-X github.com/moov-io/fincen.Version=$(VERSION)" -o bin/fincen.exe github.com/moov-io/fincen/cmd/server
	CGO_ENABLED=1 GOOS=windows go build -ldflags "-X github.com/moov-io/fincen.Version=$(VERSION)" -o bin/fincen-cli.exe github.com/moov-io/fincen/cmd/fincen
else
	CGO_ENABLED=0 GOOS=$(PLATFORM) go build -ldflags "-X github.com/moov-io/fincen.Version=$(VERSION)" -o bin/fincen-$(PLATFORM)-amd64 github.com/moov-io/fincen/cmd/server
	CGO_ENABLED=0 GOOS=$(PLATFORM) go build -ldflags "-X github.com/moov-io/fincen.Version=$(VERSION)" -o bin/fincen-cli-$(PLATFORM)-amd64 github.com/moov-io/fincen/cmd/fincen
endif

dist-webui: build-webui
ifeq ($(CI),true)
	@echo "skipping wasm git commit/push in CI"
else
	git config user.name "moov-bot"
	git config user.email "oss@moov.io"
	git add ./docs/webui/assets/wasm_exec.js ./docs/webui/assets/fincen.wasm
	git commit -m "chore: updating wasm webui" || echo "No changes to commit"
	git push origin master
endif

docker: clean docker-hub

docker-hub:
	docker build --pull --build-arg VERSION=$(VERSION) -t moov/fincen:$(VERSION) -f Dockerfile .
	docker tag moov/fincen:$(VERSION) moov/fincen:latest

docker-openshift:
	docker build --pull -t quay.io/moov/fincen:$(VERSION) -f Dockerfile.openshift --build-arg VERSION=$(VERSION) .
	docker tag quay.io/moov/fincen:$(VERSION) quay.io/moov/fincen:latest

.PHONY: check-xsd

# check-xsd downloads each file in data/xsd/SHA256SUMS from the FinCEN schema URL and fails
# when a file is different from the bundled file. It uses the network. See data/xsd/README.md.
check-xsd:
	go run ./scripts/xsdcheck -dir data/xsd

.PHONY: clean-integration test-integration

clean-integration:
	docker compose -f test/integration/docker-compose.yml down -v || true

# test-integration builds the image from this checkout (tag moov/fincen:dev), starts it with
# test/integration/docker-compose.yml, and runs the tests in ./test/integration against the server.
test-integration: clean-integration
	VERSION=$(VERSION) docker compose -f test/integration/docker-compose.yml up -d --build
	FINCEN_URL=http://127.0.0.1:8206 FINCEN_ADMIN_URL=http://127.0.0.1:8207 go test -tags integration -count=1 -v ./test/integration/

release: docker AUTHORS
	go vet ./...
	go test -coverprofile=cover-$(VERSION).out ./...

release-push:
	docker push moov/fincen:$(VERSION)
	docker push moov/fincen:latest

quay-push:
	docker push quay.io/moov/fincen:$(VERSION)
	docker push quay.io/moov/fincen:latest

.PHONY: cover-test cover-web
cover-test:
	go test -coverprofile=cover.out ./...
cover-web:
	go tool cover -html=cover.out

# From https://github.com/genuinetools/img
.PHONY: AUTHORS
AUTHORS:
	@$(file >$@,# This file lists all individuals having contributed content to the repository.)
	@$(file >>$@,# For how it is generated, see `make AUTHORS`.)
	@echo "$(shell git log --format='\n%aN <%aE>' | LC_ALL=C.UTF-8 sort -uf)" >> $@

.PHONY: tagged-release
tagged-release:
	@./tagged-release.sh $(VERSION)
