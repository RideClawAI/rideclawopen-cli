.PHONY: build build-all test docs clean install deps

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

build:
	go build -ldflags "-X main.Version=$(VERSION)" -o bin/rideclaw cmd/rideclaw/main.go

build-all:
	bash scripts/build.sh $(VERSION)

test:
	go test -v ./...

docs:
	npm run generate-docs

clean:
	rm -rf bin/ dist/

install: build
	sudo mv bin/rideclaw /usr/local/bin/

deps:
	go mod download
	npm install
