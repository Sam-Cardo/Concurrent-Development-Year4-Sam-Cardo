//Barrier.go Template Code
//Copyright (C) 2024 Samuel Cardo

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
// Created on 28/09/26
// Modified by:
// Description:
// A simple barrier implemented using struct
// Issues:
// None I hope
//--------------------------------------------

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

/*
barrier stores the information required to synchronise
goroutines at two separate barrier stages.

It uses two unbuffered channels to coordinate goroutines,
a mutex to protect shared counters, and a total value
to determine how many goroutines must reach each barrier.

The counters track how many goroutines have reached
each stage of the barrier.
*/

type barrier struct {
	theChan     chan bool
	secondChan  chan bool
	theLock     sync.Mutex
	total       int
	count       int
	secondCount int
}

/*
createBarrier initialises and returns a new barrier.

N represents the total number of goroutines that must
reach each barrier before they are allowed to continue.

Both channels are created, the mutex is initialised
automatically, and both counters start at zero.
*/

func createBarrier(N int) barrier {
	theBarrier := barrier{
		theChan:     make(chan bool),
		secondChan:  make(chan bool),
		total:       N,
		count:       0,
		secondCount: 0,
	}
	return theBarrier
}

/*
/*
wait synchronises goroutines using two consecutive barriers.

At the first barrier, each goroutine increases the shared
counter. The last goroutine to arrive waits for the other
goroutines to signal that they have reached the barrier.

Once the first barrier has been passed, goroutines proceed
to the second barrier, where the same synchronisation
process takes place.

The last goroutine to reach the second barrier resets both
counters so they can be used again.

The mutex protects the shared counters, while the
unbuffered channels ensure goroutines wait for each
other before continuing.
*/

func (b *barrier) wait() {

	// first barrier
	b.theLock.Lock() // locks the mutex
	b.count++        // increases the counter

	if b.count == b.total { // checks for the last goroutine to arrive
		b.theLock.Unlock()  // unlocks the mutex
		fmt.Println("here") // prints here
		for i := 0; i < b.total-1; i++ {
			<-b.theChan // acquires
		}
	} else {
		fmt.Println(b.count) // prints the count
		b.theLock.Unlock()   // unlocks the mutex
		b.theChan <- true    // releases
	} // end of first barrier

	b.theLock.Lock() // locks the mutex
	b.secondCount++  // increases second counter

	if b.secondCount == b.total { // checks for the last goroutine to arrive
		b.count = 0       // resets counter
		b.secondCount = 0 // resets the second counter

		b.theLock.Unlock()               // unlocks
		fmt.Println("here")              // prints here
		for i := 0; i < b.total-1; i++ { //
			<-b.secondChan // acquires
		}
	} else {
		fmt.Println(b.secondCount)
		b.theLock.Unlock()   // unlocks the mutex
		b.secondChan <- true // releases
	}
} //wait

/*
WorkWithRendezvous represents the work performed by each goroutine.

Each goroutine waits for a random amount of time before
printing Part A. It then reaches the first barrier and
waits until all other goroutines have arrived.

After passing the first barrier, it prints Part B and
reaches the second barrier, ensuring all goroutines have
completed this stage before finishing.

The WaitGroup is notified when the goroutine has finished
both barrier stages.
*/

func WorkWithRendezvous(wg *sync.WaitGroup, Num int, theBarrier *barrier) bool {
	var X time.Duration
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Part A", Num)
	//Rendezvous here
	theBarrier.wait()
	fmt.Println("PartB", Num)
	theBarrier.wait()
	wg.Done()
	return true
}

func main() {
	var wg sync.WaitGroup
	// Creates a barrier that requires five goroutines to arrive.
	barrier := createBarrier(5)
	threadCount := 5

	// Sets the WaitGroup counter to the number of goroutines being started.
	wg.Add(threadCount)
	for N := range threadCount {
		go WorkWithRendezvous(&wg, N, &barrier)
	}
	wg.Wait() // Waits until all goroutines have completed both barrier stages.

}
