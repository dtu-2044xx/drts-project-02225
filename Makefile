default:
	@echo "Use make with one of the following commands:"
	@echo "* build - builds all packages for multiple OS and architectures"
	@echo "* build-local - builds all packages for your machine's OS and architecture"
	@echo "* build-simulator-local - builds the simulator executable for your machine's OS and architecture"
	@echo "* build-simulator - builds the simulator executable for multiple OS and architectures"
	@echo "* build-rta-local - builds the RTA executable for your machine's OS and architecture"
	@echo "* build-rta - builds the RTA executable for multiple OS and architectures"
	@echo "* test - tests all packages"
	@echo "* test-simulator - tests the simulator package"
	@echo "* test-rta - tests the rta package"

# Building
build: clean build-simulator build-rta
build-local: clean build-simulator-local build-rta-local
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

## RTA
build-rta-local:
	@echo "Building the RTA for your machine's OS and architecture"
	go build -o ./build/rta/ ./rta/
build-rta: build-rta-linux-amd64 build-rta-linux-arm64 build-rta-windows-amd64 build-rta-windows-arm64 build-rta-macos-amd64 build-rta-macos-arm64
build-rta-linux-amd64:
	@echo "Building the RTA for linux amd64"
	GOOS=linux GOARCH=amd64 go build -o ./build/rta/linux/amd64/ ./rta/
build-rta-linux-arm64:
	@echo "Building the RTA for linux arm64"
	GOOS=linux GOARCH=arm64 go build -o ./build/rta/linux/arm64/ ./rta/
build-rta-windows-amd64:
	@echo "Building the RTA for windows amd64"
	GOOS=windows GOARCH=amd64 go build -o ./build/rta/windows/amd64/ ./rta/
build-rta-windows-arm64:
	@echo "Building the RTA for windows arm64"
	GOOS=windows GOARCH=arm64 go build -o ./build/rta/windows/arm64/ ./rta/
build-rta-macos-amd64:
	@echo "Building the RTA for macos amd64"
	GOOS=darwin GOARCH=amd64 go build -o ./build/rta/macos/amd64/ ./rta/
build-rta-macos-arm64:
	@echo "Building the RTA for macos amd64"
	GOOS=darwin GOARCH=arm64 go build -o ./build/rta/macos/arm64/ ./rta/

# Testing
TEST_TIMEOUT ?= 1000s  # Default timeout can be overridden by setting environment variable

test: clean test-rta test-simulator 

## Simulator
test-simulator:
	@echo "Testing the Simulator package with timeout $(TEST_TIMEOUT)"
	go test -v -cover -timeout=$(TEST_TIMEOUT) ./simulator/

## RTA
test-rta:
	@echo "Testing the RTA package with timeout $(TEST_TIMEOUT)"
	go test -v -cover -timeout=$(TEST_TIMEOUT) ./rta/

# Clean up
clean:
	@echo "Deleting the build output folder"
	rm -rf ./build/
	@echo "Clearing the Go test cache"
	go clean -testcache
	@echo "Deleting the results folder"
	rm -rf ./results/
	@echo "Deleting the simulation logfile"
	rm -f ./sim.log