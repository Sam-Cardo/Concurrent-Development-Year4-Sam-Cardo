//atomic.go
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

//--------------------------------------------
// Author: Samuel Cardo (C00328718@setu.ie)
// Created on 21/09/26
//--------------------------------------------

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

/*
addsAtomic increments a shared atomic counter n times.

The atomic Add operation safely increases the counter
without requiring a mutex to protect access between goroutines.

Using atomic operations prevents race conditions when
multiple goroutines attempt to update the same counter.

Once all increments are complete, the WaitGroup is
notified that this goroutine has finished.
*/

func addsAtomic(n int, total *atomic.Int64, wg *sync.WaitGroup) bool {
	for i := 0; i < n; i++ {
		total.Add(1)
	}
	wg.Done() //let wait group know we have finished
	return true
}

/*
main demonstrates how atomic operations can be used to
safely update a shared variable across multiple goroutines.

It creates an atomic counter and starts 10 goroutines,
each incrementing the counter 1000 times.

A WaitGroup ensures the main function waits until all
goroutines have completed before loading and printing
the final counter value.

The expected result is 10000.
*/

func main() {

	// Atomic counter shared between all goroutines.
	var total atomic.Int64
	var wg sync.WaitGroup

	//for loop using range option
	for i := range 10 {
		//the wait group is used as a barrier
		// init it to number of go routines
		wg.Add(1)
		fmt.Println("go Routine ", i)
		go addsAtomic(1000, &total, &wg)
	}
	wg.Wait() //wait here until everyone (10 go routines) is done
	fmt.Println(total.Load())

}
