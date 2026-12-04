# Reader / Writer in Go

### Writer
Writers waits for exclusive access by locking the writers mutex. This prevents readers and other writers from accessing the shared resource while the writer is using it.

### Reader
Readers uses a counter to keep track of how many readers are accessing the shared resource. The readers mutex protects the counter so multiple readers cannot
change it at the same time. When the first reader enters, it locks the writers mutex to prevent writers from accessing the resource. When the last reader leaves, it
unlocks the writers mutex so a writer can access it again.


### How to run the code

``` bash
go run main.go
```

Expected Output

The program displays messages showing readers accessing the shared resource and writers updating it. The order of the messages may vary depending on how the goroutines run.

Sources

* The Little Book of Semaphores
* Go documentation: https://go.dev/doc/
* Go documentation: https://pkg.go.dev/sync
