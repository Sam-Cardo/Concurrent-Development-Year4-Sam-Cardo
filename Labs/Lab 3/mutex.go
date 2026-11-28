//mutex.go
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
)

/*
adds increments a shared counter n times.

A mutex is used to protect the counter from simultaneous
access by multiple goroutines.

Lock() ensures only one goroutine can enter the critical
section at a time, preventing race conditions when updating
the shared counter.

Unlock() releases the mutex so another goroutine can
access and update the counter.

Once all increments are complete, the WaitGroup is
notified that this goroutine has finished.
*/

func adds(n int, theLock *sync.Mutex, total int64, wg *sync.WaitGroup) bool {
	for i := 0; i < n; i++ {
		theLock.Lock()
		total++
		theLock.Unlock()
	}
	wg.Done() //let waitgroup know we have finished
	return true
}

/*
main demonstrates how mutexes can be used to protect
shared data when multiple goroutines are running.

It creates a shared counter and a mutex, then starts
10 goroutines, each attempting to increment the counter
1000 times.

The mutex ensures that only one goroutine can update
the counter at a time.

A WaitGroup ensures the main function waits until all
goroutines have completed before printing the final total.

The expected result is 10000.
*/

func main() {

	//theLock will be passed by reference between go routines
	var wg sync.WaitGroup
	var total int64
	var theLock sync.Mutex

	total = 0
	
	// Sets the WaitGroup counter to the number of goroutines.
	wg.Add(10)

	// Starts 10 goroutines using a range loop.
	for i := range 10 {
		//starting
		fmt.Println(i)
		go adds(1000, &theLock, total, &wg)
	}
	wg.Wait() //wait here until everyone (10 go routines) is done
	fmt.Println(total)
}
