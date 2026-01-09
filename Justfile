# Default recipe: compile the binary
default: build

# Build the tkh binary
build:
    go build -o tkh .

# Run tests
test:
    go test ./...

# Build and run tests
all: build test

# Clean build artifacts
clean:
    rm -f tkh

# Run go mod tidy
tidy:
    go mod tidy
