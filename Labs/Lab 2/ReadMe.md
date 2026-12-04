# Reusable Barrier 
This project shows a reusable barrier in Go using mutex's and unbuffered channels it uses 10 go routines and 
it runs each of the go routines through two different barriers the first one ensures that all of the goroutines finish part a before moving onto part b.
And uses a Mutex protects the counters while the channels implement synchronization of the go routines and once finished each of those go
routines will signal the waitgroup and returns true.


### Running the Programs

``` bash
go run Barrier.go
```

### Expected Output
``` text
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

### Sources

The Little Book of Semaphores

Go documentation: https://go.dev/doc/

Go documentation: https://pkg.go.dev/sync
