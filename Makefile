BINARY_NAME=bin/jiq
MAIN_PACKAGE=./cmd/jiq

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


# Lint and format code
fmt:
	go fmt .

lint:
	golangci-lint run .

# Clean up old structure
clean-old:
	rm -f evaluator.go parser.go printer.go processor.go file.go main.go