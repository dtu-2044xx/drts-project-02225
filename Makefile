default:
	@echo "Use make with one of the following commands:"
	@echo "* build - builds all packages for multiple OS and architectures"
	@echo "* build-local - builds all packages for your machine's OS and architecture"
	@echo "* build-simulator-local - builds the simulator executable for your machine's OS and architecture"
	@echo "* build-simulator - builds the simulator executable for multiple OS and architectures"
	@echo "* build-analyzer-local - builds the Analyzer executable for your machine's OS and architecture"
	@echo "* build-analyzer - builds the Analyzer executable for multiple OS and architectures"
	@echo "* test - tests all packages"
	@echo "* test-simulator - tests the simulator package"
	@echo "* test-analyzer - tests the analyzer package"

# Building
build: clean build-simulator build-analyzer
build-local: clean build-simulator-local build-analyzer-local
## Simulator
build-simulator-local:
	@echo "Building the Simulator for your machine's OS and architecture"
	go build -o ./build/simulator/ ./simulator/
build-simulator: build-simulator-linux-amd64 build-simulator-linux-arm64 build-simulator-windows-amd64 build-simulator-windows-arm64 build-simulator-macos-amd64 build-simulator-macos-arm64
build-simulator-linux-amd64:
	@echo "Building the Simulator for linux amd64"
	GOOS=linux GOARCH=amd64 go build -o ./build/simulator/linux/amd64/ ./simulator/
build-simulator-linux-arm64:
	@echo "Building the Simulator for linux arm64"
	GOOS=linux GOARCH=arm64 go build -o ./build/simulator/linux/arm64/ ./simulator/
build-simulator-windows-amd64:
	@echo "Building the Simulator for windows amd64"
	GOOS=windows GOARCH=amd64 go build -o ./build/simulator/windows/amd64/ ./simulator/
build-simulator-windows-arm64:
	@echo "Building the Simulator for windows arm64"
	GOOS=windows GOARCH=arm64 go build -o ./build/simulator/windows/arm64/ ./simulator/
build-simulator-macos-amd64:
	@echo "Building the Simulator for macos amd64"
	GOOS=darwin GOARCH=amd64 go build -o ./build/simulator/macos/amd64/ ./simulator/
build-simulator-macos-arm64:
	@echo "Building the Simulator for macos amd64"
	GOOS=darwin GOARCH=arm64 go build -o ./build/simulator/macos/arm64/ ./simulator/

## Analyzer
build-analyzer-local:
	@echo "Building the Analyzer for your machine's OS and architecture"
	go build -o ./build/analyzer/ ./analyzer/
build-analyzer: build-analyzer-linux-amd64 build-analyzer-linux-arm64 build-analyzer-windows-amd64 build-analyzer-windows-arm64 build-analyzer-macos-amd64 build-analyzer-macos-arm64
build-analyzer-linux-amd64:
	@echo "Building the Analyzer for linux amd64"
	GOOS=linux GOARCH=amd64 go build -o ./build/analyzer/linux/amd64/ ./analyzer/
build-analyzer-linux-arm64:
	@echo "Building the Analyzer for linux arm64"
	GOOS=linux GOARCH=arm64 go build -o ./build/analyzer/linux/arm64/ ./analyzer/
build-analyzer-windows-amd64:
	@echo "Building the Analyzer for windows amd64"
	GOOS=windows GOARCH=amd64 go build -o ./build/analyzer/windows/amd64/ ./analyzer/
build-analyzer-windows-arm64:
	@echo "Building the Analyzer for windows arm64"
	GOOS=windows GOARCH=arm64 go build -o ./build/analyzer/windows/arm64/ ./analyzer/
build-analyzer-macos-amd64:
	@echo "Building the Analyzer for macos amd64"
	GOOS=darwin GOARCH=amd64 go build -o ./build/analyzer/macos/amd64/ ./analyzer/
build-analyzer-macos-arm64:
	@echo "Building the Analyzer for macos amd64"
	GOOS=darwin GOARCH=arm64 go build -o ./build/analyzer/macos/arm64/ ./analyzer/

# Testing
TEST_TIMEOUT ?= 1000s  # Default timeout can be overridden by setting environment variable

test: clean test-analyzer test-simulator 

## Simulator
test-simulator:
	@echo "Testing the Simulator package with timeout $(TEST_TIMEOUT)"
	go test -v -cover -timeout=$(TEST_TIMEOUT) ./simulator/

## Analyzer
test-analyzer:
	@echo "Testing the Analyzer package with timeout $(TEST_TIMEOUT)"
	go test -v -cover -timeout=$(TEST_TIMEOUT) ./analyzer/

# Clean up
clean:
	@echo "Deleting the build output folder"
	rm -rf ./build/
	@echo "Clearing the Go test cache"
	go clean -testcache
	@echo "Deleting the results folder"
	rm -rf ./results/
	@echo "Deleting the graphs folder"
	rm -rf ./graphs/*
	touch ./graphs/.gitkeep
	@echo "Deleting the simulation logfile"
	rm -f ./sim.log