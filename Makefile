.PHONY: deps proto test vet fmt build run tidy clean

export PATH := $(PATH):$(shell go env GOPATH)/bin

deps:
	go mod tidy
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

proto:
	bash scripts/gen-proto.sh

tidy:
	go mod tidy

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './gen/*')

build:
	mkdir -p bin
	go build -o bin/gateway ./cmd/gateway
	go build -o bin/identity ./cmd/identity
	go build -o bin/profile ./cmd/profile
	go build -o bin/post ./cmd/post
	go build -o bin/social ./cmd/social
	go build -o bin/feed ./cmd/feed

run: build
	bash scripts/run-local.sh

clean:
	rm -rf bin
