.PHONY: build test clean

build:
	go build -o bin/eval-forge ./...

test:
	go test ./...

clean:
	rm -rf bin/
