.PHONY: build tidy test docker-build

build:
	go build -o app .

tidy:
	go mod tidy

test:
	go test ./...

docker-build:
	docker build -t go-echo-server .
