.PHONY: format
format:
	gofmt -w .

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: build
build:
	go build -o bin/wt ./cmd/wt

.PHONY: test
test:
	go test -v -count=1 ./...
