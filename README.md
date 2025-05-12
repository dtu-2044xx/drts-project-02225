<!-- @format -->

# 02225 DRTS-Project

This project focuses on the modeling, simulation, and analysis of an Advanced Driver-Assistance System (ADAS) implemented on a multicore platform using a hierarchical scheduling approach. The ADAS application has several critical functions, and they are modeled using a set of periodic tasks.
The goal is to develop tools to simulate the system’s behavior and analyze its schedulability, ensuring that all tasks meet their deadlines.

## Table of Contents

- [02225 DRTS-Project](#02225-drts-project)
  - [Table of Contents](#table-of-contents)
  - [Building and testing the programs](#building-and-testing-the-programs)
  - [Running the programs](#running-the-programs)
    - [Response Time Analysator (RTA)](#response-time-analysator-rta)
    - [Very Simple Simulator (VSS)](#very-simple-simulator-vss)
  - [Repo setup](#repo-setup)
    - [Git](#git)
    - [Docker Desktop](#docker-desktop)
    - [VS Code](#vs-code)
- [Event Driven class diagram](#event-driven-class-diagram)
- [Pseudo code](#pseudo-code)

## Building and testing the programs

The project requires [Go](https://go.dev/) version 1.24.0 to be installed on your machine in order to build and test it.

A [Makefile](./Makefile) has been given that includes commands for building and testing the RTA and Simulator programs. Simply executing `make` will give a list of available commands.

To build both executables for your local machine's OS and architecture: `make build-local`. The executables can be found in the `build` folder at the root of the project.

To test both programs: `make test`, which runs our testing suite that checks the output of our programs against task lists with a known scheduability.

## Running the programs

##

## Repo setup

### Git

1. `git config --local user.name "<student number>"`
2. `git config --local user.email "<student number>@student.dtu.dk"`

### Docker Desktop

Install [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/)

### VS Code

1. Install the extension `ms-vscode-remote.remote-containers`
2. When opening the repo as a workspace open the command palette and choose `Dev Containers: Reopen in Container`

## Suite flow

```mermaid
flowchart TD

conf[Config file]
epoch(Epoch)
epoch2(Epoch)
analyzer(Analyzer)
sim(Simulator)
plot(Plotter)
sol[Solution.csv]
report[Report.json]
imgs[graphs folder]

conf -- Read config file --> epoch
epoch -- Start analyzer with config --> analyzer -- Give results --> epoch2
epoch -- Start simulator with config --> sim -- Give results --> epoch2
epoch2 -- Give results --> plot --> imgs
epoch2 -- Give results --> report
epoch2 -- Give results --> sol
```
