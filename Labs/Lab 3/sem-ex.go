//sem-ex.go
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
	"context"
	"fmt"
	"log"
	"runtime"

	. "golang.org/x/sync/semaphore"
)

/*
main demonstrates how a weighted semaphore can limit
the number of goroutines running concurrently.

It creates a semaphore using the maximum number of
available processors as its worker limit.

A goroutine is started for each number in the output
slice. Before starting each goroutine, the semaphore
must be acquired. If the limit has been reached,
Acquire blocks until another goroutine releases a token.

Each goroutine calculates the Collatz sequence steps
for its assigned number and releases its semaphore
token when finished.

Finally, the semaphore is acquired using the full
worker limit to ensure all goroutines have completed
before the results are printed.
*/

func main() {
	
	// Context used by the semaphore when acquiring tokens.
	ctx := context.TODO()

	var (
	    // Gets the maximum number of processors available to Go.
	    maxWorkers = runtime.GOMAXPROCS(0)
	
	    // Creates a semaphore that allows maxWorkers goroutines
	    // to run concurrently.
	    sem = NewWeighted(int64(maxWorkers))
	
	    // Stores the Collatz calculation results for each number.
	    out = make([]int, 64)
	)

	// Starts a goroutine for each element in the output slice.
	for i := range out {
	
	    // Acquires a semaphore token before starting a goroutine.
	    // Blocks if the maximum number of workers is already running.
	    if err := sem.Acquire(ctx, 1); err != nil {
	        log.Printf("Failed to acquire semaphore: %v", err)
	        break
	    }
	
	    go func(i int) {
	
	        // Releases the semaphore token when the goroutine finishes.
	        defer sem.Release(1)
	
	        // Calculates and stores the Collatz steps for this number.
	        out[i] = collatzSteps(i + 1)
	
	    }(i)
	}

	// Acquires all semaphore tokens to ensure every goroutine
	// has finished before accessing and printing the results.
	if err := sem.Acquire(ctx, int64(maxWorkers)); err != nil {
	    log.Printf("Failed to acquire semaphore: %v", err)
	}

	fmt.Println(out)

}

/*
collatzSteps calculates how many steps are required for
a positive integer to reach 1 using the Collatz sequence.

If the number is even, it is divided by two.
If the number is odd, it is multiplied by three and
one is added.

The process repeats until the number reaches 1.

The function also checks for invalid input, integer
overflow and an excessive number of steps.

It returns the total number of steps taken.
*/

func collatzSteps(n int) (steps int) {
	if n <= 0 {
		panic("nonpositive input")
	}

	for ; n > 1; steps++ {
		if steps < 0 {
			panic("too many steps")
		}

		if n%2 == 0 {
			n /= 2
			continue
		}

		const maxInt = int(^uint(0) >> 1)
		if n > (maxInt-1)/3 {
			panic("overflow")
		}
		n = 3*n + 1
	}

	return steps
}
