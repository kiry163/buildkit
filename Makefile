build:
	go build -o bin/buildkit ./main.go

install:
	go install ./...

run:
	go run ./main.go

test:
	GOTOOLCHAIN=auto go test -race -cover ./...

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

smoke-test: build
	./bin/buildkit new --name smoke-http --type http --redis --docker --makefile
	ls smoke-http/
	cd smoke-http && go test ./...
	rm -rf smoke-http/
	./bin/buildkit new --name smoke-cli --type cli --makefile
	ls smoke-cli/
	cd smoke-cli && go test ./...
	rm -rf smoke-cli/
	@echo "Smoke tests passed!"

fmt:
	go fmt ./...

clean:
	rm -rf bin/
	rm -rf coverage.out
	rm -rf smoke-http/
	rm -rf smoke-cli/

install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest

.PHONY: build install run test lint tidy smoke-test fmt clean install-tools
