<!-- @format -->

# 02225 DRTS-Exercise

This exercise implements a Very Simple Simulator (VSS) and a basic Response Time Analysis (RTA) tool for rate-monotonic scheduling. Written in Go for its concurrency and efficiency, the code reads an input file containing task sets with constraints.

VSS: Simulates task execution, computing the Worst-Case Response Time (WCRT) for each task. It supports random execution times between BCET and WCET or uses WCET exclusively.

RTA: Determines task schedulability using a mathematical formula, always assuming WCET.

Both tools help estimate whether task deadlines are met by comparing WCRT to deadlines

## Table of Contents

- [02225 DRTS-Exercise](#02225-drts-exercise)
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

## Model of analysator

```mermaid
classDiagram
    class RTA {
        -cores: Core[*]
        +NewRTA(tasks, archs, budgets) IRTA
        +Run() bool
        -coresAreSchedulable(cores) bool
        -componentsAreSchedulable(cores) bool
        -sbf(alpha, delta, time) float64
        -dbfRM(task, currentTask, t) float64
        -dbfEDF(tasks, t) float64
    }

    class Core {
        -id: string
        -speedFactor: float64
        -scheduler: Scheduler
        -components: Component[*]
    }

    class Component {
        -id: string
        -core: Core
        -scheduler: Scheduler
        -budget: float64
        -period: float64
        -priority: int
        -tasks: Task[*]
        -alpha: float64
        -delta: float64
        +convertToAlpha(budget, period)
        +convertToDelta(budget, period)
    }

    class Task {
        -id: string
        -wcet: float64
        -component: Component
        -priority: int
        -period: float64
    }

    RTA "1" --> "*" Core : analyzes
    Core "1" --> "*" Component : contains
    Component "1" --> "*" Task : schedules
```

## Model of simulator

<!-- ```mermaid
classDiagram

    note for JobQueue "Is essentially a wrapper for a PriorityQueue when sorting based on EDF or RM"
    class JobQueue {
        <<Interface>>
        Push(Job)
        Job Pop()
    }

    class RMQueue
    class EDFQueue

    RMQueue -- JobQueue
    EDFQueue -- JobQueue
    JobQueue -- Job

    class EventQueue {
        Push(Event)
        Event Pop()
    }

    class Event {
        Job* job
        int time
        EventType type
    }

    class EventType {
        <<enum>>
        ARRIVAL
        COMPLETED
    }

    Event -- EventType
    Event -- EventQueue

    class Job {
        int executionTime
        int arrivalTime
        int deadline
        Task* task
        Component* component
    }

    class Task {
        string task_name
        float wcet
        string component_id
        int priority
        float period
        bool task_schedulable
        float avg_response_time
        float max_response_time
        AddResponseTime()
    }

    class Component {
        string id
        string core_id
        string scheduler
        float budget
        float period
        bool component_scheduable
        AddResponseTime()
    }

    Job -- Task
    Job -- Component
    Event -- Job

    class ComponentExe {
        Job currentJob
        int lastStartTime
        int currentTime
        Run(int deadline, int coreTime)
    }

    class CoreExe {
        Job currentJob
        int lastStartTime
        int currentTime
        Run(int)
    }

    Job -- CoreExe
    ComponentExe -- Job

``` -->

<!-- ```mermaid
classDiagram

    class Core {
        string id
        float speed_factor
        Scheduler scheduler
        uint time

        run(uint stoptime)
        init()
    }

    class Component {
        string id
        string core_id
        string scheduler
        float budget
        float period
        bool component_scheduable
    }

    class Task {
        string task_name
        float wcet
        string component_id
        int priority
        float period
        bool task_schedulable
        float avg_response_time
        float max_response_time
        uint deadline
    }

    class TaskJob {
        uint executionTime
        uint deadline
        uint releaseTime

        run(uint budget)
    }

    class ComponentJob {
        uint executionTime
        uint deadline
        uint releaseTime

        init()
        run(uint budget)
    }

    Core "1" *-- "*" ComponentJob
    ComponentJob "1" *-- "*" TaskJob
    Component "1" -- "*" ComponentJob
    Task "1" -- "*" TaskJob
    Component "1" -- "*" Task
```

```mermaid
classDiagram

    note for JobQueue "Is essentially a wrapper for a PriorityQueue when sorting based on EDF or RM"
    class JobQueue {
        <<Interface>>
        Push(Job)
        Job Pop()
    }

    class RMQueue
    class EDFQueue

    RMQueue -- JobQueue
    EDFQueue -- JobQueue
    JobQueue -- Job

    class EventQueue {
        Push(Event)
        Event Pop()
    }

    class Event {
        Job* job
        int time
        EventType type
    }

    class EventType {
        <<enum>>
        ARRIVAL
        COMPLETED
    }

    Event -- EventType
    Event -- EventQueue

    class Job {
        int executionTime
        int arrivalTime
        int deadline
        Task* task
        Component* component
    }

    class Task {
        string task_name
        float wcet
        string component_id
        int priority
        float period
        bool task_schedulable
        float avg_response_time
        float max_response_time
        AddResponseTime()
    }

    class Component {
        string id
        string core_id
        string scheduler
        float budget
        float period
        bool component_scheduable
        AddResponseTime()
    }

    Job -- Task
    Job -- Component
    Event -- Job

    class ComponentExe {
        Job currentJob
        int lastStartTime
        int currentTime
        Run(int deadline, int coreTime)
    }

    class CoreExe {
        Job currentJob
        int lastStartTime
        int currentTime
        Run(int)
    }

    Job -- CoreExe
    ComponentExe -- Job

``` -->

<!-- ```mermaid
classDiagram

    class Core {
        string id
        float speed_factor
        Scheduler scheduler
        uint time

        run(uint stoptime)
        init()
    }

    class Component {
        string id
        string core_id
        string scheduler
        float budget
        float period
        bool component_scheduable
    }

    class Task {
        string task_name
        float wcet
        string component_id
        int priority
        float period
        bool task_schedulable
        float avg_response_time
        float max_response_time
        uint deadline
    }

    Core "1" *-- "*" ComponentJob
    ComponentJob "1" *-- "*" TaskJob
    Component "1" -- "*" ComponentJob
    Task "1" -- "*" TaskJob
    Component "1" -- "*" Task
```

# Event Driven class diagram

```mermaid
classDiagram

    note for Queue "Is essentially a wrapper for a PriorityQueue when sorting based on EDF or RM"
    class Queue {
        <<Interface>>
        Push(Job)
        Job Pop()
    }

    class RMQueue
    class EDFQueue

    RMQueue -- Queue
    EDFQueue -- Queue
    Queue -- Job

    class EventQueue {
        Push(Event)
        Event Pop()
    }

    class Event {
        Job* job
        int time
        EventType type
    }

    class EventType {
        <<enum>>
        ARRIVAL
        COMPLETED
    }

    Event -- EventType
    Event -- EventQueue
    EventQueue -- Queue

    class Job {
        int executionTime
        int arrivalTime
        int deadline
        Task* task
        Component* component
    }

    class Task {
        string task_name
        float wcet
        string component_id
        int priority
        float period
        bool task_schedulable
        float avg_response_time
        float max_response_time
        AddResponseTime()
    }

    class Component {
        string id
        string core_id
        string scheduler
        float budget
        float period
        bool component_scheduable
        AddResponseTime()
    }

    Job -- Task
    Job -- Component
    Event -- Job

    class ComponentExe {
        Job currentJob
        int lastStartTime
        int currentTime
        Run(int deadline, int coreTime)
    }

    class CoreExe {
        Job currentJob
        int lastStartTime
        int currentTime
        Run(int)
    }

    Job -- CoreExe
    ComponentExe -- Job

```

# Pseudo code

```
EventType = ARRIVAL | COMPLETED

Task {
    string task_name
    float wcet
    string component_id
    int priority
    float period
    bool task_schedulable
    float avg_response_time
    float max_response_time
}

TaskJob {
    int priority
    float executionTime
    float arrivalTime
    float deadline
    Task* associatedTask
}

Event {
    TaskJob job
    int time
    EventType type
}

EventQueue EQ // Queue of events sorted by time and then event type (COMPLETED is higher than ARRIVAL)
JobQueue JQ // Queue of jobs sorted by priority or deadline (RM or EDF)

TaskJob* currentJob = null
float lastJobStartTime
float currentTime = 0.0

runFor(float simulationDeadline, float coreCurrentTime) {

    // If the component was paused take the time paused into account for all events
    float timePaused = coreCurrentTime - currentTime
    if (timePaused > 0) {
        event in EQ {
            event.time += timePaused
        }
    }

    // Run the simulation while there is something to do and the system deadline has not been reached
    while !EQ.empty() && currentTime <= simulationDeadline {

        // Get next event
        Event ev = EQ.pop()

        // Advance the clock
        currentTime = ev.time

        // Handle event
        switch ev.type {
            case ARRIVAL:
                JQ.push(ev.job)

                // Check if there is already a job running
                if currentJob != null {
                    // Check if preemption is needed
                    if ev.job.priority > currentJob.priority { // In the actual implementation a lower number is a higher priority
                        // Reduce the execution time from when it started executing to now
                        currentJob.executionTime -= currentTime - lastJobStartTime
                        EQ.Remove(?) // Need some kind of pointer or ID to remove the completion event
                        EQ.push({currentJob, currentTime + currentJob.executionTime + ev.job.executionTime, COMPLETED})
                        JQ.push(currentJob)

                        // Switch to the new job
                        currentJob = JQ.pop()
                        lastJobStartTime = currentTime
                        // Create event for when the new job is completed
                        EQ.push({ev.job, currentTime + ev.job.executionTime, COMPLETED})
                    }
                } else { // If no job is currently running, then run the new one
                    currentJob = JQ.pop()
                    lastJobStartTime = currentTime
                    // Create event for when the new job is completed
                    EQ.push({ev.job, currentTime + ev.job.executionTime, COMPLETED})
                }

            case COMPLETED:
                // Calculate and save response time for job
                float response = currentTime - ev.job.arrivalTime
                ev.job.associatedTask.AddResponseTime(response) // Updates the task's Max and Avg. response time
                currentJob = null
        }

        // Generate new events
        float timeSkip = EQ.first().time - currentTime // The amount of time we are skipping
        // For every task use their period to somehow calculate if any of them has to create a new ARRIVAL event in the timeskip
        // If new events were made, then calculate timeskip again

        if (timeskip != 0) {
            // For cores it could here call the component's RunFor function which would run the same loop. The budget can be calculated by seeing if the
            desired budget is lower than the time until the next event (that has a higher priority). If so then use the budget, otherwise use the difference
        }

        if (currentTime + timeSkip > simulationDeadline) {
            currentTime = simulationDeadline
        }
    }
}

``` -->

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
