# Dining Philosophers
This project shows off the Dining Philosophers which is:

Problem Statement
The Dining Philosopher Problem involves 'n' philosophers sitting around a circular table. Each philosopher alternates between two states: thinking and eating. 
To eat, a philosopher needs two chopsticks, one on their left and one on their right. However, the number of chopsticks is equal to the number of philosophers,
and each chopstick is shared between two neighboring philosophers.

To run the dining philosophers implementation:

``` bash
go run dining.go
```

### Expected Output

The output will vary depending on which philosopher gets access to the forks first.
It should show philosophers thinking, picking up forks, eating and putting the forks down.

Sources
https://www.geeksforgeeks.org/operating-systems/dining-philosophers-problem/
Go documentation: https://go.dev/doc/
