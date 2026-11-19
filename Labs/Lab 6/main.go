package main

import (
	"fmt"
	"sync"
)

/*
Writer's function
locks the writer mutex to ensure exclusive access then prints the writer's message and unlocks when finished.
*/
func writers(writersMutex *sync.Mutex) {
	writersMutex.Lock()
	fmt.Println("Writers")
	writersMutex.Unlock()
}

/*
Reader's function
Allows multiple reader's to access at the same time and increments the count and locks the writer's mutex
when the first reader enters then decrements the reader's count and unlocks the writer's mutex when the last reader went
through.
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
	writers(&sync.Mutex{})
	readers(&sync.Mutex{}, &sync.Mutex{}, 1)
}
