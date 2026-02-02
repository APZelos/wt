.PHONY: build
build:
	go build -o bin/zw ./cmd/zw

.PHONY: test
test:
	go test -v -count=1 ./...
