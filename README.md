# Concurrent-Development-Year4-Sam-Cardo
Author: Sam Cardo
Course: Concurrent Development Year 4
Language: Go

## Description
This repository is for my solutions for Concurrent Development Year 4 Labs where we will be exploring different concepts
to do with solving concurrent problems. 

## Lab 1
In this Lab We were tasked with implementing a barrier with mutex and semaphore and also
rendezvous barrier in another file.
[Lab 1](https://github.com/Sam-Cardo/Concurrent-Development-Year4-Sam-Cardo/tree/main/Labs/Lab%201) 

## Lab 2
This project shows a reusable barrier in Go using mutex's and unbuffered channels it uses 10 go routines and it runs each of the go routines through two different barriers the first one ensures that all of the goroutines finish part a before moving onto part b. And uses a Mutex protects the counters while the channels implement synchronization of the go routines and once finished each of those go routines will signal the waitgroup and returns true.
[Lab 2](https://github.com/Sam-Cardo/Concurrent-Development-Year4-Sam-Cardo/tree/main/Labs/Lab%202)

## Lab 3
This project demonstrates different Go programming concepts, including Atomic operation, Mutexes, semaphores, channels and wait groups. it also shows basic examples of factorials Fibonacci numbers etc.
[Lab 3](https://github.com/Sam-Cardo/Concurrent-Development-Year4-Sam-Cardo/tree/main/Labs/Lab%203)

## Lab 4
This project shows off the Dining Philosophers which is:

Problem Statement The Dining Philosopher Problem involves 'n' philosophers sitting around a circular table. Each philosopher alternates between two states: thinking and eating. To eat, a philosopher needs two chopsticks, one on their left and one on their right. However, the number of chopsticks is equal to the number of philosophers, and each chopstick is shared between two neighboring philosophers.
[Lab 4](https://github.com/Sam-Cardo/Concurrent-Development-Year4-Sam-Cardo/tree/main/Labs/Lab%204)

## Lab 5
Producer creates events and adds them to the shared buffer. It waits for an available space before adding each event. A mutex protects the buffer while it is being updated. After adding an event, it signals the consumer that an item is ready. The Wait Group is notified when the producer is finished.
[Lab 5](https://github.com/Sam-Cardo/Concurrent-Development-Year4-Sam-Cardo/tree/main/Labs/Lab%205)

Consumer removes events from the shared buffer and processes them. It waits until an event is available before removing it. A mutex protects the buffer while the event is removed. After removing an event, it signals the producer that there is space for another event. The Wait Group is notified when the consumer is finished.

## Lab 6
Writer
Writers waits for exclusive access by locking the writers mutex. This prevents readers and other writers from accessing the shared resource while the writer is using it.

Reader
Readers uses a counter to keep track of how many readers are accessing the shared resource. The readers mutex protects the counter so multiple readers cannot change it at the same time. When the first reader enters, it locks the writers mutex to prevent writers from accessing the resource. When the last reader leaves, it unlocks the writers mutex so a writer can access it again.
[Lab 6](https://github.com/Sam-Cardo/Concurrent-Development-Year4-Sam-Cardo/tree/main/Labs/Lab%206)

### Running the File
Example: go run filename.go

### Requirements
Go
Git

### Sources 
* The Little Book of Semaphores
* Joseph Kehoe's reusable barrier code
* https://pkg.go.dev/golang.org/x/sync/semaphore
* Go documentation: https://go.dev/doc/

### License 
GNU GENERAL PUBLIC LICENSE

### Author 
Samuel Cardo

