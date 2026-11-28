package main

import (
	"fmt"
	"sync"
)

/*
writers waits for exclusive access by locking the writers mutex.
This prevents readers and other writers from accessing the shared
resource while the writer is using it.
*/

func writers(writersMutex *sync.Mutex) {
	writersMutex.Lock()
	fmt.Println("Writers")
	writersMutex.Unlock()
}

/*
readers uses a counter to keep track of how many readers are accessing
the shared resource.

The readers mutex protects the counter so multiple readers cannot
change it at the same time.

When the first reader enters, it locks the writers mutex to prevent
writers from accessing the resource. When the last reader leaves, it
unlocks the writers mutex so a writer can access it again.
*/

func readers(readersMutex *sync.Mutex, writersMutex *sync.Mutex, count int) {

	readersMutex.Lock()
	count++
	if count == 1 {
		writersMutex.Lock()
	}
	readersMutex.Unlock()
	fmt.Println("Readers")

	readersMutex.Lock()
	count--
	if count == 0 {
		writersMutex.Unlock()
	}

	readersMutex.Unlock()
}

func main() {
    var readersMutex sync.Mutex
    var writersMutex sync.Mutex
    count := 0

    writers(&writersMutex)
    readers(&readersMutex, &writersMutex, &count)
}
