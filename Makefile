BINARY = bin/dynadnsaur
IMAGE  = dynadnsaur

.PHONY: all build test fmt vet lint docker clean

all: fmt vet test build

build:
	go build -o $(BINARY) ./cmd

test:
	go test -race ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

lint: fmt vet

docker:
	docker build -t $(IMAGE) .

clean:
	rm -rf bin/
