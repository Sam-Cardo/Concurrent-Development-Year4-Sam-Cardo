// Dining Philosophers Code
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
// Created on 21/09/26
//--------------------------------------------

package main

// imports
import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

/*
think simulates a philosopher thinking for a random amount
of time between zero and four seconds.

The delay represents the time spent thinking before the
philosopher attempts to acquire their forks.

A message is printed when the thinking period is complete.
*/

func think(index int) {
	var X time.Duration
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Phil: ", index, "was thinking")
}

/*
/*
eat simulates a philosopher eating for a random amount
of time between zero and four seconds.

This function is called after the philosopher has acquired
both required forks.

A message is printed when the eating period is complete.
*/

func eat(index int) {
	var X time.Duration
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Phil: ", index, "was eating")
}

/*
getForks attempts to acquire the two forks required by
a philosopher before they can eat.

Each fork is represented by a buffered channel with a
capacity of one. Sending a value into the channel marks
that fork as occupied.

If a fork is already occupied, the philosopher blocks
until another philosopher releases it.

Philosopher four acquires the forks in reverse order
to the other philosophers. This breaks the circular
fork-acquisition pattern and helps prevent deadlock.
*/


func getForks(index int, forks map[int]chan bool) {
	if index == 4 {
		forks[4] <- true // takes fourth fork
		forks[0] <- true // takes the first fork
	} else {
		forks[index] <- true       // takes the left fork
		forks[(index+1)%5] <- true // takes the right fork
	}
}

/*
putForks releases both forks held by a philosopher
after they have finished eating.

Receiving from each fork channel removes its occupied
value, making the fork available to another philosopher.

Philosopher four releases the forks in the same order
that they were acquired.
*/

func putForks(index int, forks map[int]chan bool) {
	if index == 4 {
		<-forks[index] // this will release the fourth fork
		<-forks[0]     // this will release the first fork
	} else {
		<-forks[index]       // this will release the left fork
		<-forks[(index+1)%5] // this will release the right fork
	}

}

/*
doPhilStuff runs the continuous activity cycle for a philosopher.

Each philosopher repeatedly thinks, acquires both forks,
eats, and then releases the forks.

The loop allows all five philosophers to continue
competing for forks and sharing the available resources.

The WaitGroup parameter is passed to the function,
although the infinite loop means Done() is never reached.
*/

func doPhilStuff(index int, wg *sync.WaitGroup, forks map[int]chan bool) {
	for {
		think(index)           // starts the thinking
		getForks(index, forks) // acquires the forks
		eat(index)             // starts the eating
		putForks(index, forks) // releases the forks
	}
	wg.Wait()
}

/*
main sets up and starts the Dining Philosophers simulation.

It creates five philosophers and five buffered channels,
with each channel representing one fork.

Each fork channel has a capacity of one, ensuring that
only one philosopher can hold a particular fork at a time.

A separate goroutine is started for each philosopher,
allowing them to think and eat concurrently.

The WaitGroup is used to wait for the philosophers,
although the simulation currently runs indefinitely.
*/

func main() {

	var wg sync.WaitGroup // creates the wait group for the philosophers
	philCount := 5        // number of philosophers
	wg.Add(philCount)     // adds the five tasks to philcount

	forks := make(map[int]chan bool) // creates the map for the channels

	for k := range philCount { //set up forks
		forks[k] = make(chan bool, 1) // creates fork channel
	} //set up forks

	for N := range philCount { //start philosophers
		go doPhilStuff(N, &wg, forks) // starts the go routines
	} //start philosophers

	wg.Wait() //wait here until everyone (5 go routines) is done

} // End of file
