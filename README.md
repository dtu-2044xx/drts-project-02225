<!-- @format -->

# 02225 DRTS-Exercise

This exercise implements a Very Simple Simulator (VSS) and a basic Response Time Analysis (RTA) tool for rate-monotonic scheduling. Written in Go for its concurrency and efficiency, the code reads an input file containing task sets with constraints.

VSS: Simulates task execution, computing the Worst-Case Response Time (WCRT) for each task. It supports random execution times between BCET and WCET or uses WCET exclusively.

RTA: Determines task schedulability using a mathematical formula, always assuming WCET.

Both tools help estimate whether task deadlines are met by comparing WCRT to deadlines

## Table of Contents

- [Building and Testing](#building-and-testing-the-programs)
  - [Requirements](#requirements)
  - [Makefile Commands](#makefile-commands)
- [Running the Programs](#running-the-programs)
  - [Response Time Analyzer (RTA)](#response-time-analyzer-rta)
  - [Very Simple Simulator (VSS)](#very-simple-simulator-vss)
- [Repo Setup](#repo-setup)
  - [Git Configuration](#git-configuration)
  - [Docker Desktop Installation](#docker-desktop-installation)
  - [VS Code Setup](#vs-code-setup)

## Building and testing the programs

The project requires [Go](https://go.dev/) version 1.24.0 to be installed on your machine in order to build and test it.

A [Makefile](./Makefile) has been given that includes commands for building and testing the RTA and Simulator programs. Simply executing `make` will give a list of available commands.

To build both executables for your local machine's OS and architecture: `make build-local`. The executables can be found in the `build` folder at the root of the project.

To test both programs: `make test`, which runs our testing suite that checks the output of our programs against task lists with a known scheduability.

## Running the programs

### Response Time Analysator (RTA)

The command line use of the RTA executable is as follows: `rta <path to csv file>`. The inout csv files can be found in the `task-specifications` folder. The RTA program needs the path to the csv file containing the task list it needs to analyze. The output is a boolean that indicates if the task list is schedulable or not.

### Very Simple Simulator (VSS)

The command line use of the Simulator executable is as follows: `simulator <path to csv file>`. The Simulator program needs the path to the csv file containing the task list it needs to simulate. The output is a list showing the task names, their WCRT and whether or not they had a deadline miss. After the simulator finishes, a plotter tool automatically generates a bar chart and box plot of the tasks' WCRT. These files can be found in the graphs folder.

The simulator also has a variety of flags that can be seen with `simulator -h`. These flags **must** come before the path to the CSV file.

If e.g. the simulator should always give a job the task's WCET, then the command becomes `simulator -useWorstCase=true <path to csv file>`.

## Repo setup

### Git

1. `git config --local user.name "<student number>"`
2. `git config --local user.email "<student number>@student.dtu.dk"`

### Docker Desktop

Install [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/)

### VS Code

1. Install the extension `ms-vscode-remote.remote-containers`
2. When opening the repo as a workspace open the command palette and choose `Dev Containers: Reopen in Container`
