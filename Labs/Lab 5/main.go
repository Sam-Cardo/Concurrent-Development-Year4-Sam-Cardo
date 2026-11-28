//Producer / consumer code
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
//
// Issues:
// None I hope

//--------------------------------------------

package main

import (
	"fmt"
	"sync"
)

/*
Event represents a unit of data created by the producer
and passed to the consumer through the shared buffer.

The Text field stores the message contained in each event.
*/

type Event struct {
	Text string
}

/*
producer creates events and places them into the shared buffer.

It repeats the process for the specified number of events.
Before adding an event, it waits for an available space
using the spaces channel.

A mutex protects access to the buffer while the event
is added, preventing simultaneous modifications.

After adding an event, it signals the consumer through
the items channel that an event is available.

The WaitGroup is notified when the producer has finished
creating all its events.
*/

func producer(total int, buffer chan Event, spaces chan Event, items chan Event, lock *sync.Mutex, wg *sync.WaitGroup) {

	// repeats for the total number of events
	for range total {

		// creates a new event
		event := Event{"Hello from Producer"}

		// waits there until there is space in the buffer to continue
		<-spaces

		// locks the buffer so only one go routine is able to go through at a time
		lock.Lock()

		// add the event to the buffer
		buffer <- event

		// unlocks the buffer
		lock.Unlock()

		// tells the consumer that an event is available to be consumed
		items <- Event{}

		// prints the produced event
		fmt.Println("Produced:", event.Text)
	}

	// says the producer that it's done
	wg.Done()
}

/*
consumer removes events from the shared buffer and processes them.

It repeats until the specified number of events have been consumed.

Before removing an event, it waits for a signal from the items
channel to ensure an event is available.

A mutex protects access to the buffer while the event is removed.

After consuming an event, it signals through the spaces channel
that another space is available for the producer.

The WaitGroup is notified when the consumer has finished
processing all the events.
*/

func consumer(total int, buffer chan Event, spaces chan Event, items chan Event, lock *sync.Mutex, wg *sync.WaitGroup) {

	//loops until the total number of events have gone through
	for range total {

		// waits until an event has become available
		<-items

		// locks the buffer
		lock.Lock()

		// takes a event out of the buffer
		event := <-buffer

		// unlocks the buffer
		lock.Unlock()

		// tells the producer that there's spaces available
		spaces <- Event{}

		// prints the consumed text
		fmt.Println("Consumed:", event.Text)
	}

	// says the consumer that it's done
	wg.Done()
}

/*
main sets up and runs the Producer-Consumer simulation.

It creates a bounded buffer with a capacity of 20 events,
along with channels to track available spaces and events
waiting to be consumed.

The spaces channel is initially filled with tokens to
represent the available buffer capacity.

One producer and one consumer goroutine are started.
The producer creates 100 events, while the consumer
removes and processes those events.

A mutex protects access to the shared buffer, and a
WaitGroup ensures both goroutines finish before the
program exits.
*/

func main() {

	// Variables
	var wg sync.WaitGroup
	var lock sync.Mutex

	totalGoroutines := 2
	total := 100
	size := 20

	buffer := make(chan Event, size)
	spaces := make(chan Event, size)
	items := make(chan Event, size)

	// adds an empty event for each available space in the buffer
	// makes 20 spaces so that producer and consumer can only go 20 times
	for range size {
		spaces <- Event{}
	}

	// tells the wait group how man goRoutines to wait for
	wg.Add(totalGoroutines)

	// starts the producer function
	go producer(total, buffer, spaces, items, &lock, &wg)

	// starts the consumer function
	go consumer(total, buffer, spaces, items, &lock, &wg)

	// waits until all the go routines are done
	wg.Wait()
}
