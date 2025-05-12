# 02225 DRTS-Project - Group 27

## What's in the archive

- `.devcontainer/` - the VS Code Devcontainer
- `analyzer/` - the Analyzer Go package (source code)
- `epoch/` - the main Go program Epoch (source code)
- `plotter/` - the plotter Go package and Python scripts (source code)
- `simulator/` - the Simulator Go package (source code)
- `task-specifications/` - the test cases (input)
- `output/` - the output from the test cases
- `config.yaml` - the config file for Epoch
- `Makefile` - Makefile for running test and cleanup commands
- Remaining files are used by either Git or Go

## Run the program

The project requires [Go](https://go.dev/) version 1.24.0 and [Python](https://www.python.org/) version 3.11.2 to be installed on your machine in order to build and test it. A VS Code devcontainer is included and is instruction can be found [here](#vs-code-devcontainer). Its what we've been using during development and testing.

To run the main program (Epoch) with e.g. test case 2: `go run ./epoch/ ./task-specifications/2-small-test-case/`

The results can be found in the generated folder `results`

## Run tests

To run the tests: `make test`

## Config file

To turn on/off certain features use the [configfile](./config.yaml)

## VS Code Devcontainer

1. Install [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/)
2. Install the extension `ms-vscode-remote.remote-containers`
3. When opening the repo as a workspace open the command palette and choose `Dev Containers: Reopen in Container`
