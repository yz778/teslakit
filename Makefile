.PHONY: build test test-coverage test-short test-integration test-unit docker clean

BUILD_OUTPUT=dist/teslakit
DOCKER_BUILD_CMD=docker build -t teslakit .

build:
	rm -f $(BUILD_OUTPUT)
	CGO_ENABLED=0 GOOS=$(shell go env GOOS) GOARCH=$(shell go env GOARCH) go build -o $(BUILD_OUTPUT)

test:
	go test -v ./...

fmt:
	go fmt ./...

docker:
	$(DOCKER_BUILD_CMD)

dockerpush:
	DOCKER_HOST=ssh://vostro430 $(DOCKER_BUILD_CMD)
	touch dist/compose/.down
	sleep 1
	touch dist/compose/.up

clean:
	rm -f $(BUILD_OUTPUT)
