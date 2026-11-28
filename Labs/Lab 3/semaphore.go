//semaphore.go
//Copyright (C) 2026 Samuel Cardo

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

// --------------------------------------------
// Author: Samuel Cardo (C00328718@setu.ie)
// Created on 21/09/26
// --------------------------------------------
package main

import (
	"fmt"
	"sync"
	"time"
)

// make struct containing channel
// add init, acquire and release

/*
semaphore represents a semaphore implemented using a buffered channel.

The channel stores tokens representing the number of goroutines
currently allowed to access a limited resource.

The channel capacity determines the maximum number of
goroutines that can enter the semaphore at the same time.
*/
type semaphore struct {
    theCounter chan struct{}
}

/*
Acquire obtains a semaphore token by sending an empty
struct into the buffered channel.

If the channel is full, the goroutine blocks until
another goroutine releases a token.

This prevents more goroutines than the semaphore
capacity from accessing the resource simultaneously.
*/
func Acquire(sem *semaphore) {
    sem.theCounter <- struct{}{}
}

/*
Release frees a semaphore token by receiving from
the channel.

Removing a token creates space for another goroutine
to acquire the semaphore and continue execution.
*/
func Release(sem *semaphore) {
    <-sem.theCounter
}

/*
main demonstrates how a buffered channel can be used
as a semaphore to limit concurrent goroutines.

It creates a semaphore with a capacity of five,
allowing a maximum of five goroutines to run their
tasks at the same time.

Twenty goroutines are started, but any goroutine
that cannot acquire a semaphore token must wait
until another goroutine finishes and releases one.

A WaitGroup ensures the main function waits until
all twenty goroutines have completed.
*/

func main() {

	maxGoroutines := 5
	semaphore := make(chan struct{}, maxGoroutines)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
// Sets the maximum number of goroutines allowed to run concurrently.
maxGoroutines := 5

// Creates a buffered channel to act as the semaphore.
semaphore := make(chan struct{}, maxGoroutines)

var wg sync.WaitGroup

// Starts 20 goroutines.
for i := 0; i < 20; i++ {
    wg.Add(1)
    go func(i int) {
	        // Signals when this goroutine has finished.
	        defer wg.Done()
	
	        // Acquires a semaphore token.
	        // Blocks if all five tokens are currently in use.
	        semaphore <- struct{}{}
	
	        // Releases the semaphore token when the task finishes.
	        defer func() { <-semaphore }()
	
	        // Simulates a task being performed by the goroutine.
	        fmt.Printf("Running task %d\n", i)
	        time.Sleep(2 * time.Second)
	    }(i)
	}

	// Waits until all 20 goroutines have completed.
	wg.Wait()
}
