# Barrier and Rendezvous in Go
This project demonstrates two different ways of synchronizing goroutines in Go. The first program uses an mutex and semaphore to make 10 routines wait until they have completed Part A before moving to Part B. Also then the second file uses Wait groups to achieve  the same result with two goroutines which wait for each other at a Rendezvous point before continuing. 


## Running the Programs

Both implementations are Go programs.

### To run the barrier implementation:

```bash
go run Barrier.go
```

### To run the rendezvous implementation:

```bash
go run Rendezvous.go
```

### Expected Output

```text
Part A 0
Part A 1
Part A 2
Part A 3
Part A 4
Part A 5
Part A 6
Part A 7
Part A 8
Part A 9
Part B 0
Part B 1
Part B 2
Part B 3
Part B 4
Part B 5
Part B 6
Part B 7
Part B 8
Part B 9
```

## Sources
- The Little Book of Semaphores
- Joseph Kehoe's reusable barrier code
- https://pkg.go.dev/golang.org/x/sync/semaphore
- Go documentation: https://go.dev/doc/
