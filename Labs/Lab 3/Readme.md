# Go Concurrency Lab

This project demonstrates different Go programming concepts, including Atomic operation, Mutexes, semaphores, channels and wait groups. 
it also shows basic examples of factorials Fibonacci numbers etc.

## Running the Programs

### To run the atomic implementation:

```bash
go run atomic.go
```

### To run the mutex implementation:

```bash
go run mutex.go
```

### To run the samples implementation:

```bash
go run samples.go
```

### To run the semaphore example:

```bash
go run sem-ex.go
```

### To run the semaphore implementation:

```bash
go run semaphore.go
```

### To run the signalling implementation:

```bash
go run signalling.go
```

## Expected Output

Each program produces different output depending on its purpose.

- Atomic: Outputs 10 goroutines followed by a concluding counter of 10,000.
- Mutex: Displays the numbers of the goroutines along with the final counter.
- Samples: Prompts for a number and shows its factorial and Fibonacci results.
- Sem-ex: Outputs an array that contains the steps of the Collatz sequence for numbers 1 to 64.
- Semaphore: Displays 20 tasks as they execute, with a limit of five goroutines running at the same time.
- Signalling: Outputs messages for Part A and Part B from two goroutines, utilizing a channel for synchronization.

## Sources

- Go documentation: https://go.dev/doc/
- Go documentation: https://pkg.go.dev/sync
- Go documentation: https://pkg.go.dev/sync/atomic
- Go documentation: https://pkg.go.dev/golang.org/x/sync/semaphore
- The Little Book of Semaphores
