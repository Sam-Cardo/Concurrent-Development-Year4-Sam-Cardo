# Producer / Consumer In Go
Producer creates events and adds them to the shared buffer. It waits for an available space before adding each event. A mutex protects the buffer while it is being updated. 
After adding an event, it signals the consumer that an item is ready. The Wait Group is notified when the producer is finished.

Consumer removes events from the shared buffer and processes them. It waits until an event is available before removing it. A mutex protects the buffer while the event is removed.
After removing an event, it signals the producer that there is space for another event. The Wait Group is notified when the consumer is finished.

``` bash
 go run main.go
```

Expected Output

The program will display messages showing the producer creating events and the consumer processing them. The output order may vary depending on how the goroutines run.

### Sources

* The Little Book of Semaphores
* Go documentation: https://go.dev/doc/
* Go documentation: https://pkg.go.dev/sync
