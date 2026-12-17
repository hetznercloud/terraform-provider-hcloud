default: lint install generate

build:
	go build -v .

install: build
	go install -v .

lint:
	golangci-lint run --fix

generate:
	go generate ./...

TEST_ARGS ?=
TEST_PATHS ?= ./...

test:
	go test -v -timeout=30s -parallel=8 -cover $(TEST_ARGS) $(TEST_PATHS)

testacc:
	TF_ACC=1 go test -v -timeout=30m -parallel=8 -cover -coverprofile=coverage.txt -coverpkg=./... $(TEST_ARGS) $(TEST_PATHS)

.PHONY: build install lint generate test testacc
