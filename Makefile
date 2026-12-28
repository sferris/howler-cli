.PHONY: all build test vet clean

all: build

build:
	go build -o howler-cli .

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -f howler-cli
