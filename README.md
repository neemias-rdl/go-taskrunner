# taskrunner

`taskrunner` is a small Go CLI for running a predefined set of jobs from the command line. This project was made with the goal to learn a bit more about Go's concurrency primitives and patterns, and to practice building a simple CLI with Cobra.

It supports:
- sequential execution
- parallel execution with a worker pool
- task timeouts
- a couple of deterministic and non-deterministic sample tasks

## Requirements

- Go 1.26.2 or newer

## Install

```bash
go build -o taskrunner
```

## Usage

Run one or more built-in tasks by name:

```bash
go run . run task1 task2 task3
```

Run the same tasks in parallel:

```bash
go run . run -p task1 task2 task3
```

Build and run the binary directly:

```bash
./taskrunner run task1 task2 task3
```

## Available Tasks

The CLI currently ships with these built-in tasks:

- `task1`, `task2`, `task3` - sleeps for 1 second and returns a success message
- `errorTask` - sleeps for 1 second and fails about 20% of the time
- `randTimeTask` - sleeps for a random duration between 1 and 5 seconds

## Execution Modes

### Sequential

Without `-p`, tasks run one after another. The CLI prints the worker id, task start and finish messages, and the task result.

### Parallel

With `-p`, tasks are sent to a worker pool with 3 workers. Each task has a 5 second timeout.

If a task exceeds that timeout, the worker reports an error.

## Example Output

```text
Worker 1 started job task1
Worker 1 finished job task1
Worker 1 executed task1
```

## Project Layout

- `main.go` - application entrypoint
- `cmd/` - Cobra commands
- `tasks/` - built-in task definitions
- `worker/` - worker execution and timeout handling
- `helpers/` - formatting helpers

## Notes

- Task names must match exactly.
- Parallel execution does not guarantee output order.
