BINARY_NAME=jiq
MAIN_PACKAGE=./go/cmd/jiq

.PHONY: build clean test run install

build:
	go build -o ${BINARY_NAME} ${MAIN_PACKAGE}

clean:
	go clean
	rm -f ${BINARY_NAME}

test:
	go test -v ./...

run: build
	./${BINARY_NAME}

install: build
	go install ${MAIN_PACKAGE}

# Development targets
dev: build
	./${BINARY_NAME} --help

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o ${BINARY_NAME}-linux-amd64 ${MAIN_PACKAGE}
	GOOS=darwin GOARCH=amd64 go build -o ${BINARY_NAME}-darwin-amd64 ${MAIN_PACKAGE}
	GOOS=windows GOARCH=amd64 go build -o ${BINARY_NAME}-windows-amd64.exe ${MAIN_PACKAGE}

# Lint and format code
fmt:
	go fmt ./go/...

lint:
	golangci-lint run ./go/...

# Clean up old structure
clean-old:
	rm -f evaluator.go parser.go printer.go processor.go file.go main.go