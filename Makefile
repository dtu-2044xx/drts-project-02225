default:
	@echo "Use make with one of the following commands:"
	@echo "* test - tests all packages"
	@echo "* test-simulator - tests the simulator package"
	@echo "* test-analyzer - tests the analyzer package"
	@echo "* clean - deletes all generated files"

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
	@echo "Clearing the Go test cache"
	go clean -testcache
	@echo "Deleting the results folder"
	rm -rf ./results/
	@echo "Deleting the simulation logfile"
	rm -f ./sim.log